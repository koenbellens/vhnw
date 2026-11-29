package updates

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const sampleSim = `NOTE: This is only a simulation!
Reading package lists...
Inst chromium [156.0.8078.114-1~deb12u1] (156.0.8078.130-1~deb12u1 Debian-Security:12/stable-security [amd64])
Inst chromium-l10n [156.0.8078.114-1~deb12u1] (156.0.8078.130-1~deb12u1 Debian-Security:12/stable-security [all])
Inst libc6 [2.36-9+deb12u14] (2.36-9+deb12u15 Debian:12.13/stable, Debian-Security:12/stable-security [amd64]) []
Inst linux-image-6.12.99+deb12-amd64 (6.12.99-1~bpo12+1 Debian Backports:12/bookworm-backports [amd64])
Inst linux-image-amd64 [6.12.95-1~bpo12+1] (6.12.99-1~bpo12+1 Debian Backports:12/bookworm-backports [amd64])
Inst tzdata [2025b-0+deb12u1] (2025c-0+deb12u1 Debian:12.13/stable-updates [all])
Conf chromium (156.0.8078.130-1~deb12u1 Debian-Security:12/stable-security [amd64])
`

func TestParseSimulation(t *testing.T) {
	pk, rem := ParseSimulation(sampleSim)
	if rem != 0 {
		t.Errorf("verwijderingen: %d", rem)
	}
	if len(pk) != 6 {
		t.Fatalf("verwachtte 6 updates, kreeg %d: %+v", len(pk), pk)
	}
	sec := map[string]bool{}
	for _, p := range pk {
		sec[p.Name] = p.Security
	}
	for _, n := range []string{"chromium", "chromium-l10n", "libc6"} {
		if !sec[n] {
			t.Errorf("%s hoort een beveiligingsupdate te zijn", n)
		}
	}
	for _, n := range []string{"tzdata", "linux-image-amd64", "linux-image-6.12.99+deb12-amd64"} {
		if sec[n] {
			t.Errorf("%s hoort geen beveiligingsupdate te zijn", n)
		}
	}
	// beveiliging eerst
	if !pk[0].Security || !pk[1].Security || !pk[2].Security || pk[3].Security {
		t.Errorf("sortering: beveiligingsupdates horen bovenaan: %+v", pk)
	}
	// een nieuw pakket zonder oude versie heeft geen [oud]
	for _, p := range pk {
		if p.Name == "linux-image-6.12.99+deb12-amd64" && p.Old != "" {
			t.Errorf("nieuw pakket heeft geen oude versie, kreeg %q", p.Old)
		}
		if p.Name == "chromium" && (p.Old != "156.0.8078.114-1~deb12u1" || p.New != "156.0.8078.130-1~deb12u1") {
			t.Errorf("chromium versies fout: %+v", p)
		}
	}
	_, rem = ParseSimulation("Remv oud-pakket [1.0]\nRemv nog-een [2.0]\nInst x [1] (2 Debian:12/stable [all])\n")
	if rem != 2 {
		t.Errorf("verwachtte 2 verwijderingen, kreeg %d", rem)
	}
}

func TestKernelNewer(t *testing.T) {
	cases := []struct {
		running   string
		installed []string
		want      bool
	}{
		{"6.12.95+deb12-amd64", []string{"6.12.95+deb12-amd64"}, false},
		{"6.12.95+deb12-amd64", []string{"6.12.95+deb12-amd64", "6.12.99+deb12-amd64"}, true},
		{"6.12.99+deb12-amd64", []string{"6.12.95+deb12-amd64", "6.12.99+deb12-amd64"}, false},
		{"6.1.0-30-amd64", []string{"6.12.95+deb12-amd64"}, true},
		{"6.12.9+deb12-amd64", []string{"6.12.10+deb12-amd64"}, true}, // 10 > 9, geen tekstvergelijking
		{"", []string{"6.12.95+deb12-amd64"}, false},
	}
	for _, c := range cases {
		if got := KernelNewer(c.running, c.installed); got != c.want {
			t.Errorf("KernelNewer(%q,%v)=%v, verwacht %v", c.running, c.installed, got, c.want)
		}
	}
}

