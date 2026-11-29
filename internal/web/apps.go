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
	// Native: een gewoon programma in plaats van een browservenster. Cmd is het volledige commando (zonder shell).
	// Het programma moet zijn venster de klasse "vhnw-app" geven (--class), zodat taakbalk en vensterregels het herkennen.
	Native bool
	Cmd    []string
	// DesktopOnly: alleen in de Desktop-uitvoering beschikbaar.
	DesktopOnly bool
	// OpenHome: geef de thuismap van de schermgebruiker mee als startmap.
	OpenHome bool
}

// Vaste lijst: de pagina kan nooit een willekeurige URL laten starten, behalve via de "internet"-app
// die bewust een gewone browser met adresbalk is.
var appDefs = map[string]appDef{
	"handel":   {Title: "Handelen", URL: "https://vbnw.nl/handel", AppMode: true},
	"forum":    {Title: "Forum", URL: "https://vbnw.nl/forum", AppMode: true},
	"vbnw":     {Title: "VBNW", URL: "https://vbnw.nl/", AppMode: true},
	"hub":      {Title: "Mining-hub", URL: "https://hash.vbnw.nl/", AppMode: true},
	"internet": {Title: "Internet", URL: "https://duckduckgo.com/"},
	// Kantoor (LibreOffice, alleen Desktop). --nologo: geen splashvenster; --norestore: geen herstelvraag na een crash.
	"tekst":     {Title: "Tekstverwerker", Native: true, DesktopOnly: true, Cmd: []string{"soffice", "--nologo", "--norestore", "--writer"}},
	"rekenblad": {Title: "Spreadsheet", Native: true, DesktopOnly: true, Cmd: []string{"soffice", "--nologo", "--norestore", "--calc"}},
	// Bestandsbeheer (PCManFM, een GTK2-programma): mappen en USB-sticks. GTK kent --class; het donkere thema staat in /etc/gtk-2.0/gtkrc.
	"bestanden": {Title: "Bestanden", Native: true, DesktopOnly: true, OpenHome: true,
		Cmd: []string{"pcmanfm", "--class=" + appClass, "--no-desktop"}},
}

const appClass = "vhnw-app"

// gpuSoftware is true als in /etc/vhnw/gpu het woord "software" staat (noodstand zonder hardwareversnelling).
func gpuSoftware() bool {
	b, err := os.ReadFile("/etc/vhnw/gpu")
	return err == nil && strings.TrimSpace(string(b)) == "software"
}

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
	// HOME expliciet: programma's als LibreOffice en PCManFM bewaren hun instellingen daar, nooit in de map van root.
	full := []string{"-u", user, "--", "env", "HOME=/home/" + user, "DISPLAY=" + display, "XAUTHORITY=" + xauth}
	// Geluid (PipeWire) en de sessiebus draaien in /run/user/<uid>; zonder dit vindt Chromium geen geluidskaart.
	if rd := runtimeDir(); rd != "" {
		full = append(full, "XDG_RUNTIME_DIR="+rd)
		if _, err := os.Stat(rd + "/bus"); err == nil {
			full = append(full, "DBUS_SESSION_BUS_ADDRESS=unix:path="+rd+"/bus")
		}
	}
	full = append(full, name)
	full = append(full, args...)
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
	// Kind: "files" voor de bestandsbeheerder, anders leeg (browser-apps). Zo kan het bureaublad een open bestandsbeheerder weer naar voren halen.
	Kind string `json:"kind"`
}

// De WM_CLASS-kolom kan spaties bevatten (bijv. "chromium (/pad).vhnw-app"), dus we zoeken ".vhnw-app" en lezen daarna host en titel.
// Groep 3 is het deel van de klasse voor ".vhnw-app" (de programmanaam, zoals "chromium" of "pcmanfm").
var wmctrlRe = regexp.MustCompile(`^(0x[0-9a-fA-F]+)\s+(-?\d+)\s+(.*)\.` + appClass + `\s+(\S+)\s*(.*)$`)

