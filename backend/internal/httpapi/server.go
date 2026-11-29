package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type Server struct {
	pinger   Pinger
	recorder *tracking.Recorder
	pepper   string
	ipSalt   string
}

func New(pinger Pinger, recorder *tracking.Recorder, pepper, ipSalt string) http.Handler {
	s := &Server{pinger: pinger, recorder: recorder, pepper: pepper, ipSalt: ipSalt}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /t/{file}", s.pixel)
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	w.Header().Set("Content-Type", "application/json")
	if err := s.pinger.PingContext(ctx); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"unavailable"}`))
		return
	}
	w.Write([]byte(`{"status":"ok"}`))
}
