package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Viinuthaa/seenly/backend/internal/secure"
)

const (
	maxRecipientChars = 1000
	maxSubjectChars   = 998
)

type Emails interface {
	CreateEmail(ctx context.Context, userID, tokenHash, recipient, subject string) (string, error)
}

type createEmailRequest struct {
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
}

type createEmailResponse struct {
	ID       string `json:"id"`
	PixelURL string `json:"pixel_url"`
}

func (s *Server) createEmail(w http.ResponseWriter, r *http.Request, userID string) {
	var req createEmailRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	recipient := strings.TrimSpace(req.Recipient)
	subject := strings.TrimSpace(req.Subject)
	if recipient == "" {
		writeError(w, http.StatusBadRequest, "recipient is required.")
		return
	}
	if utf8.RuneCountInString(recipient) > maxRecipientChars {
		writeError(w, http.StatusBadRequest, "recipient is longer than 1000 characters.")
		return
	}
	if utf8.RuneCountInString(subject) > maxSubjectChars {
		writeError(w, http.StatusBadRequest, "subject is longer than 998 characters.")
		return
	}

	token, err := secure.NewToken()
	if err != nil {
		slog.Error("generate token", "err", err)
		writeError(w, http.StatusInternalServerError, "Could not create the tracked email. Try again.")
		return
	}
	id, err := s.emails.CreateEmail(r.Context(), userID, secure.HashToken(token, s.pepper), recipient, subject)
	if err != nil {
		slog.Error("create email", "err", err)
		writeError(w, http.StatusInternalServerError, "Could not create the tracked email. Try again.")
		return
	}
	writeJSON(w, http.StatusCreated, createEmailResponse{
		ID:       id,
		PixelURL: s.publicBaseURL + "/t/" + token + ".gif",
	})
}
