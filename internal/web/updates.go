package web

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/koenbellens/vhnw/internal/updates"
)

// SetUpdates koppelt de updatebeheerder. Zonder koppeling (bijv. een Raspberry Pi of Windows) bestaat /api/updates niet.
func (s *Server) SetUpdates(u *updates.Manager) { s.upd = u }

// IsLiveSystem is waar als het systeem van een live-USB draait (updates zijn dan zinloos).
func IsLiveSystem() bool { return isLiveSystem() }

// handleUpdates: GET = status. POST {"action":"check"|"install"} start dat op de achtergrond; POST {"mode":"melden|auto|uit"} stelt de stand in.
// Alleen vanaf de machine zelf (localOnly, zie server.go). Updates komen uitsluitend van Debian en worden door apt gecontroleerd.
func (s *Server) handleUpdates(w http.ResponseWriter, r *http.Request) {
	if s.upd == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "updates zijn op dit apparaat niet beschikbaar"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.upd.Status())
	case http.MethodPost:
		var in struct {
			Action string       `json:"action"`
			Mode   updates.Mode `json:"mode"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ongeldige invoer"})
			return
		}
		if in.Mode != "" {
			if !updates.ValidMode(in.Mode) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende stand"})
				return
			}
			if err := s.upd.SetMode(in.Mode); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "de stand kon niet worden bewaard"})
				return
			}
			writeJSON(w, http.StatusOK, s.upd.Status())
			return
		}
		st := s.upd.Status()
		if in.Action != "check" && in.Action != "install" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "onbekende actie"})
			return
		}
		if st.Live {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "updates werken pas nadat het systeem op de schijf is geïnstalleerd"})
			return
		}
		if st.State != "rustig" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "er loopt al een actie"})
			return
		}
		go func(action string) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
			defer cancel()
			if action == "check" {
				_ = s.upd.Check(ctx)
			} else {
				_ = s.upd.Install(ctx)
			}
		}(in.Action)
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "gestart"})
	default:
		http.Error(w, "alleen GET of POST", http.StatusMethodNotAllowed)
	}
}
