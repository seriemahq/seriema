package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestRetryBundleAndCancel(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	now := time.Now().Truncate(time.Second)
	add := func(address string) {
		t.Helper()
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			return s.Enqueue(ctx, tx, Item{Kind: "alert", Provider: "telegram", Address: address, Lang: "en", RunAt: now})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	claim := func(at time.Time) (Job, bool) {
		t.Helper()
		j, ok, err := s.Claim(ctx, at)
		if err != nil {
			t.Fatal(err)
		}
		return j, ok
	}
	add("1")
	at := now
	for _, wait := range []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute} {
		j, ok := claim(at)
		if !ok {
			t.Fatalf("nothing due at %v", at.Sub(now))
		}
		if _, again := claim(at); again {
			t.Fatal("claimed twice")
		}
		if err := s.Finish(ctx, at, j, errors.New("boom")); err != nil {
			t.Fatal(err)
		}
		if _, early := claim(at.Add(wait - time.Second)); early {
			t.Fatal("retried too early")
		}
		at = at.Add(wait)
	}
	j, _ := claim(at)
	_ = s.Finish(ctx, at, j, errors.New("boom"))
	if _, ok := claim(at.Add(24 * time.Hour)); ok {
		t.Fatal("fifth failure must be final")
	}
	for range 7 {
		add("2")
	}
	j, _ = claim(now)
	if len(j.Also) != 6 {
		t.Fatalf("bundle = %d", len(j.Also))
	}
	_ = s.Finish(ctx, now, j, nil)
	if _, ok := claim(now.Add(time.Hour)); ok {
		t.Fatal("bundled messages must be gone")
	}
}
