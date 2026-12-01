package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/store"
)

type fakeVerifier struct {
	claims auth.GoogleClaims
	err    error
}

func (f fakeVerifier) Verify(context.Context, string) (auth.GoogleClaims, error) {
	return f.claims, f.err
}

type fakeUsers struct {
	err error
}

func (f fakeUsers) UpsertUser(_ context.Context, sub, email string) (store.User, error) {
	if f.err != nil {
		return store.User{}, f.err
	}
	return store.User{ID: "user-for-" + sub, Email: email}, nil
}

func loginServer(v fakeVerifier, u fakeUsers) (http.Handler, *auth.Sessions) {
	sessions := auth.NewSessions("session-secret-0123456789-abcdefghij", time.Hour)
	return New(Deps{Pinger: okPinger{}, Sessions: sessions, Verifier: v, Users: u}), sessions
}

func postLogin(h http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/google", strings.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestLoginIssuesSessionForVerifiedGoogleAccount(t *testing.T) {
	h, sessions := loginServer(fakeVerifier{claims: auth.GoogleClaims{Subject: "g-1", Email: "dana@example.com"}}, fakeUsers{})

	w := postLogin(h, `{"id_token":"abc"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"email":"dana@example.com"`) {
		t.Fatalf("unexpected body %s", body)
	}
	start := strings.Index(body, `"session_token":"`) + len(`"session_token":"`)
	token := body[start : start+strings.Index(body[start:], `"`)]
	userID, err := sessions.Parse(token)
	if err != nil || userID != "user-for-g-1" {
		t.Fatalf("session parse: %q, %v", userID, err)
	}
}

func TestLoginRejectsBadRequests(t *testing.T) {
	h, _ := loginServer(fakeVerifier{}, fakeUsers{})
	for name, body := range map[string]string{
		"empty body":    ``,
		"missing token": `{}`,
		"unknown field": `{"id_token":"abc","admin":true}`,
		"not json":      `id_token=abc`,
	} {
		if w := postLogin(h, body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, w.Code)
		}
	}
}

func TestLoginMapsFailures(t *testing.T) {
	cases := map[string]struct {
		verifier fakeVerifier
		users    fakeUsers
		want     int
	}{
		"invalid google token": {fakeVerifier{err: auth.ErrInvalidToken}, fakeUsers{}, http.StatusUnauthorized},
		"google unreachable":   {fakeVerifier{err: errors.New("dial tcp: timeout")}, fakeUsers{}, http.StatusBadGateway},
		"database failure":     {fakeVerifier{claims: auth.GoogleClaims{Subject: "g", Email: "a@b.com"}}, fakeUsers{err: errors.New("down")}, http.StatusInternalServerError},
	}
	for name, c := range cases {
		h, _ := loginServer(c.verifier, c.users)
		if w := postLogin(h, `{"id_token":"abc"}`); w.Code != c.want {
			t.Errorf("%s: status %d, want %d", name, w.Code, c.want)
		}
	}
}
