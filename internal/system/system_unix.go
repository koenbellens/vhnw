//go:build !windows

package system

import (
	"os"
	"strconv"
	"strings"
)

// parseMemTotalMB leest "MemTotal: 3682864 kB" uit de inhoud van /proc/meminfo en geeft megabytes terug (0 = onbekend).
func parseMemTotalMB(meminfo string) int { return parseMeminfoMB(meminfo, "MemTotal:") }

// parseMeminfoMB geeft de waarde van een regel uit /proc/meminfo (bijv. "MemAvailable:") in megabytes terug (0 = onbekend).
func parseMeminfoMB(meminfo, key string) int {
	for _, l := range strings.Split(meminfo, "\n") {
		if v, ok := strings.CutPrefix(l, key); ok {
			f := strings.Fields(v)
			if len(f) >= 1 {
				if kb, err := strconv.Atoi(f[0]); err == nil && kb > 0 {
					return kb / 1024
				}
			}
		}
	}
	return 0
}

// AvailableMemoryMB geeft het werkgeheugen dat nog beschikbaar is zonder te swappen, in megabytes (0 = onbekend).
func AvailableMemoryMB() int {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMeminfoMB(string(b), "MemAvailable:")
}

// TotalMemoryMB geeft het totale werkgeheugen in megabytes (0 als dat niet te bepalen is).
func TotalMemoryMB() int {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMemTotalMB(string(b))
}

// cpuTemperature leest de CPU-temperatuur uit /sys/class/thermal. Dit werkt op
// de meeste Linux-laptops en op de Raspberry Pi. Geeft 0 terug als er geen
// sensor wordt gevonden.
func cpuTemperature() float64 {
	for i := 0; i < 16; i++ {
		base := "/sys/class/thermal/thermal_zone" + strconv.Itoa(i)
		raw, err := os.ReadFile(base + "/temp")
		if err != nil {
			continue
		}
		milli, err := strconv.Atoi(strings.TrimSpace(string(raw)))
		if err != nil {
			continue
		}
		// Waarden staan doorgaans in milli-graden Celsius.
		return float64(milli) / 1000.0
	}
	return 0
}

func systemUptime() int64 {
	raw, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return int64(secs)
}

func loadAverage() float64 {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return load
}