func TestDecide(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	never := time.Time{}
	if Decide(ModeOff, false, now, never, 5*time.Hour) {
		t.Error("stand uit mag nooit controleren")
	}
	if Decide(ModeNotify, true, now, never, 5*time.Hour) {
		t.Error("live-systeem mag niet controleren")
	}
	if Decide(ModeNotify, false, now, never, 5*time.Minute) {
		t.Error("net opgestart: nog even wachten")
	}
	if !Decide(ModeNotify, false, now, never, 20*time.Minute) {
		t.Error("nooit gecontroleerd en 20 minuten aan: wel controleren")
	}
	if Decide(ModeNotify, false, now, now.Add(-23*time.Hour), time.Hour) {
		t.Error("23 uur geleden: nog niet")
	}
	if !Decide(ModeAuto, false, now, now.Add(-25*time.Hour), time.Hour) {
		t.Error("25 uur geleden: wel")
	}
}

func TestAutoRebootNow(t *testing.T) {
	night := time.Date(2026, 11, 29, 4, 30, 0, 0, time.Local)
	day := time.Date(2026, 11, 29, 14, 30, 0, 0, time.Local)
	if !AutoRebootNow(ModeAuto, true, true, night) {
		t.Error("auto, aan, nodig, 4 uur: herstarten")
	}
	for name, got := range map[string]bool{
		"overdag":       AutoRebootNow(ModeAuto, true, true, day),
		"niet nodig":    AutoRebootNow(ModeAuto, true, false, night),
		"uitgeschakeld": AutoRebootNow(ModeAuto, false, true, night),
		"melden":        AutoRebootNow(ModeNotify, true, true, night),
		"uit":           AutoRebootNow(ModeOff, true, true, night),
	} {
		if got {
			t.Errorf("%s: mag niet herstarten", name)
		}
	}
}

type fakeRun struct {
	mu     sync.Mutex
	calls  []string
	sim    string
	failOn string
}

func (f *fakeRun) run(ctx context.Context, timeout time.Duration, onLine func(string), name string, args ...string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	joined := name + " " + strings.Join(args, " ")
	if f.failOn != "" && strings.Contains(joined, f.failOn) {
		return "", fmt.Errorf("mislukt")
	}
	if strings.Contains(joined, " -s ") {
		return f.sim, nil
	}
	if onLine != nil {
		onLine("regel van " + name)
	}
	return "", nil
}

func newTest(t *testing.T, def Mode, f *fakeRun) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	m := New(Config{
		SettingsPath: filepath.Join(dir, "updates.json"),
		StatePath:    filepath.Join(dir, "state", "updates-state.json"),
		DefaultMode:  def,
		Live:         func() bool { return false },
		Now:          func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) },
		Run:          f.run,
		Running:      func() string { return "6.12.95+deb12-amd64" },
		Kernels:      func() []string { return []string{"6.12.95+deb12-amd64"} },
	})
	return m, dir
}

func TestCheckAndStatus(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, dir := newTest(t, ModeNotify, f)
	if err := m.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	st := m.Status()
	if st.Total != 6 || st.Security != 3 || st.State != "rustig" || st.LastCheck == "" {
		t.Errorf("status: %+v", st)
	}
	if st.Mode != ModeNotify {
		t.Errorf("stand %q", st.Mode)
	}
	// 'apt-get update' zonder vertalingen en met onze opties
	if !strings.Contains(f.calls[0], "Acquire::Languages=none") || !strings.HasSuffix(f.calls[0], "update") {
		t.Errorf("eerste opdracht: %q", f.calls[0])
	}
	// laatste controle wordt bewaard en teruggelezen
	if _, err := os.Stat(filepath.Join(dir, "state", "updates-state.json")); err != nil {
		t.Errorf("state niet bewaard: %v", err)
	}
	m2 := New(Config{SettingsPath: filepath.Join(dir, "updates.json"), StatePath: filepath.Join(dir, "state", "updates-state.json"), Run: f.run})
	if m2.Status().LastCheck == "" {
		t.Error("laatste controle moet na herstart onthouden zijn")
	}
}

func TestInstallRefusesRemovalsAndLive(t *testing.T) {
	f := &fakeRun{sim: "Remv belangrijk [1]\nInst x [1] (2 Debian:12/stable [all])\n"}
	m, _ := newTest(t, ModeNotify, f)
	if err := m.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "verwijderen") {
		t.Errorf("verwachtte weigering wegens verwijderingen, kreeg %v", err)
	}
	for _, c := range f.calls {
		if strings.Contains(c, "dist-upgrade") && !strings.Contains(c, " -s ") {
			t.Errorf("er mag niet echt geïnstalleerd zijn: %q", c)
		}
	}
	live := New(Config{SettingsPath: filepath.Join(t.TempDir(), "u.json"), StatePath: filepath.Join(t.TempDir(), "s.json"), Live: func() bool { return true }, Run: f.run})
	if live.Check(context.Background()) == nil || live.Install(context.Background()) == nil {
		t.Error("op de live-USB moeten controleren en installeren geweigerd worden")
	}
}

