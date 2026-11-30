package web

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/koenbellens/vhnw/internal/system"
)

// Alles in dit bestand draait via localOnly (zie server.go): alleen het scherm van dit apparaat.

// run draait een commando (zonder shell) met een tijdslimiet en geeft stdout+stderr terug.
func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// splitTerse splitst een regel uit "nmcli -t": velden gescheiden door ':' met '\:' en '\\' als escape.
func splitTerse(line string) []string {
	var fields []string
	var cur strings.Builder
	esc := false
	for _, r := range line {
		switch {
		case esc:
			cur.WriteRune(r)
			esc = false
		case r == '\\':
			esc = true
		case r == ':':
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	return append(fields, cur.String())
}

// ---- netwerk ----

type netInfo struct {
	Kind       string `json:"kind"` // ethernet | wifi | none
	SSID       string `json:"ssid,omitempty"`
	Signal     int    `json:"signal,omitempty"`
	IP         string `json:"ip,omitempty"`
	WifiDevice bool   `json:"wifi_device"`
	Ethernet   bool   `json:"ethernet"`
}

func (s *Server) handleNet(w http.ResponseWriter, r *http.Request) {
	info := netInfo{Kind: "none"}
	wifiDev := ""
	ethDevs := map[string]bool{}
	if out, err := run(4*time.Second, "nmcli", "-t", "-f", "DEVICE,TYPE,STATE,CONNECTION", "device"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			f := splitTerse(line)
			if len(f) < 4 {
				continue
			}
			switch f[1] {
			case "wifi":
				info.WifiDevice = true
				if f[2] == "connected" {
					info.SSID = f[3]
					wifiDev = f[0]
				}
			case "ethernet":
				if f[2] == "connected" {
					info.Ethernet = true
					ethDevs[f[0]] = true
				}
			}
		}
	}
	switch {
	case info.Ethernet:
		info.Kind = "ethernet"
	case info.SSID != "":
		info.Kind = "wifi"
	}
	// Is er zowel een kabel als WiFi, dan bepaalt de route naar het internet welke van de twee telt (en welk IP-adres getoond wordt).
	routeDev, routeIP := defaultRoute()
	if routeDev != "" {
		switch {
		case ethDevs[routeDev]:
			info.Kind = "ethernet"
		case routeDev == wifiDev && info.SSID != "":
			info.Kind = "wifi"
		case strings.HasPrefix(routeDev, "ww"):
			info.Kind = "cellular" // 4G-modem (wwan0)
		}
	}
	if info.Kind == "wifi" {
		if out, err := run(4*time.Second, "nmcli", "-t", "-f", "IN-USE,SIGNAL", "device", "wifi", "list", "--rescan", "no"); err == nil {
			for _, line := range strings.Split(out, "\n") {
				f := splitTerse(line)
				if len(f) >= 2 && f[0] == "*" {
					info.Signal, _ = strconv.Atoi(f[1])
					break
				}
			}
		}
	}
	if routeIP != "" {
		info.IP = routeIP
	} else if out, err := run(2*time.Second, "hostname", "-I"); err == nil {
		if ips := strings.Fields(out); len(ips) > 0 {
			info.IP = ips[0]
		}
	}
	writeJSON(w, http.StatusOK, info)
}

var routeGetRe = regexp.MustCompile(`\bdev (\S+).*\bsrc (\S+)`)

// parseRouteGet haalt apparaat en bronadres uit de uitvoer van "ip route get".
func parseRouteGet(out string) (dev, ip string) {
	if m := routeGetRe.FindStringSubmatch(out); m != nil {
		return m[1], m[2]
	}
	return "", ""
}

// defaultRoute geeft het netwerkapparaat en het IP-adres waarmee dit apparaat het internet bereikt.
func defaultRoute() (dev, ip string) {
	out, err := run(2*time.Second, "ip", "-4", "route", "get", "1.1.1.1")
	if err != nil {
		return "", ""
	}
	return parseRouteGet(out)
}

type wifiNet struct {
	SSID     string `json:"ssid"`
	Signal   int    `json:"signal"`
	Security string `json:"security"`
	InUse    bool   `json:"in_use"`
}

func (s *Server) handleWifiScan(w http.ResponseWriter, r *http.Request) {
	out, err := run(20*time.Second, "nmcli", "-t", "-f", "IN-USE,SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", "yes")
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"networks": []wifiNet{}, "error": "geen WiFi-adapter gevonden of scannen mislukt"})
		return
	}
	best := map[string]wifiNet{}
	for _, line := range strings.Split(out, "\n") {
		f := splitTerse(line)
		if len(f) < 4 || f[1] == "" {
			continue
		}
		sig, _ := strconv.Atoi(f[2])
		n := wifiNet{SSID: f[1], Signal: sig, Security: f[3], InUse: f[0] == "*"}
		if old, ok := best[n.SSID]; !ok || n.Signal > old.Signal || n.InUse {
			if ok && old.InUse {
				n.InUse = true
			}
			best[n.SSID] = n
		}
	}
	list := make([]wifiNet, 0, len(best))
	for _, n := range best {
		list = append(list, n)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Signal > list[j].Signal })
	writeJSON(w, http.StatusOK, map[string]any{"networks": list})
}

