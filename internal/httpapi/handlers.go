package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"analyticsapp/internal/clickhouse"
	"analyticsapp/internal/events"
	"analyticsapp/internal/postgres"
)

type Server struct {
	db     *postgres.DB
	writer *clickhouse.Writer
}

func NewServer(db *postgres.DB, writer *clickhouse.Writer) *Server {
	return &Server{db: db, writer: writer}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /collect", s.handleCollect)
	mux.HandleFunc("OPTIONS /collect", s.handleCollect)
	return withCORS(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleCollect(w http.ResponseWriter, r *http.Request) {
	// The tracking snippet sends this via navigator.sendBeacon, which cannot
	// set custom headers, so preflight is handled generically and the
	// request itself carries no auth header — the API key travels in the body.
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var e events.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	if err := e.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	projectID, err := s.db.ProjectIDByAPIKey(r.Context(), e.APIKey)
	if err != nil {
		http.Error(w, "invalid api key", http.StatusUnauthorized)
		return
	}

	e.ProjectID = projectID
	e.UserAgent = r.UserAgent()
	e.Timestamp = time.Now().UTC()

	s.writer.Enqueue(e)

	w.WriteHeader(http.StatusAccepted)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		next.ServeHTTP(w, r)
	})
}
