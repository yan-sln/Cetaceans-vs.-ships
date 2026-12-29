package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"server/internal/simulation"
)

type Server struct {
	runtime *simulation.Runtime
	hub     *Hub
	mux     *http.ServeMux
}

func NewServer(runtime *simulation.Runtime) *Server {
	s := &Server{
		runtime: runtime,
		hub:     NewHub(runtime),
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("POST /simulation/start", s.handleStart)
	s.mux.HandleFunc("POST /simulation/pause", s.handlePause)
	s.mux.HandleFunc("POST /simulation/resume", s.handleResume)
	s.mux.HandleFunc("POST /simulation/restart", s.handleRestart)
	s.mux.HandleFunc("PUT /simulation/parameters/", s.handleParameter)
	s.mux.HandleFunc("GET /ws", s.hub.handleWebSocket)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	state, simulationTime := s.runtime.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "ready",
		"simulation_state":    state,
		"simulation_time":     simulationTime,
		"steps_per_second":    s.runtime.StepsPerSecond(),
		"ship_speed_limit_kn": s.runtime.ShipSpeedLimit(),
	})
}

func (s *Server) handleStart(w http.ResponseWriter, _ *http.Request) {
	s.command(w, s.runtime.Start(), "Simulation démarrée")
}

func (s *Server) handlePause(w http.ResponseWriter, _ *http.Request) {
	s.command(w, s.runtime.Pause(), "Simulation mise en pause")
}

func (s *Server) handleResume(w http.ResponseWriter, _ *http.Request) {
	s.command(w, s.runtime.Resume(), "Simulation reprise")
}

func (s *Server) handleRestart(w http.ResponseWriter, _ *http.Request) {
	err := s.runtime.Restart()
	s.command(w, err, "Simulation réinitialisée")
}

func (s *Server) handleParameter(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/simulation/parameters/")
	if name == "" || strings.Contains(name, "/") {
		writeJSON(w, http.StatusBadRequest, CommandResponse{Success: false, Message: "Nom de paramètre invalide"})
		return
	}

	var request ParameterRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, CommandResponse{Success: false, Message: "Corps JSON invalide"})
		return
	}

	if err := s.runtime.SetParameter(name, request.Value); err != nil {
		writeJSON(w, http.StatusBadRequest, CommandResponse{Success: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, CommandResponse{Success: true, Message: "Paramètre modifié"})
}

func (s *Server) command(w http.ResponseWriter, err error, successMessage string) {
	if err != nil {
		writeJSON(w, http.StatusConflict, CommandResponse{Success: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, CommandResponse{Success: true, Message: successMessage})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
