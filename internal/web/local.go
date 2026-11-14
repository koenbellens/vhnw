package web

import (
	"net"
	"net/http"
	"strings"
)

// hostZonderPoort haalt de hostnaam uit "host:poort" (of geeft de invoer terug als er geen poort in zit).
func hostZonderPoort(h string) string {
	if hh, _, err := net.SplitHostPort(h); err == nil {
		return strings.Trim(hh, "[]")
	}
	return strings.Trim(h, "[]")
}

func isLocalHostName(h string) bool {
	switch hostZonderPoort(h) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// localOnly laat alleen verzoeken door die van de machine zelf komen (het scherm van dit apparaat).
//
// De agent luistert op het hele netwerk zodat het dashboard (alleen lezen) vanaf een andere computer
// bekeken kan worden. Alles wat iets wijzigt (wallet, pool, WiFi, uitzetten, installeren) of
// gevoelige gegevens teruggeeft hoort NIET voor iedereen op het netwerk open te staan.
//
// Drie controles:
//  1. het verzoek komt van een loopback-adres (127.0.0.1 / ::1);
//  2. de Host-header is localhost (tegen "DNS rebinding");
//  3. bij schrijvende verzoeken is een eventuele Origin ook localhost (tegen cross-site verzoeken).
func localOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() || !isLocalHostName(r.Host) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "alleen via het scherm van dit apparaat"})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" {
				o = strings.TrimPrefix(strings.TrimPrefix(o, "http://"), "https://")
				if !isLocalHostName(o) {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "verzoek van een andere site geweigerd"})
					return
				}
			}
		}
		next(w, r)
	}
}
