package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/lacsar712/cryovac/internal/app"
	"github.com/lacsar712/cryovac/internal/model"
)

type Server struct{ app *app.Application }

func NewServer(application *app.Application) *Server { return &Server{app: application} }

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Snapshot())
}

func (s *Server) handleRegen(w http.ResponseWriter, r *http.Request) {
	var body struct{ Pump, Operator, Reason string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	req := model.RegenRequest{
		Chamber: model.ChamberID(s.app.Config().ChamberID), Pump: model.PumpID(body.Pump),
		Operator: body.Operator, Reason: body.Reason, At: time.Now(),
	}
	if err := s.app.RequestRegen(r.Context(), req); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "regen_started"})
}

func (s *Server) handleJournal(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Journal().Recent(50))
}

func (s *Server) handleAlarms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Alarms().Active())
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
