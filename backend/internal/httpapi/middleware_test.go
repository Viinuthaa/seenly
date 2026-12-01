package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
)

func TestAuthedPassesUserIDToHandler(t *testing.T) {
	sessions := auth.NewSessions("session-secret-0123456789-abcdefghij", time.Hour)
	s := &Server{sessions: sessions}
	token, _ := sessions.Issue("user-7")

	var got string
	h := s.authed(func(w http.ResponseWriter, r *http.Request, userID string) {
		got = userID
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent || got != "user-7" {
		t.Fatalf("status %d, user %q", w.Code, got)
	}
}

func TestAuthedRejectsMissingOrInvalidCredentials(t *testing.T) {
	sessions := auth.NewSessions("session-secret-0123456789-abcdefghij", time.Hour)
	s := &Server{sessions: sessions}
	h := s.authed(func(w http.ResponseWriter, r *http.Request, userID string) {
		t.Fatal("handler ran without valid credentials")
	})

	for name, header := range map[string]string{
		"missing":      "",
		"wrong scheme": "Basic abc",
		"empty bearer": "Bearer ",
		"garbage":      "Bearer not.a.token",
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, w.Code)
		}
	}
}
