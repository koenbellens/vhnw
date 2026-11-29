//go:build !windows

package miner

import (
	"os"
	"strconv"
	"strings"
)

const hugePagesFile = "/proc/sys/vm/nr_hugepages"

// releaseHugePages geeft het geheugen terug dat XMRig voor RandomX heeft gereserveerd ("huge pages").
// XMRig zet bij het starten vm.nr_hugepages omhoog (op een N100 met 4 GB: 2,3 GB) maar zet het na het stoppen niet terug.
// Dat geheugen blijft dan vastliggen, ook als er niet meer gemijnd wordt, en het systeem komt in geheugennood (traag, alles hapert).
// De agent draait als root en mag dit terugzetten. Gebruikte pages kunnen niet vrijkomen; dat is geen probleem.
// Geeft het aantal vrijgegeven pages terug (0 als er niets te doen was of het niet mag).
func releaseHugePages() int {
	b, err := os.ReadFile(hugePagesFile)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || n <= 0 {
		return 0
	}
	if err := os.WriteFile(hugePagesFile, []byte("0"), 0o644); err != nil {
		return 0
	}
	return n
}
