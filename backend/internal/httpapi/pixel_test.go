package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Viinuthaa/seenly/backend/internal/secure"
	"github.com/Viinuthaa/seenly/backend/internal/store"
	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

const (
	testPepper = "test-pepper-0123456789"
	testSalt   = "test-salt-0123456789"
)

type fakeStore struct {
	mu      sync.Mutex
	hash    string
	records []store.Open
}

func (f *fakeStore) EmailByTokenHash(_ context.Context, hash string) (store.Email, error) {
	if hash != f.hash {
		return store.Email{}, store.ErrNotFound
	}
	return store.Email{ID: "email-1", TrackingEnabled: true}, nil
}

func (f *fakeStore) RecordOpen(_ context.Context, o store.Open) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records = append(f.records, o)
	return nil
}

type okPinger struct{ err error }

func (p okPinger) PingContext(context.Context) error { return p.err }

func newTestServer(t *testing.T, token string) (http.Handler, *fakeStore, *tracking.Recorder) {
	t.Helper()
	fs := &fakeStore{hash: secure.HashToken(token, testPepper)}
	rec := tracking.NewRecorder(fs, 1, 8)
	return New(Deps{Pinger: okPinger{}, Recorder: rec, Pepper: testPepper, IPSalt: testSalt}), fs, rec
}

func TestPixelReturnsGIFAndRecordsOpen(t *testing.T) {
	token, err := secure.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	handler, fs, rec := newTestServer(t, token)

	req := httptest.NewRequest(http.MethodGet, "/t/"+token+".gif", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	req.Header.Set("User-Agent", "Mozilla/5.0 test")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	rec.Close()

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/gif" {
		t.Fatalf("content type %q", ct)
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("pixel response is cacheable")
	}
	if !bytes.Equal(w.Body.Bytes(), transparentGIF) {
		t.Fatal("body is not the transparent gif")
	}
	if len(fs.records) != 1 {
		t.Fatalf("recorded %d opens, want 1", len(fs.records))
	}
	got := fs.records[0]
	if got.EmailID != "email-1" || got.UserAgent != "Mozilla/5.0 test" {
		t.Fatalf("unexpected record %+v", got)
	}
	if got.IPHash != secure.HashIP("203.0.113.9", testSalt) {
		t.Fatal("ip was not hashed from the first forwarded address")
	}
}

func TestPixelRespondsIdenticallyForUnknownAndMalformedTokens(t *testing.T) {
	token, _ := secure.NewToken()
	handler, fs, rec := newTestServer(t, token)

	other, _ := secure.NewToken()
	paths := []string{"/t/" + other + ".gif", "/t/short.gif", "/t/" + token, "/t/" + token[:21] + "!.gif"}
	for _, p := range paths {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), transparentGIF) {
			t.Fatalf("path %q gave status %d", p, w.Code)
		}
	}
	rec.Close()
	if len(fs.records) != 0 {
		t.Fatalf("recorded %d opens for invalid tokens", len(fs.records))
	}
}

func TestPixelHeadRequestDoesNotRecord(t *testing.T) {
	token, _ := secure.NewToken()
	handler, fs, rec := newTestServer(t, token)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/t/"+token+".gif", nil))
	rec.Close()

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if len(fs.records) != 0 {
		t.Fatal("head request was recorded")
	}
}

func TestHealthReflectsDatabaseState(t *testing.T) {
	rec := tracking.NewRecorder(&fakeStore{}, 1, 1)
	defer rec.Close()

	healthy := New(Deps{Pinger: okPinger{}, Recorder: rec, Pepper: testPepper, IPSalt: testSalt})
	w := httptest.NewRecorder()
	healthy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("healthy status %d", w.Code)
	}

	broken := New(Deps{Pinger: okPinger{err: context.DeadlineExceeded}, Recorder: rec, Pepper: testPepper, IPSalt: testSalt})
	w = httptest.NewRecorder()
	broken.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unhealthy status %d", w.Code)
	}
}

func TestTruncateUserAgentKeepsValidUTF8(t *testing.T) {
	ua := strings.Repeat("é", 200)
	got := truncateUserAgent(ua)
	if len(got) > maxUserAgentBytes {
		t.Fatalf("length %d exceeds limit", len(got))
	}
	for _, r := range got {
		if r == 0xFFFD {
			t.Fatal("truncation produced invalid utf8")
		}
	}
}
