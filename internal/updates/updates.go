// Package updates regelt de updates van Debian (beveiliging, browser, kernel, ...) op een VHNW-systeem.
//
// Principes (zie docs/UPDATE-VOORSTEL.md):
//   - Drie standen: "melden" (controleren en een melding tonen; de gebruiker installeert zelf), "auto" (alleen beveiligings-
//     en backports-updates installeren via unattended-upgrades) en "uit" (nooit iets zelf doen; er gaat niets over het netwerk).
//   - Een controle is een gewoon downloadverzoek aan de Debian-servers (apt-get update). Er wordt geen apparaat-ID of andere
//     gegevens meegestuurd en het staat los van de rapportage aan de hub.
//   - Alles wordt door apt gecontroleerd met de handtekeningen van Debian. De agent draait als root; de gebruiker niet.
package updates

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Mode string

const (
	ModeNotify Mode = "melden"
	ModeAuto   Mode = "auto"
	ModeOff    Mode = "uit"
)

// ValidMode geeft true voor een toegestane stand.
func ValidMode(m Mode) bool { return m == ModeNotify || m == ModeAuto || m == ModeOff }

const (
	checkEvery      = 24 * time.Hour
	firstCheckAfter = 15 * time.Minute // na het opstarten even wachten: het netwerk en de rest moeten eerst klaar zijn
	tickEvery       = 5 * time.Minute
	maxLines        = 300
	maxPackages     = 80
)

// Pkg is één beschikbare update.
type Pkg struct {
	Name     string `json:"name"`
	Old      string `json:"old"`
	New      string `json:"new"`
	Security bool   `json:"security"`
}

// Status is wat de gebruiker te zien krijgt.
type Status struct {
	Mode         Mode     `json:"mode"`
	State        string   `json:"state"` // "rustig" | "controleren" | "installeren"
	Live         bool     `json:"live"`  // op de live-USB hebben updates geen zin
	LastCheck    string   `json:"last_check"`
	Total        int      `json:"total"`
	Security     int      `json:"security"`
	Removals     int      `json:"removals"`
	Packages     []Pkg    `json:"packages"`
	RebootNeeded bool     `json:"reboot_needed"`
	Error        string   `json:"error"`
	Lines        []string `json:"lines"`
}

// Config zijn de paden en gedrag; in tests worden ze vervangen.
type Config struct {
	SettingsPath string // /etc/vhnw/updates.json
	StatePath    string // /var/lib/vhnw/updates-state.json
	DefaultMode  Mode   // bij ontbrekend bestand: Mining = auto, Desktop = melden
	AutoReboot   bool   // Mining: na een update die een herstart vraagt, 's nachts herstarten
	Live         func() bool
	Now          func() time.Time
	Uptime       func() time.Duration
	Run          func(ctx context.Context, timeout time.Duration, onLine func(string), name string, args ...string) (string, error)
	Running      func() string // draaiende kernel (uname -r)
	Kernels      func() []string
	Reboot       func() error
}

type Manager struct {
	cfg Config

	mu        sync.Mutex
	mode      Mode
	state     string
	lastCheck time.Time
	pkgs      []Pkg
	removals  int
	reboot    bool
	errMsg    string
	lines     []string
}

type persisted struct {
	Mode Mode `json:"mode"`
}
type stateFile struct {
	LastCheck string `json:"last_check"`
}

