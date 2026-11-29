package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Schermen: een tweede scherm vanzelf aanzetten en de plaats (links/rechts/spiegelen/uit) en stand (resolutie) laten kiezen.
// Het bureaublad met de taakbalk blijft op het hoofdscherm (het ingebouwde scherm van een laptop). Alleen vanaf de machine zelf.
// Alle namen en standen die naar xrandr gaan komen uit de uitvoer van xrandr zelf, nooit rechtstreeks uit het verzoek.

const screensFile = "/var/lib/vhnw/screens.json"

type screenSettings struct {
	Position string            `json:"position"` // left | right | mirror | off  (plaats van de externe schermen t.o.v. het hoofdscherm)
	Modes    map[string]string `json:"modes"`    // gekozen stand per uitvoer, bijv. "DP-1-1": "1440x900"
}

type xOutput struct {
	Name      string   `json:"name"`
	Connected bool     `json:"connected"`
	Primary   bool     `json:"primary"`
	Active    bool     `json:"active"`
	W         int      `json:"w"`
	H         int      `json:"h"`
	X         int      `json:"x"`
	Y         int      `json:"y"`
	Internal  bool     `json:"internal"`
	Modes     []string `json:"modes"`
	Current   string   `json:"current"`
	Preferred string   `json:"preferred"`
}

var (
	xrOutRe  = regexp.MustCompile(`^(\S+) (connected|disconnected)( primary)?(?: (\d+)x(\d+)\+(-?\d+)\+(-?\d+))?`)
	xrModeRe = regexp.MustCompile(`^\s+(\d+x\d+)\s+(.*)$`)
	modeOK   = regexp.MustCompile(`^\d{3,5}x\d{3,5}$`)
	nameOK   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
)

// parseXrandr leest de uitvoer van "xrandr --query".
func parseXrandr(out string) []xOutput {
	var res []xOutput
	for _, line := range strings.Split(out, "\n") {
		if m := xrOutRe.FindStringSubmatch(line); m != nil {
			o := xOutput{Name: m[1], Connected: m[2] == "connected", Primary: m[3] != ""}
			if m[4] != "" {
				o.Active = true
				o.W, _ = strconv.Atoi(m[4])
				o.H, _ = strconv.Atoi(m[5])
				o.X, _ = strconv.Atoi(m[6])
				o.Y, _ = strconv.Atoi(m[7])
			}
			up := strings.ToUpper(o.Name)
			o.Internal = strings.HasPrefix(up, "EDP") || strings.HasPrefix(up, "LVDS") || strings.HasPrefix(up, "DSI")
			res = append(res, o)
			continue
		}
		if len(res) == 0 {
			continue
		}
		if m := xrModeRe.FindStringSubmatch(line); m != nil {
			o := &res[len(res)-1]
			o.Modes = append(o.Modes, m[1])
			if strings.Contains(m[2], "*") {
				o.Current = m[1]
			}
			if strings.Contains(m[2], "+") && o.Preferred == "" {
				o.Preferred = m[1]
			}
		}
	}
	return res
}

func modeSize(m string) (int, int) {
	p := strings.SplitN(m, "x", 2)
	if len(p) != 2 {
		return 0, 0
	}
	w, _ := strconv.Atoi(p[0])
	h, _ := strconv.Atoi(p[1])
	return w, h
}

func hasMode(o xOutput, m string) bool {
	for _, x := range o.Modes {
		if x == m {
			return true
		}
	}
	return false
}

// pickMode kiest de stand voor een uitvoer: de bewaarde keuze als die bestaat, anders de voorkeursstand van het scherm.
func pickMode(o xOutput, set screenSettings) string {
	if m := set.Modes[o.Name]; m != "" && hasMode(o, m) {
		return m
	}
	if o.Preferred != "" {
		return o.Preferred
	}
	if len(o.Modes) > 0 {
		return o.Modes[0]
	}
	return ""
}

