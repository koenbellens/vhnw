package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Apps zijn losse Chromium-vensters (vbnw.nl, forum, hub, internet) die boven het bureaublad openen.
// De agent draait als root; de vensters worden gestart als de gewone gebruiker van het scherm.
// Het bureaublad zelf (de taakbalk) blijft zichtbaar omdat openbox onderaan ruimte vrijhoudt.

type appDef struct {
	Title   string
	URL     string
	AppMode bool // true = zonder adresbalk (--app), false = gewone browser met adresbalk
}

// Vaste lijst: de pagina kan nooit een willekeurige URL laten starten, behalve via de "internet"-app
// die bewust een gewone browser met adresbalk is.
var appDefs = map[string]appDef{
	"handel":   {"Handelen", "https://vbnw.nl/handel", true},
	"forum":    {"Forum", "https://vbnw.nl/forum", true},
	"vbnw":     {"VBNW", "https://vbnw.nl/", true},
	"hub":      {"Mining-hub", "https://hash.vbnw.nl/", true},
	"internet": {"Internet", "https://duckduckgo.com/", false},
}

const appClass = "vhnw-app"

func guiEnv() (user, display, xauth string) {
	user = os.Getenv("VHNW_GUI_USER")
	if user == "" {
		user = "vhnw"
	}
	display = os.Getenv("VHNW_GUI_DISPLAY")
	if display == "" {
		display = ":0"
	}
	xauth = os.Getenv("VHNW_GUI_XAUTH")
	if xauth == "" {
		xauth = "/home/" + user + "/.Xauthority"
	}
	return
}

// guiCmd bouwt een commando dat als de schermgebruiker met het juiste DISPLAY draait.
func guiCmd(name string, args ...string) *exec.Cmd {
	user, display, xauth := guiEnv()
	full := append([]string{"-u", user, "--", "env", "DISPLAY=" + display, "XAUTHORITY=" + xauth, name}, args...)
	return exec.Command("runuser", full...)
}

func guiRun(timeout time.Duration, name string, args ...string) (string, error) {
	cmd := guiCmd(name, args...)
	done := make(chan struct{})
	var out []byte
	var err error
	go func() { out, err = cmd.CombinedOutput(); close(done) }()
	select {
	case <-done:
		return strings.TrimSpace(string(out)), err
	case <-time.After(timeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return "", fmt.Errorf("time-out")
	}
}

type winInfo struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Active bool   `json:"active"`
}

// De WM_CLASS-kolom kan spaties bevatten (bijv. "chromium (/pad).vhnw-app"), dus we zoeken ".vhnw-app" en lezen daarna host en titel.
var wmctrlRe = regexp.MustCompile(`^(0x[0-9a-fA-F]+)\s+(-?\d+)\s+.*\.` + appClass + `\s+(\S+)\s*(.*)$`)

func listAppWindows() ([]winInfo, error) {
	out, err := guiRun(4*time.Second, "wmctrl", "-lx")
	if err != nil {
		return nil, err
	}
	active := ""
	if a, e := guiRun(3*time.Second, "xdotool", "getactivewindow"); e == nil {
		if n, e2 := strconv.ParseInt(strings.TrimSpace(a), 10, 64); e2 == nil {
			active = fmt.Sprintf("0x%08x", n)
		}
	}
	var wins []winInfo
	for _, line := range strings.Split(out, "\n") {
		m := wmctrlRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		wins = append(wins, winInfo{ID: m[1], Title: strings.TrimSpace(m[4]), Active: strings.EqualFold(m[1], active)})
	}
	return wins, nil
}

func (s *Server) handleWindows(w http.ResponseWriter, r *http.Request) {
	wins, err := listAppWindows()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"windows": []winInfo{}, "available": false})
		return
	}
	if wins == nil {
		wins = []winInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"windows": wins, "available": true})
}

var winIDRe = regexp.MustCompile(`^0x[0-9a-fA-F]{1,10}$`)

func (s *Server) handleWindowAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		ID     string `json:"id"`
		Action string `json:"action"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil || (in.ID != "all" && !winIDRe.MatchString(in.ID)) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
		return
	}
	// "all" + "minimize": alle app-vensters naar de taakbalk, zodat het startmenu (dat bij het bureaublad hoort) zichtbaar is.
	if in.ID == "all" {
		if in.Action != "minimize" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende actie"})
			return
		}
		if wins, err := listAppWindows(); err == nil {
			for _, x := range wins {
				_, _ = guiRun(4*time.Second, "xdotool", "windowminimize", x.ID)
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	// Alleen vensters van onze eigen apps, nooit het bureaublad of andere vensters.
	wins, err := listAppWindows()
	found := false
	for _, x := range wins {
		if strings.EqualFold(x.ID, in.ID) {
			found = true
		}
	}
	if err != nil || !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "venster niet gevonden"})
		return
	}
	var e error
	switch in.Action {
	case "focus":
		_, e = guiRun(4*time.Second, "wmctrl", "-i", "-a", in.ID)
	case "minimize":
		_, e = guiRun(4*time.Second, "xdotool", "windowminimize", in.ID)
	case "close":
		_, e = guiRun(4*time.Second, "wmctrl", "-i", "-c", in.ID)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende actie"})
		return
	}
	if e != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "actie mislukt"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAppOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		App string `json:"app"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
		return
	}
	def, ok := appDefs[in.App]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende app"})
		return
	}
	user, _, _ := guiEnv()
	args := []string{
		"--class=" + appClass,
		"--user-data-dir=/home/" + user + "/.config/vhnw-apps",
		"--no-first-run", "--noerrdialogs", "--disable-infobars",
		"--password-store=basic", "--lang=nl", "--accept-lang=nl-NL,nl", "--disable-sync", "--no-default-browser-check",
		"--disable-features=Translate,TranslateUI",
		"--disable-dev-shm-usage", "--disable-gpu",
	}
	if os.Getenv("VHNW_GUI_NOSANDBOX") != "" {
		args = append(args, "--no-sandbox")
	}
	if def.AppMode {
		args = append(args, "--app="+def.URL)
	} else {
		args = append(args, def.URL)
	}
	cmd := guiCmd("chromium", args...)
	if err := cmd.Start(); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "kon de browser niet starten"})
		return
	}
	go func() { _ = cmd.Wait() }()
	writeJSON(w, http.StatusOK, map[string]string{"status": "gestart", "title": def.Title})
}

// cpuCount geeft het aantal logische processoren (voor de keuze "Prestaties" in de instellingen).
func cpuCount() int { return runtime.NumCPU() }
