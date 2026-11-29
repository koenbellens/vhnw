package web

import (
	"strings"
	"testing"
)

const xrandrSample = `Screen 0: minimum 320 x 200, current 2806 x 900, maximum 16384 x 16384
eDP-1 connected primary 1366x768+0+0 (normal left inverted right x axis y axis) 309mm x 174mm
   1366x768      60.00*+
   1280x720      60.00    59.99
DP-1 disconnected (normal left inverted right x axis y axis)
DP-1-1 connected 1440x900+1366+0 (normal left inverted right x axis y axis) 433mm x 271mm
   1680x1050     59.95 +
   1440x900      74.98    59.90*
   1024x768      60.00
DP-1-2 disconnected (normal left inverted right x axis y axis)
`

func TestParseXrandr(t *testing.T) {
	outs := parseXrandr(xrandrSample)
	if len(outs) != 4 {
		t.Fatalf("verwacht 4 uitvoeren, kreeg %d", len(outs))
	}
	e := outs[0]
	if e.Name != "eDP-1" || !e.Primary || !e.Internal || e.Current != "1366x768" || e.Preferred != "1366x768" {
		t.Fatalf("ingebouwd scherm verkeerd gelezen: %+v", e)
	}
	d := outs[2]
	if d.Name != "DP-1-1" || !d.Connected || d.Internal || d.Current != "1440x900" || d.Preferred != "1680x1050" || d.X != 1366 || len(d.Modes) != 3 {
		t.Fatalf("extern scherm verkeerd gelezen: %+v", d)
	}
	if outs[1].Connected || outs[3].Connected {
		t.Fatal("losse poorten horen niet verbonden te zijn")
	}
}

func TestLayoutArgs(t *testing.T) {
	outs := parseXrandr(xrandrSample)
	set := screenSettings{Position: "left", Modes: map[string]string{"DP-1-1": "1440x900"}}
	got := strings.Join(layoutArgs(outs, set), " ")
	// extern links op 0, het ingebouwde scherm (hoofdscherm) rechts daarvan op 1440
	want := "--output DP-1-1 --mode 1440x900 --pos 0x0 --output eDP-1 --mode 1366x768 --pos 1440x0 --primary"
	if got != want {
		t.Fatalf("links:\n got  %s\n want %s", got, want)
	}
	set.Position = "right"
	got = strings.Join(layoutArgs(outs, set), " ")
	want = "--output eDP-1 --mode 1366x768 --pos 0x0 --primary --output DP-1-1 --mode 1440x900 --pos 1366x0"
	if got != want {
		t.Fatalf("rechts:\n got  %s\n want %s", got, want)
	}
	set.Position = "mirror"
	got = strings.Join(layoutArgs(outs, set), " ")
	if !strings.Contains(got, "--output DP-1-1 --mode 1440x900 --same-as eDP-1") {
		t.Fatalf("spiegelen: %s", got)
	}
	set.Position = "off"
	got = strings.Join(layoutArgs(outs, set), " ")
	if !strings.Contains(got, "--output DP-1-1 --off") || !strings.Contains(got, "--primary") {
		t.Fatalf("uit: %s", got)
	}
}

func TestLayoutDefaultsToPreferredMode(t *testing.T) {
	outs := parseXrandr(xrandrSample)
	got := strings.Join(layoutArgs(outs, screenSettings{Position: "right", Modes: map[string]string{}}), " ")
	if !strings.Contains(got, "--output DP-1-1 --mode 1680x1050 --pos 1366x0") {
		t.Fatalf("zonder keuze hoort de voorkeursstand te gelden: %s", got)
	}
	// een bewaarde stand die het scherm niet (meer) kent wordt genegeerd
	got = strings.Join(layoutArgs(outs, screenSettings{Position: "right", Modes: map[string]string{"DP-1-1": "800x600"}}), " ")
	if !strings.Contains(got, "--mode 1680x1050") {
		t.Fatalf("onbekende bewaarde stand moet terugvallen: %s", got)
	}
}

func TestOnlyInternalScreen(t *testing.T) {
	outs := parseXrandr("eDP-1 connected primary 1366x768+0+0 (normal) 309mm x 174mm\n   1366x768      60.00*+\nDP-1 disconnected (normal)\n")
	got := strings.Join(layoutArgs(outs, screenSettings{Position: "right", Modes: map[string]string{}}), " ")
	if got != "--output eDP-1 --mode 1366x768 --pos 0x0 --primary" {
		t.Fatalf("een scherm: %s", got)
	}
}

const wpctlSample = `PipeWire 'pipewire-0' [0.3.65, vhnw@vhnw-desktop, cookie:2851285102]
 └─ Clients:
        31. pipewire                            [0.3.65, vhnw@vhnw-desktop, pid:1036]

Audio
 ├─ Devices:
 │      42. LQ-AUDIO                            [alsa]
 │      43. Jasper Lake HD Audio                [alsa]
 │
 ├─ Sinks:
 │      46. LQ-AUDIO Analog Stereo              [vol: 0.40]
 │  *   187. Ingebouwde speakers                [vol: 1.00]
 │      188. Koptelefoonaansluiting             [vol: 1.00]
 │
 ├─ Sink endpoints:
 │
 ├─ Sources:
 │  *   47. LQ-AUDIO Mono                       [vol: 1.00]
 │
 └─ Streams:
`

func TestParseSinks(t *testing.T) {
	s := parseSinks(wpctlSample)
	if len(s) != 3 {
		t.Fatalf("verwacht 3 uitvoerapparaten, kreeg %d: %+v", len(s), s)
	}
	if s[0].ID != 46 || s[0].Default || s[0].Name != "LQ-AUDIO Analog Stereo" {
		t.Fatalf("eerste apparaat: %+v", s[0])
	}
	if s[1].ID != 187 || !s[1].Default || s[1].Name != "Ingebouwde speakers" {
		t.Fatalf("standaardapparaat: %+v", s[1])
	}
}