// officeRe herkent de hoofdvensters van LibreOffice (WM_CLASS "libreoffice-writer", "libreoffice-calc", ...).
// LibreOffice geeft zijn vensters geen klasse "vhnw-app" mee, dus die zoeken we op eigen klasse.
var officeRe = regexp.MustCompile(`^(0x[0-9a-fA-F]+)\s+(-?\d+)\s+\S+\.libreoffice-[a-z0-9]+\s+(\S+)\s*(.*)$`)

// niet-hoofdvenstertypen: dialogen, menu's, splash enz. komen niet als eigen knop in de taakbalk
var nonMainWindowTypes = []string{"DIALOG", "SPLASH", "UTILITY", "TOOLBAR", "MENU", "POPUP", "TOOLTIP", "NOTIFICATION", "COMBO", "DND", "DOCK"}

// isMainWindow is true voor een gewoon hoofdvenster. Staat er geen vensterttype, dan rekenen we het ook als hoofdvenster.
func isMainWindow(typeProp string) bool {
	up := strings.ToUpper(typeProp)
	for _, t := range nonMainWindowTypes {
		if strings.Contains(up, "_NET_WM_WINDOW_TYPE_"+t) {
			return false
		}
	}
	return true
}

// windowKind bepaalt uit de programmanaam in de WM_CLASS-kolom welk soort app het venster is.
func windowKind(classPrefix string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(classPrefix)), "pcmanfm") {
		return "files"
	}
	return ""
}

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
		if m := wmctrlRe.FindStringSubmatch(line); m != nil {
			wins = append(wins, winInfo{ID: m[1], Title: strings.TrimSpace(m[5]), Active: strings.EqualFold(m[1], active), Kind: windowKind(m[3])})
			continue
		}
		if m := officeRe.FindStringSubmatch(line); m != nil {
			// alleen hoofdvensters (geen dialogen of menu's): vraag het venstertype op
			tp, _ := guiRun(2*time.Second, "xprop", "-id", m[1], "_NET_WM_WINDOW_TYPE")
			if !isMainWindow(tp) {
				continue
			}
			wins = append(wins, winInfo{ID: m[1], Title: strings.TrimSpace(m[4]), Active: strings.EqualFold(m[1], active), Kind: "office"})
		}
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
	if def.Native {
		// gewoon programma (bijv. de bestandsbeheerder), als de schermgebruiker en met vaste, vooraf bepaalde argumenten
		if ed, _ := readEdition(); def.DesktopOnly && ed != "desktop" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "deze app is er alleen in de Desktop-uitvoering"})
			return
		}
		nargs := append([]string{}, def.Cmd[1:]...)
		if def.OpenHome {
			u, _, _ := guiEnv()
			nargs = append(nargs, "/home/"+u)
		}
		cmd := guiCmd(def.Cmd[0], nargs...)
		if err := cmd.Start(); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "kon het programma niet starten"})
			return
		}
		go func() { _ = cmd.Wait() }()
		writeJSON(w, http.StatusOK, map[string]string{"status": "gestart", "title": def.Title})
		return
	}
	user, _, _ := guiEnv()
	args := []string{
		"--class=" + appClass,
		"--user-data-dir=/home/" + user + "/.config/vhnw-apps",
		"--no-first-run", "--noerrdialogs", "--disable-infobars",
		"--password-store=basic", "--lang=nl", "--accept-lang=nl-NL,nl", "--disable-sync", "--no-default-browser-check",
		"--disable-dev-shm-usage",
	}
	if gpuSoftware() {
		// noodstand: /etc/vhnw/gpu bevat "software" -> geen hardwareversnelling (voor schermen waar de GPU problemen geeft)
		args = append(args, "--disable-gpu", "--disable-features=Translate,TranslateUI")
	} else {
		// Hardwareversnelling voor video (VA-API) en weergave. Chromium valt zelf terug op software als de GPU niet werkt.
		// Let op: --enable-features / --disable-features mogen maar één keer voorkomen (de laatste wint), dus alles in één.
		args = append(args,
			"--ignore-gpu-blocklist", "--enable-gpu-rasterization",
			"--enable-features=VaapiVideoDecoder,VaapiIgnoreDriverChecks,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL",
			"--disable-features=Translate,TranslateUI,UseChromeOSDirectVideoDecoder")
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