// splitScreens zoekt het hoofdscherm (ingebouwd of anders het gemarkeerde of eerste aangesloten scherm) en de externe schermen.
func splitScreens(outs []xOutput) (main *xOutput, ext []xOutput) {
	var conn []xOutput
	for _, o := range outs {
		if o.Connected {
			conn = append(conn, o)
		}
	}
	if len(conn) == 0 {
		return nil, nil
	}
	mi := -1
	for i, o := range conn {
		if o.Internal {
			mi = i
			break
		}
	}
	if mi < 0 {
		for i, o := range conn {
			if o.Primary {
				mi = i
				break
			}
		}
	}
	if mi < 0 {
		mi = 0
	}
	m := conn[mi]
	for i, o := range conn {
		if i != mi {
			ext = append(ext, o)
		}
	}
	return &m, ext
}

// layoutArgs bouwt de xrandr-argumenten voor de gekozen indeling. Leeg als er niets te doen is.
func layoutArgs(outs []xOutput, set screenSettings) []string {
	main, ext := splitScreens(outs)
	if main == nil {
		return nil
	}
	var args []string
	mainMode := pickMode(*main, set)
	if mainMode == "" {
		mainMode = main.Current
	}
	mw, mh := modeSize(mainMode)
	_ = mh
	if set.Position == "off" || len(ext) == 0 {
		for _, e := range ext {
			args = append(args, "--output", e.Name, "--off")
		}
		args = append(args, "--output", main.Name, "--mode", mainMode, "--pos", "0x0", "--primary")
		return args
	}
	switch set.Position {
	case "mirror":
		args = append(args, "--output", main.Name, "--mode", mainMode, "--pos", "0x0", "--primary")
		for _, e := range ext {
			if m := pickMode(e, set); m != "" {
				args = append(args, "--output", e.Name, "--mode", m, "--same-as", main.Name)
			}
		}
	case "left":
		x := 0
		for _, e := range ext {
			m := pickMode(e, set)
			if m == "" {
				continue
			}
			w, _ := modeSize(m)
			args = append(args, "--output", e.Name, "--mode", m, "--pos", fmt.Sprintf("%dx0", x))
			x += w
		}
		args = append(args, "--output", main.Name, "--mode", mainMode, "--pos", fmt.Sprintf("%dx0", x), "--primary")
	default: // right
		args = append(args, "--output", main.Name, "--mode", mainMode, "--pos", "0x0", "--primary")
		x := mw
		for _, e := range ext {
			m := pickMode(e, set)
			if m == "" {
				continue
			}
			w, _ := modeSize(m)
			args = append(args, "--output", e.Name, "--mode", m, "--pos", fmt.Sprintf("%dx0", x))
			x += w
		}
	}
	return args
}

func loadScreenSettings() screenSettings {
	s := screenSettings{Position: "right", Modes: map[string]string{}}
	if b, err := os.ReadFile(screensFile); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	switch s.Position {
	case "left", "right", "mirror", "off":
	default:
		s.Position = "right"
	}
	if s.Modes == nil {
		s.Modes = map[string]string{}
	}
	return s
}

