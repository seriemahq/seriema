package outbox

import (
	"context"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestMessagesAreEditedOncePerState(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	var alertID, id string
	// seed: time, serviço e alerta mínimos
	if err := pool.QueryRow(ctx, `WITH t AS (INSERT INTO teams (name) VALUES ('t') RETURNING id),
		v AS (INSERT INTO services (team_id, name) SELECT id, 's' FROM t RETURNING id)
		INSERT INTO alerts (service_id, dedup_key, title, labels, annotations, priority)
		SELECT id, 'k', 'x', '{}', '{}', 1 FROM v RETURNING id`).Scan(&alertID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO notifications (alert_id, kind, provider, lang, run_at, status)
		VALUES ($1, 'alert', 'telegram', 'en', now(), 'sent') RETURNING id`, alertID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRef(ctx, id, "-42/7"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, ok, _ := s.ClaimEdit(ctx, now); ok {
		t.Fatal("nothing changed yet")
	}
	_, _ = pool.Exec(ctx, "UPDATE alerts SET status = 'acked'")
	e, ok, err := s.ClaimEdit(ctx, now)
	if err != nil || !ok || e.Ref != "-42/7" {
		t.Fatalf("%+v %v %v", e, ok, err)
	}
	if err := s.Edited(ctx, e.ID, "acked", nil); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.ClaimEdit(ctx, now.Add(time.Hour)); ok {
		t.Fatal("edited twice")
	}
}
