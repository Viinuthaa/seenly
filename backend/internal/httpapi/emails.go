package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Viinuthaa/seenly/backend/internal/secure"
	"github.com/Viinuthaa/seenly/backend/internal/store"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const (
	maxRecipientChars = 1000
	maxSubjectChars   = 998
	defaultListLimit  = 50
	maxListLimit      = 200
)

type Emails interface {
	CreateEmail(ctx context.Context, userID, tokenHash, recipient, subject string) (string, error)
	ListEmails(ctx context.Context, userID string, limit int) ([]store.EmailSummary, error)
	ListOpens(ctx context.Context, userID, emailID string, limit int) ([]store.OpenRecord, error)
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

type emailView struct {
	ID              string     `json:"id"`
	Recipient       string     `json:"recipient"`
	Subject         string     `json:"subject"`
	TrackingEnabled bool       `json:"tracking_enabled"`
	SentAt          time.Time  `json:"sent_at"`
	OpenCount       int        `json:"open_count"`
	HumanOpens      int        `json:"human_open_count"`
	AutomaticOpens  int        `json:"automatic_open_count"`
	LastHumanOpenAt *time.Time `json:"last_human_opened_at"`
}

func (s *Server) listEmails(w http.ResponseWriter, r *http.Request, userID string) {
	limit := defaultListLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxListLimit {
			writeError(w, http.StatusBadRequest, "limit must be a number from 1 to 200.")
			return
		}
		limit = n
	}

	emails, err := s.emails.ListEmails(r.Context(), userID, limit)
	if err != nil {
		slog.Error("list emails", "err", err)
		writeError(w, http.StatusInternalServerError, "Could not load your emails. Try again.")
		return
	}

	views := make([]emailView, len(emails))
	for i, e := range emails {
		views[i] = emailView{
			ID:              e.ID,
			Recipient:       e.Recipient,
			Subject:         e.Subject,
			TrackingEnabled: e.TrackingEnabled,
			SentAt:          e.SentAt,
			OpenCount:       e.OpenCount,
			HumanOpens:      e.HumanOpens,
			AutomaticOpens:  e.AutomaticOpens,
			LastHumanOpenAt: e.LastHumanOpenAt,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"emails": views})
}

type openView struct {
	OpenedAt         time.Time `json:"opened_at"`
	Classification   string    `json:"classification"`
	Confidence       int       `json:"confidence"`
	SecondsSinceSend int       `json:"seconds_since_send"`
}

func (s *Server) listOpens(w http.ResponseWriter, r *http.Request, userID string) {
	emailID := r.PathValue("id")
	if !uuidPattern.MatchString(emailID) {
		writeError(w, http.StatusNotFound, "Email not found.")
		return
	}

	limit := defaultListLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxListLimit {
			writeError(w, http.StatusBadRequest, "limit must be a number from 1 to 200.")
			return
		}
		limit = n
	}

	opens, err := s.emails.ListOpens(r.Context(), userID, emailID, limit)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Email not found.")
		return
	}
	if err != nil {
		slog.Error("list opens", "err", err)
		writeError(w, http.StatusInternalServerError, "Could not load opens. Try again.")
		return
	}

	views := make([]openView, len(opens))
	for i, o := range opens {
		views[i] = openView{
			OpenedAt:         o.OpenedAt,
			Classification:   o.Classification,
			Confidence:       o.Confidence,
			SecondsSinceSend: o.SecondsSinceSend,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"opens": views})
}
