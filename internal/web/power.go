package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Batterij en helderheid van het scherm, uit /sys (zoals de kernel ze aanbiedt). Alleen vanaf de machine zelf (localOnly, zie server.go).
// Helderheid schrijven mag alleen root; de agent draait als root.

const (
	powerSupplyDir = "/sys/class/power_supply"
	backlightDir   = "/sys/class/backlight"
	minBrightness  = 5 // procent: nooit helemaal zwart, anders zie je niets meer
)

func readInt(path string) (int64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func readStr(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

type batteryInfo struct {
	Present  bool   `json:"present"`
	Percent  int    `json:"percent"`
	Status   string `json:"status"`    // charging | discharging | full | unknown
	AC       bool   `json:"ac"`        // netstroom aangesloten
	Minutes  int    `json:"minutes"`   // geschatte tijd tot leeg (ontladen) of vol (laden); 0 = onbekend
	HasLight bool   `json:"has_light"` // schermhelderheid is te regelen
	Light    int    `json:"light"`     // helderheid in procenten
}

// readBattery leest de eerste accu. Zonder accu (desktop-pc) is Present onwaar.
func readBattery(supplyDir, lightDir string) batteryInfo {
	var info batteryInfo
	entries, _ := filepath.Glob(filepath.Join(supplyDir, "*"))
	for _, e := range entries {
		switch readStr(filepath.Join(e, "type")) {
		case "Mains", "USB":
			if v, ok := readInt(filepath.Join(e, "online")); ok && v == 1 {
				info.AC = true
			}
		case "Battery":
			if info.Present {
				continue
			}
			if scope := readStr(filepath.Join(e, "scope")); scope == "Device" {
				continue // bijv. de accu van een draadloze muis
			}
			cap, ok := readInt(filepath.Join(e, "capacity"))
			if !ok {
				continue
			}
			info.Present = true
			info.Percent = int(cap)
			switch strings.ToLower(readStr(filepath.Join(e, "status"))) {
			case "charging":
				info.Status = "charging"
			case "discharging":
				info.Status = "discharging"
			case "full":
				info.Status = "full"
			default:
				info.Status = "unknown"
			}
			// resterende tijd: energie (of lading) gedeeld door het vermogen (of de stroom)
			now, ok1 := readInt(filepath.Join(e, "energy_now"))
			full, ok2 := readInt(filepath.Join(e, "energy_full"))
			rate, ok3 := readInt(filepath.Join(e, "power_now"))
			if !(ok1 && ok2 && ok3) {
				now, ok1 = readInt(filepath.Join(e, "charge_now"))
				full, ok2 = readInt(filepath.Join(e, "charge_full"))
				rate, ok3 = readInt(filepath.Join(e, "current_now"))
			}
			if ok1 && ok2 && ok3 && rate > 0 {
				switch info.Status {
				case "discharging":
					info.Minutes = int(now * 60 / rate)
				case "charging":
					if full > now {
						info.Minutes = int((full - now) * 60 / rate)
					}
				}
				if info.Minutes > 99*60 {
					info.Minutes = 0
				}
			}
		}
	}
	if dev, max := findBacklight(lightDir); dev != "" && max > 0 {
		if cur, ok := readInt(filepath.Join(dev, "brightness")); ok {
			info.HasLight = true
			info.Light = int((cur*100 + max/2) / max)
		}
	}
	return info
}

// findBacklight geeft de map en de maximale waarde van het eerste schermlicht.
func findBacklight(dir string) (string, int64) {
	entries, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, e := range entries {
		if max, ok := readInt(filepath.Join(e, "max_brightness")); ok && max > 0 {
			return e, max
		}
	}
	return "", 0
}

// setBacklight zet de helderheid op een percentage (minimaal minBrightness, maximaal 100).
func setBacklight(dir string, percent int) error {
	dev, max := findBacklight(dir)
	if dev == "" {
		return os.ErrNotExist
	}
	if percent < minBrightness {
		percent = minBrightness
	}
	if percent > 100 {
		percent = 100
	}
	v := (int64(percent)*max + 50) / 100
	if v < 1 {
		v = 1
	}
	return os.WriteFile(filepath.Join(dev, "brightness"), []byte(strconv.FormatInt(v, 10)), 0o644)
}

func (s *Server) handleBattery(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, readBattery(powerSupplyDir, backlightDir))
}

// handleBrightness: GET = stand. POST {"percent":60} of {"delta":10} (of -10).
func (s *Server) handleBrightness(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var in struct {
			Percent *int `json:"percent"`
			Delta   *int `json:"delta"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&in); err != nil || (in.Percent == nil && in.Delta == nil) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		cur := readBattery(powerSupplyDir, backlightDir)
		if !cur.HasLight {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "de helderheid van dit scherm is niet te regelen"})
			return
		}
		p := cur.Light
		if in.Percent != nil {
			p = *in.Percent
		} else {
			d := *in.Delta
			if d > 50 {
				d = 50
			}
			if d < -50 {
				d = -50
			}
			p += d
		}
		if p < 0 || p > 150 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "helderheid moet tussen 0 en 100 liggen"})
			return
		}
		if err := setBacklight(backlightDir, p); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "helderheid instellen mislukt"})
			return
		}
	default:
		http.Error(w, "alleen GET of POST", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, readBattery(powerSupplyDir, backlightDir))
}
