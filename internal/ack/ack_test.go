package ack

import (
	"bytes"
	"testing"
	"time"
)

func TestLinks(t *testing.T) {
	s, now := New(bytes.Repeat([]byte{1}, 32)), time.Now()
	token := s.Sign("alert", "user", now.Add(time.Hour))
	if a, u, ok := s.Parse(token, now); !ok || a != "alert" || u != "user" {
		t.Fatal("round trip")
	}
	if _, _, ok := s.Parse(token, now.Add(2*time.Hour)); ok {
		t.Fatal("expired")
	}
	if _, _, ok := s.Parse("x"+token, now); ok {
		t.Fatal("tampered")
	}
	if _, _, ok := New(bytes.Repeat([]byte{2}, 32)).Parse(token, now); ok {
		t.Fatal("other key")
	}
	if New(nil) != nil {
		t.Fatal("no key, no signer")
	}
}