func (s *Server) handleWifiConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		SSID     string `json:"ssid"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
		return
	}
	if in.SSID == "" || len(in.SSID) > 32 || strings.ContainsAny(in.SSID, "\n\r\x00") || len(in.Password) > 63 || strings.ContainsAny(in.Password, "\n\r\x00") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "netwerknaam of wachtwoord is ongeldig"})
		return
	}
	args := []string{"device", "wifi", "connect", in.SSID}
	if in.Password != "" {
		args = append(args, "password", in.Password)
	}
	out, err := run(45*time.Second, "nmcli", args...)
	if err != nil {
		msg := "verbinden is niet gelukt"
		low := strings.ToLower(out)
		switch {
		case strings.Contains(low, "secrets were required"), strings.Contains(low, "password"), strings.Contains(low, "802-11-wireless-security"):
			msg = "wachtwoord onjuist of ontbreekt"
		case strings.Contains(low, "no network with ssid"):
			msg = "netwerk niet gevonden (te ver weg?)"
		case strings.Contains(low, "timeout"):
			msg = "het netwerk reageerde niet op tijd"
		}
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": msg})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "verbonden"})
}

// ---- systeem ----

func isLiveSystem() bool {
	for _, p := range []string{"/run/live/medium", "/usr/lib/live/mount/medium"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// readEdition geeft de uitvoering van dit systeem ("miner" of "desktop", uit /etc/vhnw/edition) en de naam daarvan.
// Ontbreekt het bestand (oudere ISO's, of een Raspberry Pi), dan is het "miner".
func readEdition() (edition, label string) {
	edition = "miner"
	if b, err := os.ReadFile("/etc/vhnw/edition"); err == nil && strings.TrimSpace(string(b)) == "desktop" {
		edition = "desktop"
	}
	if edition == "desktop" {
		return edition, "VBNW Desktop"
	}
	return edition, "VHNW Mining-OS"
}

func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	osName := "Linux"
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
				osName = strings.Trim(v, `"`)
			}
		}
	}
	kernel, _ := run(2*time.Second, "uname", "-r")
	edition, label := readEdition()
	writeJSON(w, http.StatusOK, map[string]any{"hostname": host, "os": osName, "kernel": kernel, "live": isLiveSystem(), "cpus": cpuCount(), "mem_mb": system.TotalMemoryMB(), "edition": edition, "edition_label": label, "can_lock": canLock()})
}

// checkNewPassword controleert het wachtwoord voor de installatie. Geeft een melding terug, of "" als het goed is.
// Eisen: 8 tot 128 tekens, geen regeleinde of andere stuurtekens (die zouden de invoer van het installatiescript verstoren).
func checkNewPassword(pw string) string {
	n := utf8.RuneCountInString(pw)
	if n < 8 {
		return "kies een wachtwoord van minstens 8 tekens"
	}
	if n > 128 {
		return "het wachtwoord mag hoogstens 128 tekens zijn"
	}
	for _, r := range pw {
		if r < 0x20 || r == 0x7f {
			return "het wachtwoord mag geen stuurtekens bevatten"
		}
	}
	return ""
}

// canLock is true op een geïnstalleerd Desktop-systeem waar vhnw-install een wachtwoord heeft ingesteld (/etc/vhnw/can-lock).
// Zonder wachtwoord (live-USB, Mining) zou vergrendelen je buitensluiten, dus dan bestaat de knop niet.
func canLock() bool {
	_, err := os.Stat("/etc/vhnw/can-lock")
	return err == nil
}

func (s *Server) handlePower(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil || (in.Action != "poweroff" && in.Action != "reboot" && in.Action != "lock") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende actie"})
		return
	}
	if in.Action == "lock" {
		if !canLock() {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "vergrendelen kan pas als dit apparaat een wachtwoord heeft"})
			return
		}
		// logind stuurt het vergrendelverzoek naar de sessie; xss-lock (xinitrc) laat dan het inlogscherm zien
		if err := exec.Command("loginctl", "lock-sessions").Run(); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "vergrendelen mislukt"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "vergrendeld"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Action})
	go func() {
		time.Sleep(900 * time.Millisecond)
		_ = exec.Command("systemctl", in.Action).Run()
	}()
}

func (s *Server) handleAgentRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "herstart"})
	go func() {
		time.Sleep(700 * time.Millisecond)
		os.Exit(0) // systemd (Restart=always) start de agent opnieuw
	}()
}

