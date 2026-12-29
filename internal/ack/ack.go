// Package ack signs the links that let a person act on one alert without signing in.
package ack

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Signer struct{ key []byte }

// New derives its own key, so a link can never be confused with stored secrets.
func New(secret []byte) *Signer {
	if len(secret) == 0 {
		return nil
	}
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("seriema ack link"))
	return &Signer{m.Sum(nil)}
}

func (s *Signer) mac(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *Signer) Sign(alertID, userID string, expires time.Time) string {
	p := base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%s|%s|%d", alertID, userID, expires.Unix()))
	return p + "." + s.mac(p)
}

func (s *Signer) Parse(token string, now time.Time) (string, string, bool) {
	p, sig, found := strings.Cut(token, ".")
	if s == nil || !found || !hmac.Equal([]byte(sig), []byte(s.mac(p))) {
		return "", "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(p)
	parts := strings.Split(string(raw), "|")
	if err != nil || len(parts) != 3 {
		return "", "", false
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || now.Unix() >= exp {
		return "", "", false
	}
	return parts[0], parts[1], true
}
