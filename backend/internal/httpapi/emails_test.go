package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/secure"
	"github.com/Viinuthaa/seenly/backend/internal/store"
)

type createCall struct {
	userID, tokenHash, recipient, subject string
}

type fakeEmails struct {
	calls     []createCall
	err       error
	list      []store.EmailSummary
	limit     int
	opens     []store.OpenRecord
	opensErr  error
	opensArgs [2]string
}

func (f *fakeEmails) ListOpens(_ context.Context, userID, emailID string, limit int) ([]store.OpenRecord, error) {
	f.opensArgs = [2]string{userID, emailID}
	f.limit = limit
	if f.opensErr != nil {
		return nil, f.opensErr
	}
	return f.opens, nil
}

func (f *fakeEmails) ListEmails(_ context.Context, _ string, limit int) ([]store.EmailSummary, error) {
	f.limit = limit
	if f.err != nil {
		return nil, f.err
	}
	return f.list, nil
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

func getEmails(h http.Handler, token, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/v1/emails"+query, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestListEmailsReturnsViewsAndDefaultLimit(t *testing.T) {
	opened := time.Date(2026, 11, 30, 9, 15, 0, 0, time.UTC)
	fe := &fakeEmails{list: []store.EmailSummary{
		{ID: "e1", Recipient: "a@example.com", Subject: "One", TrackingEnabled: true, SentAt: opened.Add(-time.Hour), OpenCount: 3, HumanOpens: 2, AutomaticOpens: 1, LastHumanOpenAt: &opened},
		{ID: "e2", Recipient: "b@example.com", Subject: "Two", TrackingEnabled: true, SentAt: opened.Add(-2 * time.Hour)},
	}}
	h, token := emailsServer(fe)

	w := getEmails(h, token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if fe.limit != 50 {
		t.Fatalf("default limit %d, want 50", fe.limit)
	}
	var body struct {
		Emails []emailView `json:"emails"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Emails) != 2 || body.Emails[0].OpenCount != 3 || body.Emails[0].HumanOpens != 2 || body.Emails[0].AutomaticOpens != 1 || body.Emails[0].LastHumanOpenAt == nil || body.Emails[1].LastHumanOpenAt != nil {
		t.Fatalf("unexpected emails %+v", body.Emails)
	}
	if !strings.Contains(w.Body.String(), `"last_human_opened_at":null`) {
		t.Fatal("unopened email does not serialise last_human_opened_at as null")
	}
}

func TestListEmailsReturnsEmptyArrayAndValidatesLimit(t *testing.T) {
	fe := &fakeEmails{}
	h, token := emailsServer(fe)

	w := getEmails(h, token, "?limit=10")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"emails":[]`) || fe.limit != 10 {
		t.Fatalf("status %d body %s limit %d", w.Code, w.Body, fe.limit)
	}
	for _, q := range []string{"?limit=0", "?limit=201", "?limit=abc", "?limit=-5"} {
		if w := getEmails(h, token, q); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", q, w.Code)
		}
	}
	if w := getEmails(h, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status %d, want 401", w.Code)
	}
}

const sampleEmailID = "0b9c7d1e-5a2f-4c3b-9d8e-1f2a3b4c5d6e"

func TestListOpensReturnsOnlySafeFields(t *testing.T) {
	at := time.Date(2026, 11, 30, 9, 15, 0, 0, time.UTC)
	fe := &fakeEmails{opens: []store.OpenRecord{
		{OpenedAt: at, Classification: "human", Confidence: 85, SecondsSinceSend: 600},
		{OpenedAt: at.Add(-time.Minute), Classification: "automatic", Confidence: 95, SecondsSinceSend: 1},
	}}
	h, token := emailsServer(fe)

	req := httptest.NewRequest(http.MethodGet, "/v1/emails/"+sampleEmailID+"/opens", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if fe.opensArgs != [2]string{"user-7", sampleEmailID} || fe.limit != 50 {
		t.Fatalf("store called with %v limit %d", fe.opensArgs, fe.limit)
	}
	var body struct {
		Opens []openView `json:"opens"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Opens) != 2 || body.Opens[0].Classification != "human" || body.Opens[1].Confidence != 95 {
		t.Fatalf("unexpected opens %+v", body.Opens)
	}
	for _, leaked := range []string{"ip", "user_agent", "hash"} {
		if strings.Contains(w.Body.String(), leaked) {
			t.Fatalf("response exposes %q: %s", leaked, w.Body)
		}
	}
}

func TestListOpensHandlesMissingInvalidAndUnauthorized(t *testing.T) {
	fe := &fakeEmails{opensErr: store.ErrNotFound}
	h, token := emailsServer(fe)

	get := func(path, auth string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}

	if code := get("/v1/emails/"+sampleEmailID+"/opens", token); code != http.StatusNotFound {
		t.Errorf("not owned email: status %d, want 404", code)
	}
	if code := get("/v1/emails/not-a-uuid/opens", token); code != http.StatusNotFound {
		t.Errorf("invalid id: status %d, want 404", code)
	}
	if code := get("/v1/emails/"+sampleEmailID+"/opens?limit=0", token); code != http.StatusBadRequest {
		t.Errorf("bad limit: status %d, want 400", code)
	}
	if code := get("/v1/emails/"+sampleEmailID+"/opens", ""); code != http.StatusUnauthorized {
		t.Errorf("unauthenticated: status %d, want 401", code)
	}

	fe.opensErr = errors.New("database down")
	if code := get("/v1/emails/"+sampleEmailID+"/opens", token); code != http.StatusInternalServerError {
		t.Errorf("database failure: status %d, want 500", code)
	}
}
