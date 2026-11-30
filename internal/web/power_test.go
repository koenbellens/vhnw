package web

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadBatteryDischarging(t *testing.T) {
	sup := t.TempDir()
	bat := filepath.Join(sup, "BAT0")
	write(t, bat, "type", "Battery")
	write(t, bat, "capacity", "80")
	write(t, bat, "status", "Discharging")
	write(t, bat, "energy_now", "30000000") // 30 Wh
	write(t, bat, "energy_full", "40000000")
	write(t, bat, "power_now", "6000000") // 6 W -> 5 uur
	ac := filepath.Join(sup, "AC")
	write(t, ac, "type", "Mains")
	write(t, ac, "online", "0")
	b := readBattery(sup, filepath.Join(t.TempDir(), "geen"))
	if !b.Present || b.Percent != 80 || b.Status != "discharging" || b.AC || b.Minutes != 300 || b.HasLight {
		t.Fatalf("onverwacht: %+v", b)
	}
}

func TestReadBatteryChargingWithLight(t *testing.T) {
	sup := t.TempDir()
	bat := filepath.Join(sup, "BAT0")
	write(t, bat, "type", "Battery")
	write(t, bat, "capacity", "50")
	write(t, bat, "status", "Charging")
	write(t, bat, "charge_now", "2000000") // 2000 mAh
	write(t, bat, "charge_full", "4000000")
	write(t, bat, "current_now", "2000000") // 2000 mA -> 1 uur
	ac := filepath.Join(sup, "ADP1")
	write(t, ac, "type", "Mains")
	write(t, ac, "online", "1")
	// een draadloze muis telt niet mee als accu van het apparaat
	mouse := filepath.Join(sup, "hid-mouse")
	write(t, mouse, "type", "Battery")
	write(t, mouse, "scope", "Device")
	write(t, mouse, "capacity", "12")
	light := t.TempDir()
	bl := filepath.Join(light, "intel_backlight")
	write(t, bl, "max_brightness", "1000")
	write(t, bl, "brightness", "250")
	b := readBattery(sup, light)
	if !b.Present || b.Percent != 50 || b.Status != "charging" || !b.AC || b.Minutes != 60 || !b.HasLight || b.Light != 25 {
		t.Fatalf("onverwacht: %+v", b)
	}
	if err := setBacklight(light, 0); err != nil { // wordt begrensd op 5%
		t.Fatal(err)
	}
	if v, _ := readInt(filepath.Join(bl, "brightness")); v != 50 {
		t.Fatalf("minimum helderheid: %d", v)
	}
	if err := setBacklight(light, 500); err != nil {
		t.Fatal(err)
	}
	if v, _ := readInt(filepath.Join(bl, "brightness")); v != 1000 {
		t.Fatalf("maximum helderheid: %d", v)
	}
}

func TestNoBattery(t *testing.T) {
	b := readBattery(t.TempDir(), t.TempDir())
	if b.Present || b.HasLight {
		t.Fatalf("een desktop heeft geen accu: %+v", b)
	}
}

func TestParseRouteGet(t *testing.T) {
	dev, ip := parseRouteGet("1.1.1.1 via 192.168.50.1 dev enx00e04c680286 src 192.168.50.87 uid 1000 \n    cache ")
	if dev != "enx00e04c680286" || ip != "192.168.50.87" {
		t.Fatalf("route: %q %q", dev, ip)
	}
	if d, i := parseRouteGet("RTNETLINK answers: Network is unreachable"); d != "" || i != "" {
		t.Fatal("zonder route horen apparaat en IP leeg te zijn")
	}
}
