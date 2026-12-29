package contact

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestVerifyRulesAndPlan(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	var ana string
	if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'pt-BR', 'UTC') RETURNING id`).Scan(&ana); err != nil {
		t.Fatal(err)
	}
	// Without rules the account e-mail is the safety net.
	lang, plan, err := s.Plan(ctx, pool, ana)
	if err != nil || lang != "pt-BR" || len(plan) != 1 || plan[0] != (Delivery{Provider: "email", Address: "ana@x.test"}) {
		t.Fatalf("plan = %v %q %v", plan, lang, err)
	}
	id, code, err := s.Add(ctx, ana, "telegram", "42")
	if err != nil || len(code) != 6 {
		t.Fatalf("code = %q, %v", code, err)
	}
	if err := s.SaveRules(ctx, ana, []Rule{{ContactID: id, DelayMinutes: 0}}, false); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unverified contact accepted: %v", err)
	}
	now := time.Now()
	if err := s.Verify(ctx, ana, id, "000000x", now); !errors.Is(err, ErrBadCode) {
		t.Fatal(err)
	}
	if err := s.Verify(ctx, ana, id, code, now.Add(11*time.Minute)); !errors.Is(err, ErrBadCode) {
		t.Fatalf("expired code accepted: %v", err)
	}
	if err := s.Verify(ctx, ana, id, code, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRules(ctx, ana, []Rule{{ContactID: id, DelayMinutes: 5}}, true); err != nil {
		t.Fatal(err)
	}
	if _, plan, _ = s.Plan(ctx, pool, ana); len(plan) != 1 || plan[0] != (Delivery{"telegram", "42", 5}) {
		t.Fatalf("plan = %v", plan)
	}
	// Five wrong guesses burn the code.
	id2, code2, _ := s.Add(ctx, ana, "slack", "U1")
	for range 5 {
		_ = s.Verify(ctx, ana, id2, "nope00", now)
	}
	if err := s.Verify(ctx, ana, id2, code2, now); !errors.Is(err, ErrBadCode) {
		t.Fatalf("code survived 5 attempts: %v", err)
	}
}