// New maakt een Manager en leest instellingen en laatste controle van schijf.
func New(cfg Config) *Manager {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Live == nil {
		cfg.Live = func() bool { return false }
	}
	if cfg.Run == nil {
		cfg.Run = runCmd
	}
	m := &Manager{cfg: cfg, mode: cfg.DefaultMode, state: "rustig"}
	if m.mode == "" {
		m.mode = ModeNotify
	}
	if b, err := os.ReadFile(cfg.SettingsPath); err == nil {
		var p persisted
		if json.Unmarshal(b, &p) == nil && ValidMode(p.Mode) {
			m.mode = p.Mode
		}
	}
	if b, err := os.ReadFile(cfg.StatePath); err == nil {
		var s stateFile
		if json.Unmarshal(b, &s) == nil {
			if t, err := time.Parse(time.RFC3339, s.LastCheck); err == nil {
				m.lastCheck = t
			}
		}
	}
	return m
}

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// SetMode bewaart de gekozen stand.
func (m *Manager) SetMode(mode Mode) error {
	if !ValidMode(mode) {
		return fmt.Errorf("onbekende stand")
	}
	m.mu.Lock()
	m.mode = mode
	m.mu.Unlock()
	b, _ := json.Marshal(persisted{Mode: mode})
	return writeAtomic(m.cfg.SettingsPath, b, 0o644)
}

// Status geeft een momentopname.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := Status{Mode: m.mode, State: m.state, Live: m.cfg.Live(), Removals: m.removals, RebootNeeded: m.reboot, Error: m.errMsg}
	if !m.lastCheck.IsZero() {
		st.LastCheck = m.lastCheck.Format(time.RFC3339)
	}
	st.Total = len(m.pkgs)
	for _, p := range m.pkgs {
		if p.Security {
			st.Security++
		}
	}
	st.Packages = append([]Pkg{}, m.pkgs...)
	if len(st.Packages) > maxPackages {
		st.Packages = st.Packages[:maxPackages]
	}
	st.Lines = append([]string{}, m.lines...)
	return st
}

func (m *Manager) addLine(s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return
	}
	m.mu.Lock()
	m.lines = append(m.lines, s)
	if len(m.lines) > maxLines {
		m.lines = m.lines[len(m.lines)-maxLines:]
	}
	m.mu.Unlock()
}

// busy zet de toestand als dat kan; geeft false als er al iets loopt.
func (m *Manager) begin(state string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != "rustig" {
		return false
	}
	m.state, m.errMsg = state, ""
	return true
}

func (m *Manager) end() {
	m.mu.Lock()
	m.state = "rustig"
	m.mu.Unlock()
}

// ---- apt ----

var aptEnvArgs = []string{"-o", "Acquire::Languages=none", "-o", "Acquire::http::Timeout=30", "-o", "Acquire::https::Timeout=30", "-o", "APT::Color=0"}

func aptArgs(first ...string) []string { return append(append([]string{}, aptEnvArgs...), first...) }

// Check haalt de pakketlijsten op en kijkt wat er te updaten valt.
func (m *Manager) Check(ctx context.Context) error {
	if m.cfg.Live() {
		return fmt.Errorf("updates werken pas nadat het systeem op de schijf is geïnstalleerd")
	}
	if !m.begin("controleren") {
		return fmt.Errorf("er loopt al een actie")
	}
	defer m.end()
	m.addLine("Controleren op updates ...")
	if _, err := m.cfg.Run(ctx, 6*time.Minute, m.addLine, "apt-get", aptArgs("-q", "update")...); err != nil {
		return m.fail("controleren mislukt: " + err.Error())
	}
	return m.refreshLocked(ctx, true)
}

func (m *Manager) fail(msg string) error {
	m.mu.Lock()
	m.errMsg = msg
	m.mu.Unlock()
	m.addLine(msg)
	return fmt.Errorf("%s", msg)
}

