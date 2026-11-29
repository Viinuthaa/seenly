package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/Viinuthaa/seenly/backend/internal/secure"
	"github.com/Viinuthaa/seenly/backend/internal/tracking"
)

var transparentGIF = []byte{
	0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00, 0x80, 0x00, 0x00,
	0x00, 0x00, 0x00, 0xff, 0xff, 0xff, 0x21, 0xf9, 0x04, 0x01, 0x00, 0x00, 0x00,
	0x00, 0x2c, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02,
	0x44, 0x01, 0x00, 0x3b,
}

const maxUserAgentBytes = 255

func (s *Server) pixel(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "image/gif")
	h.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	h.Set("Pragma", "no-cache")
	h.Set("Content-Length", strconv.Itoa(len(transparentGIF)))
	w.Write(transparentGIF)

	if r.Method != http.MethodGet {
		return
	}
	token, ok := tokenFromFile(r.PathValue("file"))
	if !ok {
		return
	}
	s.recorder.Submit(tracking.Job{
		TokenHash: secure.HashToken(token, s.pepper),
		IPHash:    secure.HashIP(clientIP(r), s.ipSalt),
		UserAgent: truncateUserAgent(r.UserAgent()),
	})
}

func tokenFromFile(file string) (string, bool) {
	token, ok := strings.CutSuffix(file, ".gif")
	if !ok || len(token) != secure.TokenLength {
		return "", false
	}
	for i := 0; i < len(token); i++ {
		c := token[i]
		valid := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_'
		if !valid {
			return "", false
		}
	}
	return token, true
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		first, _, _ := strings.Cut(fwd, ",")
		return strings.TrimSpace(first)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func truncateUserAgent(ua string) string {
	if len(ua) > maxUserAgentBytes {
		ua = ua[:maxUserAgentBytes]
	}
	return strings.ToValidUTF8(ua, "")
}