func saveScreenSettings(s screenSettings) error {
	if err := os.MkdirAll("/var/lib/vhnw", 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(s)
	return os.WriteFile(screensFile, b, 0o644)
}

var screenMu sync.Mutex

func queryScreens() ([]xOutput, error) {
	out, err := guiRun(4*time.Second, "xrandr", "--query")
	if err != nil {
		return nil, err
	}
	return parseXrandr(out), nil
}

// applyScreens past de indeling toe.
func applyScreens(set screenSettings) error {
	outs, err := queryScreens()
	if err != nil {
		return err
	}
	args := layoutArgs(outs, set)
	if len(args) == 0 {
		return nil
	}
	_, err = guiRun(10*time.Second, "xrandr", args...)
	return err
}

type screensView struct {
	Available bool             `json:"available"`
	Position  string           `json:"position"`
	Outputs   []xOutput        `json:"outputs"`
	Saved     map[string]string `json:"saved_modes"`
}

func screensStatus() screensView {
	outs, err := queryScreens()
	if err != nil || len(outs) == 0 {
		return screensView{}
	}
	set := loadScreenSettings()
	v := screensView{Available: true, Position: set.Position, Saved: set.Modes}
	for _, o := range outs {
		if !o.Connected {
			continue
		}
		// hooguit 12 standen, de grootste eerst, zonder dubbelen
		ms := append([]string(nil), o.Modes...)
		sort.SliceStable(ms, func(i, j int) bool {
			wi, hi := modeSize(ms[i])
			wj, hj := modeSize(ms[j])
			return wi*hi > wj*hj
		})
		if len(ms) > 12 {
			ms = ms[:12]
		}
		o.Modes = ms
		v.Outputs = append(v.Outputs, o)
	}
	return v
}

// handleScreens: GET = stand. POST {"position":"left|right|mirror|off","output":"DP-1-1","mode":"1440x900"} (alles optioneel).
func (s *Server) handleScreens(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, screensStatus())
	case http.MethodPost:
		var in struct {
			Position string `json:"position"`
			Output   string `json:"output"`
			Mode     string `json:"mode"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		screenMu.Lock()
		defer screenMu.Unlock()
		set := loadScreenSettings()
		if in.Position != "" {
			switch in.Position {
			case "left", "right", "mirror", "off":
				set.Position = in.Position
			default:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende plaats"})
				return
			}
		}
		if in.Output != "" || in.Mode != "" {
			outs, err := queryScreens()
			if err != nil || !nameOK.MatchString(in.Output) || !modeOK.MatchString(in.Mode) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige stand"})
				return
			}
			ok := false
			for _, o := range outs {
				if o.Name == in.Output && o.Connected && hasMode(o, in.Mode) {
					ok = true
				}
			}
			if !ok {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "dat scherm kent deze stand niet"})
				return
			}
			set.Modes[in.Output] = in.Mode
		}
		if err := saveScreenSettings(set); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "de instelling kon niet worden bewaard"})
			return
		}
		if err := applyScreens(set); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "het scherm instellen is mislukt"})
			return
		}
		time.Sleep(500 * time.Millisecond)
		writeJSON(w, http.StatusOK, screensStatus())
	default:
		http.Error(w, "alleen GET of POST", http.StatusMethodNotAllowed)
	}
}

// RunScreens let op het aan- en afsluiten van schermen: een nieuw scherm gaat vanzelf aan volgens de bewaarde instelling,
// een scherm dat weg is gaat uit. Tijdens het opstarten wacht het tot de grafische sessie draait.
func (s *Server) RunScreens(ctx context.Context) {
	var lastSig string
	var lastTry time.Time
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		outs, err := queryScreens()
		if err != nil || len(outs) == 0 {
			continue
		}
		set := loadScreenSettings()
		need := false
		var sig strings.Builder
		for _, o := range outs {
			if o.Connected {
				sig.WriteString(o.Name + ";")
			}
			if o.Connected && !o.Active && set.Position != "off" {
				need = true
			}
			if !o.Connected && o.Active {
				need = true
			}
		}
		// ontkoppelde maar nog actieve uitvoer eerst uitzetten
		for _, o := range outs {
			if !o.Connected && o.Active {
				screenMu.Lock()
				_, _ = guiRun(6*time.Second, "xrandr", "--output", o.Name, "--off")
				screenMu.Unlock()
			}
		}
		if !need {
			lastSig = sig.String()
			continue
		}
		// niet bij elke tik opnieuw proberen als het misgaat
		if sig.String() == lastSig && time.Since(lastTry) < 20*time.Second {
			continue
		}
		lastSig, lastTry = sig.String(), time.Now()
		screenMu.Lock()
		_ = applyScreens(set)
		screenMu.Unlock()
	}
}