func TestInstallRunsDistUpgradeNoninteractive(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, _ := newTest(t, ModeNotify, f)
	_ = m.Check(context.Background())
	if err := m.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range f.calls {
		if strings.Contains(c, "-y") && strings.Contains(c, "--force-confold") && strings.HasSuffix(c, "dist-upgrade") {
			found = true
		}
	}
	if !found {
		t.Errorf("dist-upgrade met -y en force-confold niet gevonden: %v", f.calls)
	}
}

func TestSetModePersistsAndValidates(t *testing.T) {
	f := &fakeRun{}
	m, dir := newTest(t, ModeNotify, f)
	if err := m.SetMode("onzin"); err == nil {
		t.Error("onbekende stand moet geweigerd worden")
	}
	if err := m.SetMode(ModeOff); err != nil {
		t.Fatal(err)
	}
	m2 := New(Config{SettingsPath: filepath.Join(dir, "updates.json"), StatePath: filepath.Join(dir, "state.json"), DefaultMode: ModeNotify})
	if m2.Status().Mode != ModeOff {
		t.Errorf("stand niet onthouden: %q", m2.Status().Mode)
	}
	// ontbrekend of kapot bestand: terug naar de standaard van deze uitvoering
	_ = os.WriteFile(filepath.Join(dir, "updates.json"), []byte("{kapot"), 0o644)
	m3 := New(Config{SettingsPath: filepath.Join(dir, "updates.json"), StatePath: filepath.Join(dir, "state.json"), DefaultMode: ModeAuto})
	if m3.Status().Mode != ModeAuto {
		t.Errorf("kapot bestand: verwachtte standaard auto, kreeg %q", m3.Status().Mode)
	}
}

func TestOffModeNeverRunsAnything(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, _ := newTest(t, ModeOff, f)
	m.cfg.Uptime = func() time.Duration { return 10 * time.Hour }
	m.tick(context.Background())
	if len(f.calls) != 0 {
		t.Errorf("stand uit: er mag niets gedraaid zijn, maar: %v", f.calls)
	}
}

func TestAutoModeInstallsViaUnattendedUpgrade(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, _ := newTest(t, ModeAuto, f)
	m.cfg.Uptime = func() time.Duration { return time.Hour }
	m.tick(context.Background())
	var sawUpdate, sawUU bool
	for _, c := range f.calls {
		if strings.HasSuffix(c, " update") {
			sawUpdate = true
		}
		if strings.HasPrefix(c, "unattended-upgrade") {
			sawUU = true
		}
		if strings.HasSuffix(c, "dist-upgrade") && !strings.Contains(c, " -s ") {
			t.Errorf("auto mag geen volledige dist-upgrade doen: %q", c)
		}
	}
	if !sawUpdate || !sawUU {
		t.Errorf("verwachtte apt-get update en unattended-upgrade: %v", f.calls)
	}
}

func TestNotifyModeChecksButNeverInstalls(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, _ := newTest(t, ModeNotify, f)
	m.cfg.Uptime = func() time.Duration { return time.Hour }
	m.tick(context.Background())
	for _, c := range f.calls {
		if strings.HasPrefix(c, "unattended-upgrade") || (strings.HasSuffix(c, "dist-upgrade") && !strings.Contains(c, " -s ")) {
			t.Errorf("melden mag niets installeren: %q", c)
		}
	}
	if m.Status().Total == 0 {
		t.Error("melden moet wel de lijst bijwerken")
	}
}

func TestRebootFlagFromKernel(t *testing.T) {
	f := &fakeRun{sim: sampleSim}
	m, _ := newTest(t, ModeNotify, f)
	m.cfg.Kernels = func() []string { return []string{"6.12.95+deb12-amd64", "6.12.99+deb12-amd64"} }
	_ = m.Check(context.Background())
	if !m.Status().RebootNeeded {
		t.Error("nieuwere kernel geïnstalleerd: herstart nodig")
	}
}
