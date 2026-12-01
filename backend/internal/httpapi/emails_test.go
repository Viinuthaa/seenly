package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/secure"
)

type createCall struct {
	userID, tokenHash, recipient, subject string
}

type fakeEmails struct {
	calls []createCall
	err   error
}

func (f *fakeEmails) CreateEmail(_ context.Context, userID, tokenHash, recipient, subject string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.calls = append(f.calls, createCall{userID, tokenHash, recipient, subject})
	return "email-1", nil
}

func emailsServer(fe *fakeEmails) (http.Handler, string) {
	sessions := auth.NewSessions("session-secret-0123456789-abcdefghij", time.Hour)
	token, _ := sessions.Issue("user-7")
	h := New(Deps{
		Pinger:        okPinger{},
		Sessions:      sessions,
		Emails:        fe,
		Pepper:        testPepper,
		IPSalt:        testSalt,
		PublicBaseURL: "https://api.seenly.example/",
	})
	return h, token
}

func postEmail(h http.Handler, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/emails", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestCreateEmailReturnsPixelURLAndStoresOnlyTheHash(t *testing.T) {
	fe := &fakeEmails{}
	h, token := emailsServer(fe)

	w := postEmail(h, token, `{"recipient":"  dana@example.com ","subject":"Quick question"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp createEmailResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`^https://api\.seenly\.example/t/([A-Za-z0-9_-]{22})\.gif$`).FindStringSubmatch(resp.PixelURL)
	if match == nil {
		t.Fatalf("unexpected pixel url %q", resp.PixelURL)
	}
	if len(fe.calls) != 1 {
		t.Fatalf("stored %d emails, want 1", len(fe.calls))
	}
	call := fe.calls[0]
	if call.userID != "user-7" || call.recipient != "dana@example.com" || call.subject != "Quick question" {
		t.Fatalf("unexpected call %+v", call)
	}
	if call.tokenHash != secure.HashToken(match[1], testPepper) || strings.Contains(call.tokenHash, match[1]) {
		t.Fatal("stored value is not the keyed hash of the token")
	}
}

func TestCreateEmailGeneratesUniqueTokens(t *testing.T) {
	fe := &fakeEmails{}
	h, token := emailsServer(fe)
	for i := 0; i < 50; i++ {
		postEmail(h, token, `{"recipient":"a@b.com"}`)
	}
	seen := map[string]bool{}
	for _, c := range fe.calls {
		if seen[c.tokenHash] {
			t.Fatal("two emails received the same token")
		}
		seen[c.tokenHash] = true
	}
}

func TestCreateEmailRequiresAuthentication(t *testing.T) {
	fe := &fakeEmails{}
	h, _ := emailsServer(fe)
	if w := postEmail(h, "", `{"recipient":"a@b.com"}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", w.Code)
	}
	if len(fe.calls) != 0 {
		t.Fatal("email was created without authentication")
	}
}

func TestCreateEmailValidatesInput(t *testing.T) {
	h, token := emailsServer(&fakeEmails{})
	cases := map[string]string{
		"missing recipient": `{"subject":"hi"}`,
		"blank recipient":   `{"recipient":"   "}`,
		"long recipient":    `{"recipient":"` + strings.Repeat("a", 1001) + `"}`,
		"long subject":      `{"recipient":"a@b.com","subject":"` + strings.Repeat("s", 999) + `"}`,
		"unknown field":     `{"recipient":"a@b.com","user_id":"x"}`,
		"wrong type":        `{"recipient":42}`,
	}
	for name, body := range cases {
		if w := postEmail(h, token, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, w.Code)
		}
	}
}
