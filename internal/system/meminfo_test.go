//go:build !windows

package system

import "testing"

func TestParseMemAvailableMB(t *testing.T) {
	sample := "MemTotal:        3682864 kB\nMemFree:          109252 kB\nMemAvailable:       3072 kB\n"
	if got := parseMeminfoMB(sample, "MemAvailable:"); got != 3 {
		t.Errorf("verwachtte 3 MB, kreeg %d", got)
	}
	if got := parseMeminfoMB(sample, "Cached:"); got != 0 {
		t.Errorf("ontbrekende sleutel: verwachtte 0, kreeg %d", got)
	}
}

func TestParseMemTotalMB(t *testing.T) {
	sample := "MemTotal:        3682864 kB\nMemFree:          109252 kB\n"
	if got := parseMemTotalMB(sample); got != 3596 {
		t.Errorf("verwachtte 3596 MB, kreeg %d", got)
	}
	for _, bad := range []string{"", "MemFree: 1 kB\n", "MemTotal: abc kB\n", "MemTotal:\n"} {
		if got := parseMemTotalMB(bad); got != 0 {
			t.Errorf("%q: verwachtte 0, kreeg %d", bad, got)
		}
	}
}
