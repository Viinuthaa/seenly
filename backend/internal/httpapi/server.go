package httpapi

import (
	"context"
	"net/http"
	"strings"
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
	Emails   Emails

	Pepper        string
	IPSalt        string
	PublicBaseURL string
}

type Server struct {
	pinger   Pinger
	recorder *tracking.Recorder
	sessions *auth.Sessions
	verifier IDVerifier
	users    Users
	emails   Emails

	pepper        string
	ipSalt        string
	publicBaseURL string
}

func New(d Deps) http.Handler {
	s := &Server{
		pinger:   d.Pinger,
		recorder: d.Recorder,
		sessions: d.Sessions,
		verifier: d.Verifier,
		users:    d.Users,
		emails:   d.Emails,

		pepper:        d.Pepper,
		ipSalt:        d.IPSalt,
		publicBaseURL: strings.TrimRight(d.PublicBaseURL, "/"),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /t/{file}", s.pixel)
	mux.HandleFunc("POST /v1/auth/google", s.login)
	mux.HandleFunc("POST /v1/emails", s.authed(s.createEmail))
	mux.HandleFunc("GET /v1/emails", s.authed(s.listEmails))
	mux.HandleFunc("GET /v1/emails/{id}/opens", s.authed(s.listOpens))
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
