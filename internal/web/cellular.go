package web

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 4G/LTE: een ingebouwde of USB-modem via ModemManager en NetworkManager. Alleen vanaf de machine zelf (localOnly).
// De verbinding staat standaard UIT (geen mobiele data verbruiken zonder dat de gebruiker dat wil); aan/uit gaat via POST.

const (
	cellConn   = "vhnw-4g"
	defaultAPN = "internet"
)

var apnRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,63}$`)

type cellState struct {
	Available bool   `json:"available"`          // er is een modem
	State     string `json:"state"`              // ModemManager-status: registered, searching, locked, ...
	Operator  string `json:"operator,omitempty"` // bijv. Odido
	Tech      string `json:"tech,omitempty"`     // lte, umts, ...
	Signal    int    `json:"signal"`             // 0-100
	Locked    bool   `json:"locked"`             // simkaart wil een pincode (nog niet ondersteund)
	NoSIM     bool   `json:"no_sim"`
	Connected bool   `json:"connected"`
	IP        string `json:"ip,omitempty"`
	APN       string `json:"apn"`
	User      string `json:"user"`     // gebruikersnaam van de provider (indien ingesteld)
	HasPass   bool   `json:"has_pass"` // er is een wachtwoord opgeslagen (het wachtwoord zelf geven we nooit terug)
}

type mmcliOut struct {
	Modem struct {
		ThreeGPP struct {
			Operator string `json:"operator-name"`
		} `json:"3gpp"`
		Generic struct {
			Access []string `json:"access-technologies"`
			Signal struct {
				Value string `json:"value"`
			} `json:"signal-quality"`
			State  string `json:"state"`
			Unlock string `json:"unlock-required"`
			SIM    string `json:"sim"`
		} `json:"generic"`
	} `json:"modem"`
}

// parseMmcli leest de JSON van "mmcli -m any -J".
func parseMmcli(js string) (cellState, bool) {
	var o mmcliOut
	if err := json.Unmarshal([]byte(js), &o); err != nil || o.Modem.Generic.State == "" {
		return cellState{}, false
	}
	g := o.Modem.Generic
	st := cellState{Available: true, State: g.State}
	if g.Unlock == "sim-pin" || g.Unlock == "sim-puk" {
		st.Locked = true
	}
	if g.SIM == "" || g.SIM == "--" || g.State == "failed" {
		st.NoSIM = g.SIM == "" || g.SIM == "--"
	}
	if o.Modem.ThreeGPP.Operator != "--" {
		st.Operator = o.Modem.ThreeGPP.Operator
	}
	if len(g.Access) > 0 && g.Access[0] != "--" {
		st.Tech = g.Access[0]
	}
	st.Signal, _ = strconv.Atoi(g.Signal.Value)
	return st, true
}

// gsmDevice geeft het NetworkManager-apparaat van de modem en of het verbonden is.
func gsmDevice() (dev string, connected bool) {
	out, err := run(4*time.Second, "nmcli", "-t", "-f", "DEVICE,TYPE,STATE", "device")
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(out, "\n") {
		f := splitTerse(line)
		if len(f) >= 3 && f[1] == "gsm" {
			return f[0], f[2] == "connected"
		}
	}
	return "", false
}

func cellAPN() string {
	if out, err := run(3*time.Second, "nmcli", "-g", "gsm.apn", "connection", "show", cellConn); err == nil && out != "" && out != "--" {
		return out
	}
	return defaultAPN
}

func readCellular() cellState {
	out, err := run(5*time.Second, "mmcli", "-m", "any", "-J")
	if err != nil {
		return cellState{APN: defaultAPN}
	}
	st, ok := parseMmcli(out)
	if !ok {
		return cellState{APN: defaultAPN}
	}
	st.APN = cellAPN()
	if u, err := run(3*time.Second, "nmcli", "-g", "gsm.username", "connection", "show", cellConn); err == nil && u != "--" {
		st.User = u
	}
	if p, err := run(3*time.Second, "nmcli", "-s", "-g", "gsm.password", "connection", "show", cellConn); err == nil && p != "" && p != "--" {
		st.HasPass = true
	}
	if dev, up := gsmDevice(); dev != "" {
		st.Connected = up
		if up {
			if ip, err := run(3*time.Second, "nmcli", "-g", "IP4.ADDRESS", "device", "show", dev); err == nil {
				if i := strings.IndexAny(ip, "/\n"); i > 0 {
					ip = ip[:i]
				}
				st.IP = strings.TrimSpace(ip)
			}
		}
	}
	return st
}

// loginOK: gebruikersnaam of wachtwoord van de provider; geen stuurtekens, maximaal 64 tekens.
func loginOK(s string) bool {
	if len(s) > 64 {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// ensureCellConn maakt de verbinding aan (zonder automatisch starten) of past de gegevens aan.
// user en pass: nil = ongewijzigd laten, "" = wissen.
func ensureCellConn(apn string, user, pass *string) error {
	args := []string{"gsm.apn", apn, "connection.autoconnect", "no"}
	if user != nil {
		args = append(args, "gsm.username", *user)
	}
	if pass != nil {
		args = append(args, "gsm.password", *pass, "gsm.password-flags", "0")
	}
	if _, err := run(3*time.Second, "nmcli", "-g", "connection.id", "connection", "show", cellConn); err != nil {
		_, err := run(10*time.Second, "nmcli", append([]string{"connection", "add", "type", "gsm", "con-name", cellConn, "ifname", "*"}, args...)...)
		return err
	}
	_, err := run(10*time.Second, "nmcli", append([]string{"connection", "modify", cellConn}, args...)...)
	return err
}

// handleCellular: GET = stand. POST {"enable":true|false,"apn":"internet"}.
func (s *Server) handleCellular(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var in struct {
			Enable *bool   `json:"enable"`
			APN    *string `json:"apn"`
			User   *string `json:"user"`
			Pass   *string `json:"password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil || (in.Enable == nil && in.APN == nil && in.User == nil && in.Pass == nil) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		cur := readCellular()
		if !cur.Available {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "geen 4G-modem gevonden"})
			return
		}
		apn := cur.APN
		if in.APN != nil {
			apn = strings.TrimSpace(*in.APN)
			if !apnRe.MatchString(apn) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige APN-naam"})
				return
			}
		}
		if (in.User != nil && !loginOK(*in.User)) || (in.Pass != nil && !loginOK(*in.Pass)) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige gebruikersnaam of wachtwoord (maximaal 64 tekens)"})
			return
		}
		if in.Enable != nil && *in.Enable {
			if cur.NoSIM || cur.Locked {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "de simkaart ontbreekt of heeft een pincode"})
				return
			}
			if err := ensureCellConn(apn, in.User, in.Pass); err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "4G-verbinding aanmaken mislukt"})
				return
			}
			if _, err := run(45*time.Second, "nmcli", "-w", "40", "connection", "up", cellConn); err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": "4G verbinden mislukt (geen bereik of verkeerde APN?)"})
				return
			}
		} else if in.Enable != nil {
			_, _ = run(15*time.Second, "nmcli", "connection", "down", cellConn)
		} else if err := ensureCellConn(apn, in.User, in.Pass); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "APN opslaan mislukt"})
			return
		}
	default:
		http.Error(w, "alleen GET of POST", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, readCellular())
}