// ---- instellingen (kleine, bewust beperkte set) ----

type settingsDTO struct {
	Pool             string `json:"pool"`
	TLS              bool   `json:"tls"`
	Wallet           string `json:"wallet"`
	Worker           string `json:"worker"`
	Threads          int    `json:"threads"`
	AutoStart        bool   `json:"auto_start"`
	CommunityEnabled bool   `json:"community_enabled"`
	DeviceName       string `json:"device_name"`
	Owner            string `json:"owner"`
}

var (
	poolRe   = regexp.MustCompile(`^[A-Za-z0-9.\-]{1,253}:\d{1,5}$`)
	walletRe = regexp.MustCompile(`^[A-Za-z0-9:._\-]{20,140}$`)
	workerRe = regexp.MustCompile(`^[A-Za-z0-9._\-]{0,40}$`)
)

func cleanLabel(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 40 {
		return "", false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	return s, true
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c := s.mgr.Config()
		writeJSON(w, http.StatusOK, settingsDTO{
			Pool: c.Pool, TLS: c.TLS, Wallet: c.Wallet, Worker: c.Worker, Threads: c.Threads, AutoStart: c.AutoStart,
			CommunityEnabled: c.Community.Enabled, DeviceName: c.Community.DeviceName, Owner: c.Community.Owner,
		})
	case http.MethodPost:
		var in settingsDTO
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		in.Pool = strings.TrimSpace(in.Pool)
		in.Wallet = strings.TrimSpace(in.Wallet)
		in.Worker = strings.TrimSpace(in.Worker)
		name, ok1 := cleanLabel(in.DeviceName)
		owner, ok2 := cleanLabel(in.Owner)
		switch {
		case !poolRe.MatchString(in.Pool):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pool moet de vorm adres:poort hebben, bijvoorbeeld hash.vbnw.nl:3333"})
			return
		case !walletRe.MatchString(in.Wallet):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "het wallet-adres lijkt niet te kloppen"})
			return
		case !workerRe.MatchString(in.Worker):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "de workernaam mag alleen letters, cijfers, punt, streepje en onderstreep bevatten"})
			return
		case !ok1 || !ok2:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "naam of eigenaar is te lang of bevat ongeldige tekens"})
			return
		case in.Threads < 0 || in.Threads > 256:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "aantal threads is ongeldig"})
			return
		}
		c := s.mgr.Config()
		communityChanged := c.Community.Enabled != in.CommunityEnabled || c.Community.DeviceName != name || c.Community.Owner != owner
		c.Pool, c.TLS, c.Wallet, c.Worker, c.Threads, c.AutoStart = in.Pool, in.TLS, in.Wallet, in.Worker, in.Threads, in.AutoStart
		c.Community.Enabled, c.Community.DeviceName, c.Community.Owner = in.CommunityEnabled, name, owner
		if err := c.Validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if s.configPath != "" {
			if err := c.Save(s.configPath); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "opslaan mislukt: " + err.Error()})
				return
			}
		}
		s.mgr.UpdateConfig(c)
		// Een nieuwe pool/wallet/threads geldt pas als de miner opnieuw start; de community-gegevens
		// leest de agent bij het opstarten, dus bij een wijziging daarvan herstarten we de hele agent.
		writeJSON(w, http.StatusOK, map[string]any{"status": "opgeslagen", "agent_restart": communityChanged})
		if communityChanged {
			go func() {
				time.Sleep(900 * time.Millisecond)
				os.Exit(0)
			}()
		} else {
			go func() {
				s.mgr.Stop()
				time.Sleep(1500 * time.Millisecond)
				s.mgr.Start()
			}()
		}
	default:
		http.Error(w, "methode niet toegestaan", http.StatusMethodNotAllowed)
	}
}

// ---- installeren op de interne schijf (alleen vanaf een live-USB) ----

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

type diskInfo struct {
	Path  string `json:"path"`
	Size  string `json:"size"`
	Model string `json:"model"`
}

func liveDisk() string {
	src, err := run(3*time.Second, "findmnt", "-n", "-o", "SOURCE", "/run/live/medium")
	if err != nil || src == "" {
		return ""
	}
	pk, err := run(3*time.Second, "lsblk", "-no", "pkname", src)
	if err != nil || pk == "" {
		return ""
	}
	return "/dev/" + strings.Fields(pk)[0]
}

