package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestPassword(t *testing.T) {
	a, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := HashPassword("correct horse battery")
	if a == b {
		t.Error("salt must differ")
	}
	if !VerifyPassword(a, "correct horse battery") {
		t.Error("right password rejected")
	}
	if VerifyPassword(a, "wrong") || VerifyPassword("garbage", "wrong") {
		t.Error("wrong password accepted")
	}
}

func TestSessions(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	var uid string
	err := pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role,language,timezone)
		VALUES ('a','a@x.test','h','admin','en','UTC') RETURNING id`).Scan(&uid)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSessions(pool, time.Hour)
	token, err := s.Create(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.UserID(ctx, token); err != nil || got != uid {
		t.Fatalf("got %s, %v", got, err)
	}
	if err := s.Delete(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserID(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("got %v", err)
	}
	expired := NewSessions(pool, -time.Minute)
	old, _ := expired.Create(ctx, uid)
	if _, err := expired.UserID(ctx, old); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired session accepted: %v", err)
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.Allow("k") || !l.Allow("k") || l.Allow("k") {
		t.Fatal("expected two allowed, third refused")
	}
	now = now.Add(time.Minute)
	if !l.Allow("k") {
		t.Fatal("window should have reset")
	}
}
