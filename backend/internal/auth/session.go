package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

type Sessions struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewSessions(secret string, ttl time.Duration) *Sessions {
	return &Sessions{secret: []byte(secret), ttl: ttl, now: time.Now}
}

type sessionClaims struct {
	Subject string `json:"sub"`
	Issued  int64  `json:"iat"`
	Expires int64  `json:"exp"`
}

var sessionHeader = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

func (s *Sessions) Issue(userID string) (string, error) {
	now := s.now()
	payload, err := json.Marshal(sessionClaims{
		Subject: userID,
		Issued:  now.Unix(),
		Expires: now.Add(s.ttl).Unix(),
	})
	if err != nil {
		return "", err
	}
	signing := sessionHeader + "." + base64.RawURLEncoding.EncodeToString(payload)
	return signing + "." + s.sign(signing), nil
}

func (s *Sessions) Parse(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != sessionHeader {
		return "", ErrInvalidToken
	}
	signing := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(s.sign(signing))) {
		return "", ErrInvalidToken
	}
	var claims sessionClaims
	if err := decodeSegment(parts[1], &claims); err != nil {
		return "", ErrInvalidToken
	}
	if claims.Subject == "" || claims.Expires <= s.now().Unix() {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}

func (s *Sessions) sign(signing string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(signing))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