func candidateDisks() []diskInfo {
	out, err := run(5*time.Second, "lsblk", "-dn", "-J", "-o", "NAME,SIZE,MODEL,TRAN,TYPE")
	if err != nil {
		return nil
	}
	var parsed struct {
		Blockdevices []struct {
			Name  string  `json:"name"`
			Size  string  `json:"size"`
			Model *string `json:"model"`
			Tran  *string `json:"tran"`
			Type  string  `json:"type"`
		} `json:"blockdevices"`
	}
	if json.Unmarshal([]byte(out), &parsed) != nil {
		return nil
	}
	live := liveDisk()
	var disks []diskInfo
	for _, d := range parsed.Blockdevices {
		if d.Type != "disk" || "/dev/"+d.Name == live {
			continue
		}
		if d.Tran != nil && *d.Tran == "usb" {
			continue
		}
		skip := false
		for _, p := range []string{"loop", "sr", "zram", "ram", "md", "dm-", "nbd", "fd"} {
			if strings.HasPrefix(d.Name, p) {
				skip = true
			}
		}
		if skip || (strings.HasPrefix(d.Name, "mmcblk") && (strings.Contains(d.Name, "boot") || strings.HasSuffix(d.Name, "rpmb"))) {
			continue
		}
		model := ""
		if d.Model != nil {
			model = strings.TrimSpace(*d.Model)
		}
		disks = append(disks, diskInfo{Path: "/dev/" + d.Name, Size: d.Size, Model: model})
	}
	return disks
}

var inst struct {
	mu    sync.Mutex
	state string // "" | bezig | klaar | fout
	lines []string
}

func (s *Server) handleInstallDisks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"live": isLiveSystem(), "disks": candidateDisks()})
}

func (s *Server) handleInstallStatus(w http.ResponseWriter, r *http.Request) {
	inst.mu.Lock()
	defer inst.mu.Unlock()
	lines := inst.lines
	if len(lines) > 60 {
		lines = lines[len(lines)-60:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": inst.state, "lines": lines})
}

func (s *Server) handleInstallStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "alleen POST", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Disk     string `json:"disk"`
		Confirm  string `json:"confirm"`
		Password string `json:"password"` // alleen voor de Desktop-uitvoering: het wachtwoord van de geïnstalleerde machine
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
		return
	}
	if !isLiveSystem() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "installeren kan alleen vanaf de live-USB"})
		return
	}
	if in.Confirm != "WISSEN" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "typ WISSEN om te bevestigen"})
		return
	}
	// Desktop: het wachtwoord is verplicht. Het gaat alleen via stdin naar het installatiescript (nooit als argument of in het logboek).
	stdin := "WISSEN\n"
	if ed, _ := readEdition(); ed == "desktop" {
		if msg := checkNewPassword(in.Password); msg != "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
			return
		}
		stdin += in.Password + "\n"
	}
	allowed := false
	for _, d := range candidateDisks() {
		if d.Path == in.Disk {
			allowed = true
		}
	}
	if !allowed {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "deze schijf is niet toegestaan"})
		return
	}
	inst.mu.Lock()
	if inst.state == "bezig" {
		inst.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "er loopt al een installatie"})
		return
	}
	inst.state, inst.lines = "bezig", []string{"Installatie gestart op " + in.Disk}
	inst.mu.Unlock()

	s.mgr.Stop() // geen mijnen tijdens het kopieren
	go func(disk string) {
		cmd := exec.Command("/usr/local/bin/vhnw-install", "--disk", disk)
		cmd.Stdin = strings.NewReader(stdin)
		pipe, err := cmd.StdoutPipe()
		if err == nil {
			cmd.Stderr = cmd.Stdout
			err = cmd.Start()
		}
		if err != nil {
			inst.mu.Lock()
			inst.state, inst.lines = "fout", append(inst.lines, "kon het installatiescript niet starten: "+err.Error())
			inst.mu.Unlock()
			return
		}
		sc := bufio.NewScanner(pipe)
		sc.Split(func(data []byte, atEOF bool) (int, []byte, error) {
			for i, b := range data {
				if b == '\n' || b == '\r' {
					return i + 1, data[:i], nil
				}
			}
			if atEOF && len(data) > 0 {
				return len(data), data, nil
			}
			return 0, nil, nil
		})
		for sc.Scan() {
			line := strings.TrimSpace(ansiRe.ReplaceAllString(sc.Text(), ""))
			if line == "" {
				continue
			}
			inst.mu.Lock()
			inst.lines = append(inst.lines, line)
			if len(inst.lines) > 400 {
				inst.lines = inst.lines[len(inst.lines)-400:]
			}
			inst.mu.Unlock()
		}
		werr := cmd.Wait()
		inst.mu.Lock()
		if werr != nil {
			var ee *exec.ExitError
			if errors.As(werr, &ee) {
				inst.lines = append(inst.lines, "installatie afgebroken (code "+strconv.Itoa(ee.ExitCode())+")")
			}
			inst.state = "fout"
		} else {
			inst.state = "klaar"
		}
		inst.mu.Unlock()
	}(in.Disk)
	writeJSON(w, http.StatusOK, map[string]string{"status": "gestart"})
}