// refreshLocked rekent opnieuw uit wat er beschikbaar is (zonder te downloaden). Aanroeper heeft begin() gedaan.
func (m *Manager) refreshLocked(ctx context.Context, markChecked bool) error {
	out, err := m.cfg.Run(ctx, 2*time.Minute, nil, "apt-get", aptArgs("-s", "-o", "Debug::NoLocking=1", "dist-upgrade")...)
	if err != nil {
		return m.fail("de lijst met updates kon niet worden bepaald: " + err.Error())
	}
	pk, rem := ParseSimulation(out)
	m.mu.Lock()
	m.pkgs, m.removals = pk, rem
	if markChecked {
		m.lastCheck = m.cfg.Now()
	}
	last := m.lastCheck
	m.mu.Unlock()
	rb := m.needsReboot()
	m.mu.Lock()
	m.reboot = rb
	m.mu.Unlock()
	if markChecked {
		b, _ := json.Marshal(stateFile{LastCheck: last.Format(time.RFC3339)})
		_ = writeAtomic(m.cfg.StatePath, b, 0o644)
	}
	sec := 0
	for _, p := range pk {
		if p.Security {
			sec++
		}
	}
	m.addLine(fmt.Sprintf("Klaar: %d updates beschikbaar, waarvan %d voor de beveiliging.", len(pk), sec))
	return nil
}

// Install installeert alle beschikbare updates (stand "melden": de gebruiker drukt zelf op Installeren).
func (m *Manager) Install(ctx context.Context) error {
	if m.cfg.Live() {
		return fmt.Errorf("updates werken pas nadat het systeem op de schijf is geïnstalleerd")
	}
	if !m.begin("installeren") {
		return fmt.Errorf("er loopt al een actie")
	}
	defer m.end()
	m.mu.Lock()
	removals := m.removals
	m.mu.Unlock()
	if removals > 0 {
		return m.fail(fmt.Sprintf("deze updates zouden %d pakketten verwijderen; dat doen we niet vanzelf", removals))
	}
	m.addLine("Updates installeren ...")
	args := aptArgs("-y", "-q", "-o", "Dpkg::Options::=--force-confold", "-o", "Dpkg::Options::=--force-confdef", "dist-upgrade")
	if _, err := m.cfg.Run(ctx, 45*time.Minute, m.addLine, "apt-get", args...); err != nil {
		_ = m.refreshLocked(ctx, false)
		return m.fail("installeren mislukt: " + err.Error())
	}
	m.addLine("Updates geïnstalleerd.")
	return m.refreshLocked(ctx, false)
}

// installAuto installeert alleen beveiligings- en backports-updates via unattended-upgrades (stand "auto").
func (m *Manager) installAuto(ctx context.Context) error {
	if !m.begin("installeren") {
		return nil
	}
	defer m.end()
	m.addLine("Beveiligingsupdates installeren (automatisch) ...")
	if _, err := m.cfg.Run(ctx, 45*time.Minute, m.addLine, "unattended-upgrade", "-v"); err != nil {
		_ = m.refreshLocked(ctx, false)
		return m.fail("automatisch installeren mislukt: " + err.Error())
	}
	return m.refreshLocked(ctx, false)
}

// ---- herstart ----

// needsReboot is waar als er een nieuwere kernel is geïnstalleerd dan die nu draait, of als het systeem het zelf aangeeft.
func (m *Manager) needsReboot() bool {
	if _, err := os.Stat("/run/reboot-required"); err == nil {
		return true
	}
	if m.cfg.Running == nil || m.cfg.Kernels == nil {
		return false
	}
	return KernelNewer(m.cfg.Running(), m.cfg.Kernels())
}

// ---- planning ----

// Decide bepaalt of er nu gecontroleerd moet worden. last is het moment van de laatste controle (nul = nooit).
func Decide(mode Mode, live bool, now, last time.Time, uptime time.Duration) bool {
	if live || mode == ModeOff {
		return false
	}
	if last.IsZero() {
		return uptime >= firstCheckAfter
	}
	return now.Sub(last) >= checkEvery
}

// AutoRebootNow is waar als een automatische herstart nu mag: alleen in stand auto, als het gevraagd is en tussen 4 en 5 uur 's nachts.
func AutoRebootNow(mode Mode, enabled, needed bool, now time.Time) bool {
	return mode == ModeAuto && enabled && needed && now.Hour() == 4
}

