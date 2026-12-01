package auth

import (
	"strings"
	"testing"
	"time"
)

const testSecret = "session-secret-0123456789-abcdefghij"

func TestSessionRoundTrip(t *testing.T) {
	s := NewSessions(testSecret, time.Hour)
	token, err := s.Issue("user-42")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if got != "user-42" {
		t.Fatalf("subject %q, want user-42", got)
	}
}

func TestSessionRejectsExpiredToken(t *testing.T) {
	s := NewSessions(testSecret, time.Hour)
	token, _ := s.Issue("user-42")
	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := s.Parse(token); err == nil {
		t.Fatal("expired token was accepted")
	}
}

func TestSessionRejectsTamperingAndForeignSecrets(t *testing.T) {
	s := NewSessions(testSecret, time.Hour)
	token, _ := s.Issue("user-42")
	parts := strings.Split(token, ".")

	other, _ := NewSessions("another-secret-0123456789-abcdefgh", time.Hour).Issue("user-42")
	forged, _ := s.Issue("user-43")
	forgedParts := strings.Split(forged, ".")

	cases := map[string]string{
		"foreign secret":     other,
		"swapped payload":    parts[0] + "." + forgedParts[1] + "." + parts[2],
		"stripped signature": parts[0] + "." + parts[1] + ".",
		"alg none":           "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0." + parts[1] + ".",
		"garbage":            "not.a.token",
		"empty":              "",
	}
	for name, tok := range cases {
		if _, err := s.Parse(tok); err == nil {
			t.Errorf("%s: token was accepted", name)
		}
	}
}
