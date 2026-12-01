package httpapi

import (
	"net/http"
	"strings"
)

type authedHandler func(w http.ResponseWriter, r *http.Request, userID string)

func (s *Server) authed(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Sign in to continue.")
			return
		}
		userID, err := s.sessions.Parse(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Your session has expired. Sign in again.")
			return
		}
		next(w, r, userID)
	}
}

func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return strings.TrimSpace(token), true
}
