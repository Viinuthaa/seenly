package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const testClientID = "client-123.apps.googleusercontent.com"

type googleFixture struct {
	key    *rsa.PrivateKey
	server *httptest.Server
	hits   int
}

func newGoogleFixture(t *testing.T) *googleFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &googleFixture{key: key}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits++
		doc := map[string]any{"keys": []map[string]string{{
			"kid": "key-1",
			"kty": "RSA",
			"alg": "RS256",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}}
		json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *googleFixture) sign(t *testing.T, header, payload map[string]any) string {
	t.Helper()
	h, _ := json.Marshal(header)
	p, _ := json.Marshal(payload)
	signing := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(p)
	digest := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signing + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func validPayload() map[string]any {
	return map[string]any{
		"iss":            "https://accounts.google.com",
		"aud":            testClientID,
		"sub":            "1100223344",
		"email":          "dana@example.com",
		"email_verified": true,
		"exp":            time.Now().Add(time.Hour).Unix(),
	}
}

func validHeader() map[string]any {
	return map[string]any{"alg": "RS256", "kid": "key-1"}
}

func TestVerifyAcceptsValidToken(t *testing.T) {
	f := newGoogleFixture(t)
	v := NewGoogleVerifier(testClientID, f.server.URL)

	claims, err := v.Verify(context.Background(), f.sign(t, validHeader(), validPayload()))
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "1100223344" || claims.Email != "dana@example.com" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	f := newGoogleFixture(t)
	v := NewGoogleVerifier(testClientID, f.server.URL)

	mutate := func(key string, value any) map[string]any {
		p := validPayload()
		p[key] = value
		return p
	}

	cases := map[string]string{
		"wrong audience":   f.sign(t, validHeader(), mutate("aud", "someone-else")),
		"wrong issuer":     f.sign(t, validHeader(), mutate("iss", "https://evil.example")),
		"expired":          f.sign(t, validHeader(), mutate("exp", time.Now().Add(-time.Minute).Unix())),
		"unverified email": f.sign(t, validHeader(), mutate("email_verified", false)),
		"missing subject":  f.sign(t, validHeader(), mutate("sub", "")),
		"alg none":         f.sign(t, map[string]any{"alg": "none", "kid": "key-1"}, validPayload()),
		"hs256 header":     f.sign(t, map[string]any{"alg": "HS256", "kid": "key-1"}, validPayload()),
		"unknown kid":      f.sign(t, map[string]any{"alg": "RS256", "kid": "key-9"}, validPayload()),
		"not a jwt":        "abc",
		"empty":            "",
	}

	tampered := f.sign(t, validHeader(), validPayload())
	cases["tampered signature"] = tampered[:len(tampered)-6] + "AAAAAA"

	for name, token := range cases {
		if _, err := v.Verify(context.Background(), token); err == nil {
			t.Errorf("%s: token was accepted", name)
		}
	}
}

func TestVerifyRejectsTokenSignedByAnotherKey(t *testing.T) {
	f := newGoogleFixture(t)
	other := newGoogleFixture(t)
	v := NewGoogleVerifier(testClientID, f.server.URL)

	if _, err := v.Verify(context.Background(), other.sign(t, validHeader(), validPayload())); err == nil {
		t.Fatal("token signed with a foreign key was accepted")
	}
}

func TestVerifyCachesSigningKeys(t *testing.T) {
	f := newGoogleFixture(t)
	v := NewGoogleVerifier(testClientID, f.server.URL)
	token := f.sign(t, validHeader(), validPayload())

	for i := 0; i < 5; i++ {
		if _, err := v.Verify(context.Background(), token); err != nil {
			t.Fatal(err)
		}
	}
	if f.hits != 1 {
		t.Fatalf("fetched signing keys %d times, want 1", f.hits)
	}
}
