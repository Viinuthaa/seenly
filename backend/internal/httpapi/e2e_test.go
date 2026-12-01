package httpapi

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/auth"
	"github.com/Viinuthaa/seenly/backend/internal/db"
	"github.com/Viinuthaa/seenly/backend/internal/store"
	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

const e2eClientID = "e2e-client.apps.googleusercontent.com"

type fakeGoogle struct {
	key    *rsa.PrivateKey
	server *httptest.Server
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &fakeGoogle{key: key}
	g.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "k1",
			"kty": "RSA",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(g.server.Close)
	return g
}

func (g *fakeGoogle) idToken(t *testing.T, sub, email string) string {
	t.Helper()
	h, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "k1"})
	p, _ := json.Marshal(map[string]any{
		"iss": "https://accounts.google.com", "aud": e2eClientID, "sub": sub,
		"email": email, "email_verified": true, "exp": time.Now().Add(time.Hour).Unix(),
	})
	signing := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(p)
	digest := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, g.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func doJSON(t *testing.T, client *http.Client, method, url, token, body string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestEndToEndSignInCreateOpenAndList(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	conn, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := db.Migrate(ctx, conn, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `truncate users cascade`); err != nil {
		t.Fatal(err)
	}

	google := newFakeGoogle(t)
	appStore := store.New(conn)
	recorder := tracking.NewRecorder(appStore, 2, 64)
	defer recorder.Close()

	api := httptest.NewServer(New(Deps{
		Pinger:        conn,
		Recorder:      recorder,
		Sessions:      auth.NewSessions("session-secret-0123456789-abcdefghij", time.Hour),
		Verifier:      auth.NewGoogleVerifier(e2eClientID, google.server.URL),
		Users:         appStore,
		Emails:        appStore,
		Pepper:        testPepper,
		IPSalt:        testSalt,
		PublicBaseURL: "PLACEHOLDER",
	}))
	defer api.Close()
	client := api.Client()

	login := func(sub, email string) string {
		body, _ := json.Marshal(map[string]string{"id_token": google.idToken(t, sub, email)})
		status, raw := doJSON(t, client, http.MethodPost, api.URL+"/v1/auth/google", "", string(body))
		if status != http.StatusOK {
			t.Fatalf("login status %d: %s", status, raw)
		}
		var resp loginResponse
		json.Unmarshal(raw, &resp)
		return resp.SessionToken
	}
	alice := login("g-alice", "alice@example.com")
	bob := login("g-bob", "bob@example.com")

	status, raw := doJSON(t, client, http.MethodPost, api.URL+"/v1/emails", alice, `{"recipient":"dana@example.com","subject":"Proposal"}`)
	if status != http.StatusCreated {
		t.Fatalf("create status %d: %s", status, raw)
	}
	var created createEmailResponse
	json.Unmarshal(raw, &created)
	pixelPath := created.PixelURL[strings.Index(created.PixelURL, "/t/"):]

	loadPixel := func(userAgent string) {
		req, _ := http.NewRequest(http.MethodGet, api.URL+pixelPath, nil)
		req.Header.Set("X-Forwarded-For", "198.51.100.7")
		req.Header.Set("User-Agent", userAgent)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		pixel, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !bytes.Equal(pixel, transparentGIF) {
			t.Fatalf("pixel status %d", resp.StatusCode)
		}
	}

	loadPixel("Mozilla/5.0 (X11; Linux x86_64) Chrome/119.0")
	if _, err := conn.ExecContext(ctx, `update emails set sent_at = now() - interval '10 minutes'`); err != nil {
		t.Fatal(err)
	}
	loadPixel("Mozilla/5.0 (Windows NT 5.1; rv:11.0) Gecko Firefox/11.0 (via ggpht.com GoogleImageProxy)")

	var listed struct {
		Emails []emailView `json:"emails"`
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		_, raw = doJSON(t, client, http.MethodGet, api.URL+"/v1/emails", alice, "")
		listed.Emails = nil
		json.Unmarshal(raw, &listed)
		if len(listed.Emails) == 1 && listed.Emails[0].OpenCount == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("open was not recorded: %s", raw)
		}
		time.Sleep(50 * time.Millisecond)
	}
	got := listed.Emails[0]
	if got.Recipient != "dana@example.com" || got.Subject != "Proposal" || got.HumanOpens != 1 || got.AutomaticOpens != 1 || got.LastHumanOpenAt == nil {
		t.Fatalf("unexpected email %+v", got)
	}

	_, raw = doJSON(t, client, http.MethodGet, api.URL+"/v1/emails", bob, "")
	if !strings.Contains(string(raw), `"emails":[]`) {
		t.Fatalf("another user can see emails: %s", raw)
	}
	if status, _ := doJSON(t, client, http.MethodGet, api.URL+"/v1/emails", "", ""); status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list status %d", status)
	}
}