// Run draait de planning tot ctx stopt. Stand "uit" doet niets (geen netwerkverkeer).
func (m *Manager) Run(ctx context.Context) {
	t := time.NewTicker(tickEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		m.tick(ctx)
	}
}

func (m *Manager) tick(ctx context.Context) {
	m.mu.Lock()
	mode, last, busy := m.mode, m.lastCheck, m.state != "rustig"
	m.mu.Unlock()
	if busy {
		return
	}
	var up time.Duration
	if m.cfg.Uptime != nil {
		up = m.cfg.Uptime()
	}
	if Decide(mode, m.cfg.Live(), m.cfg.Now(), last, up) {
		if err := m.Check(ctx); err != nil {
			return
		}
		if mode == ModeAuto {
			_ = m.installAuto(ctx)
		}
	}
	m.mu.Lock()
	needed := m.reboot
	m.mu.Unlock()
	if AutoRebootNow(mode, m.cfg.AutoReboot, needed, m.cfg.Now()) && m.cfg.Reboot != nil {
		m.addLine("Herstart na een update (nacht).")
		_ = m.cfg.Reboot()
	}
}

// ---- parsen ----

// Een regel uit "apt-get -s": Inst naam [oud] (nieuw Debian-Security:12/stable-security [amd64]) [..]
var instRe = regexp.MustCompile(`^Inst\s+(\S+)\s+(?:\[([^\]]+)\]\s+)?\((\S+)\s+([^\)]*?)\)`)

// ParseSimulation haalt uit de uitvoer van "apt-get -s dist-upgrade" de te installeren updates en het aantal verwijderingen.
func ParseSimulation(out string) ([]Pkg, int) {
	var pk []Pkg
	rem := 0
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "Remv "):
			rem++
		case strings.HasPrefix(line, "Inst "):
			m := instRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			origins := strings.ToLower(m[4])
			pk = append(pk, Pkg{Name: m[1], Old: m[2], New: m[3], Security: strings.Contains(origins, "security")})
		}
	}
	sort.SliceStable(pk, func(i, j int) bool {
		if pk[i].Security != pk[j].Security {
			return pk[i].Security
		}
		return pk[i].Name < pk[j].Name
	})
	return pk, rem
}

// versionKey zet "6.12.95+deb12-amd64" om in getallen, om kernels te kunnen vergelijken.
func versionKey(v string) []int {
	var out []int
	for _, f := range regexp.MustCompile(`\d+`).FindAllString(v, -1) {
		n, _ := strconv.Atoi(f)
		out = append(out, n)
	}
	return out
}

func lessKey(a, b []int) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}

// KernelNewer is waar als een van de geïnstalleerde kernels nieuwer is dan die nu draait.
func KernelNewer(running string, installed []string) bool {
	rk := versionKey(running)
	if len(rk) == 0 {
		return false
	}
	for _, k := range installed {
		if lessKey(rk, versionKey(k)) {
			return true
		}
	}
	return false
}

// ---- opdrachten uitvoeren ----

func runCmd(ctx context.Context, timeout time.Duration, onLine func(string), name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LANG=C", "LC_ALL=C", "DEBIAN_FRONTEND=noninteractive", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return "", err
	}
	var sb strings.Builder
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		sb.WriteString(line)
		sb.WriteByte('\n')
		if onLine != nil {
			onLine(line)
		}
	}
	err = cmd.Wait()
	if ctx.Err() == context.DeadlineExceeded {
		return sb.String(), fmt.Errorf("tijdslimiet bereikt")
	}
	return sb.String(), err
}

// InstalledKernels geeft de versies van de geïnstalleerde kernels (uit /boot/vmlinuz-*).
func InstalledKernels() []string {
	m, _ := filepath.Glob("/boot/vmlinuz-*")
	var out []string
	for _, f := range m {
		out = append(out, strings.TrimPrefix(filepath.Base(f), "vmlinuz-"))
	}
	return out
}
