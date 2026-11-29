package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Geluid: volume en dempen van het standaard-uitvoerapparaat, via wpctl (WirePlumber/PipeWire).
// De agent draait als root; PipeWire draait in de sessie van de schermgebruiker. We spreken het daarom aan
// als die gebruiker, met zijn XDG_RUNTIME_DIR. Alleen vanaf de machine zelf (localOnly, zie server.go).

var wpVolRe = regexp.MustCompile(`^Volume:\s+([0-9.]+)(\s+\[MUTED\])?`)

// runtimeDir geeft /run/user/<uid> van de schermgebruiker, of "" als die niet bestaat.
func runtimeDir() string {
	u, _, _ := guiEnv()
	acc, err := user.Lookup(u)
	if err != nil {
		return ""
	}
	return "/run/user/" + acc.Uid
}

// wpctl voert een wpctl-opdracht uit als de schermgebruiker.
func wpctl(args ...string) (string, error) {
	u, _, _ := guiEnv()
	rd := runtimeDir()
	if rd == "" {
		return "", fmt.Errorf("geen gebruikerssessie")
	}
	full := append([]string{"-u", u, "--", "env", "XDG_RUNTIME_DIR=" + rd, "wpctl"}, args...)
	cmd := exec.Command("runuser", full...)
	done := make(chan struct{})
	var out []byte
	var err error
	go func() { out, err = cmd.CombinedOutput(); close(done) }()
	select {
	case <-done:
		return strings.TrimSpace(string(out)), err
	case <-time.After(3 * time.Second):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return "", fmt.Errorf("time-out")
	}
}

type audioSink struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

type audioState struct {
	Available bool        `json:"available"`
	Volume    int         `json:"volume"` // 0-100
	Muted     bool        `json:"muted"`
	Sinks     []audioSink `json:"sinks"` // beschikbare uitvoerapparaten (alleen getoond als er meer dan een is)
}

var wpSinkRe = regexp.MustCompile(`^[\s│├└─]*(\*)?\s*(\d+)\.\s+(.+?)\s+\[vol:`)

// parseSinks leest de lijst met uitvoerapparaten uit "wpctl status" (het stuk onder "Sinks:").
func parseSinks(status string) []audioSink {
	var res []audioSink
	in := false
	for _, line := range strings.Split(status, "\n") {
		if strings.Contains(line, "Sinks:") && !strings.Contains(line, "endpoints") {
			in = true
			continue
		}
		if !in {
			continue
		}
		if m := wpSinkRe.FindStringSubmatch(line); m != nil {
			id, _ := strconv.Atoi(m[2])
			res = append(res, audioSink{ID: id, Name: strings.TrimSpace(m[3]), Default: m[1] != ""})
			continue
		}
		// een nieuwe kop (Sink endpoints, Sources, ...) beëindigt het stuk
		if strings.Contains(line, "endpoints:") || strings.Contains(line, "Sources:") || strings.Contains(line, "Streams:") {
			break
		}
	}
	return res
}

func readAudio() audioState {
	out, err := wpctl("get-volume", "@DEFAULT_AUDIO_SINK@")
	if err != nil {
		return audioState{}
	}
	m := wpVolRe.FindStringSubmatch(out)
	if m == nil {
		return audioState{}
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return audioState{}
	}
	v := int(f*100 + 0.5)
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	st := audioState{Available: true, Volume: v, Muted: m[2] != ""}
	if status, err := wpctl("status"); err == nil {
		st.Sinks = parseSinks(status)
	}
	return st
}

func (s *Server) handleAudio(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var in struct {
			Volume *int  `json:"volume"`
			Mute   *bool `json:"mute"`
			Sink   *int  `json:"sink"` // id van het gekozen uitvoerapparaat
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		if in.Sink != nil {
			// alleen een apparaat dat nu in de lijst staat (nooit zomaar een getal doorgeven)
			status, err := wpctl("status")
			found := false
			if err == nil {
				for _, k := range parseSinks(status) {
					if k.ID == *in.Sink {
						found = true
					}
				}
			}
			if !found {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "dat geluidsapparaat bestaat niet (meer)"})
				return
			}
			// set-default bewaart de keuze: de gekozen uitvoer blijft de standaard, ook na opnieuw opstarten
			if _, err := wpctl("set-default", strconv.Itoa(*in.Sink)); err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "geluidsapparaat kiezen mislukt"})
				return
			}
		}
		if in.Volume != nil {
			v := *in.Volume
			if v < 0 || v > 100 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "volume moet tussen 0 en 100 liggen"})
				return
			}
			// -l 1.0: nooit boven 100% (anders vervormt het geluid en kan het luidsprekers beschadigen)
			if _, err := wpctl("set-volume", "-l", "1.0", "@DEFAULT_AUDIO_SINK@", fmt.Sprintf("%.2f", float64(v)/100)); err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "volume instellen mislukt"})
				return
			}
		}
		if in.Mute != nil {
			val := "0"
			if *in.Mute {
				val = "1"
			}
			if _, err := wpctl("set-mute", "@DEFAULT_AUDIO_SINK@", val); err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "dempen mislukt"})
				return
			}
		}
	} else if r.Method != http.MethodGet {
		http.Error(w, "alleen GET of POST", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, readAudio())
}
