package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type Deps struct {
	Pinger   Pinger
	Recorder *tracking.Recorder
	Sessions *auth.Sessions
	Verifier IDVerifier
	Users    Users
	Pepper   string
	IPSalt   string
}

type Server struct {
	pinger   Pinger
	recorder *tracking.Recorder
	sessions *auth.Sessions
	verifier IDVerifier
	users    Users
	pepper   string
	ipSalt   string
}

func New(d Deps) http.Handler {
	s := &Server{
		pinger:   d.Pinger,
		recorder: d.Recorder,
		sessions: d.Sessions,
		verifier: d.Verifier,
		users:    d.Users,
		pepper:   d.Pepper,
		ipSalt:   d.IPSalt,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /t/{file}", s.pixel)
	mux.HandleFunc("POST /v1/auth/google", s.login)
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.pinger.PingContext(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
