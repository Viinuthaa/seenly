package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/store"
)

type IDVerifier interface {
	Verify(ctx context.Context, idToken string) (auth.GoogleClaims, error)
}

type Users interface {
	UpsertUser(ctx context.Context, googleSub, email string) (store.User, error)
}

type loginRequest struct {
	IDToken string `json:"id_token"`
}

type loginResponse struct {
	SessionToken string `json:"session_token"`
	Email        string `json:"email"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.IDToken == "" {
		writeError(w, http.StatusBadRequest, "id_token is required.")
		return
	}

	claims, err := s.verifier.Verify(r.Context(), req.IDToken)
	if errors.Is(err, auth.ErrInvalidToken) {
		writeError(w, http.StatusUnauthorized, "Google sign in could not be verified. Try signing in again.")
		return
	}
	if err != nil {
		slog.Error("verify id token", "err", err)
		writeError(w, http.StatusBadGateway, "Google sign in is unavailable right now. Try again shortly.")
		return
	}

	user, err := s.users.UpsertUser(r.Context(), claims.Subject, claims.Email)
	if err != nil {
		slog.Error("upsert user", "err", err)
		writeError(w, http.StatusInternalServerError, "Sign in failed. Try again.")
		return
	}

	session, err := s.sessions.Issue(user.ID)
	if err != nil {
		slog.Error("issue session", "err", err)
		writeError(w, http.StatusInternalServerError, "Sign in failed. Try again.")
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{SessionToken: session, Email: user.Email})
}
