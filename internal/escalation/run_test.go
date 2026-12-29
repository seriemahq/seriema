package escalation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/outbox"
)

type nobody struct{}

func (nobody) OnCall(context.Context, string, time.Time) ([]string, error) { return nil, nil }

func TestEscalatesUntilAcknowledged(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	queue := outbox.NewStore(pool)
	s := NewStore(pool, contact.NewStore(pool), queue, nobody{})
	id, err := s.Save(ctx, ana, Policy{TeamID: team, Name: "p", Repeat: 0, Steps: []Step{
		{WaitMinutes: 5, Targets: []Target{{Kind: "user", ID: ana}}},
		{WaitMinutes: 5, Targets: []Target{{Kind: "channel", Provider: "teams"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.NewStore(pool).SetPolicy(ctx, ana, service, id); err != nil {
		t.Fatal(err)
	}
	alerts := alert.NewStore(pool)
	alertID, err := alerts.Create(ctx, ana, service, "Disk full", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Second)
	tick := func(at time.Time, want bool) {
		t.Helper()
		did, err := s.Tick(ctx, at, "en")
		if err != nil || did != want {
			t.Fatalf("tick at %v = %v %v", at.Sub(now), did, err)
		}
	}
	count := func() int { list, _ := queue.ForAlert(ctx, alertID); return len(list) }
	tick(now, true)
	tick(now.Add(4*time.Minute), false)
	if count() != 1 {
		t.Fatalf("step 1 queued %d", count())
	}
	tick(now.Add(5*time.Minute), true)
	if count() != 2 {
		t.Fatalf("step 2 queued %d", count())
	}
	tick(now.Add(10*time.Minute), true) // runs out
	a, _, _ := alerts.Get(ctx, alertID)
	if !a.Exhausted || a.NextStepAt != nil || a.Status != "open" {
		t.Fatalf("alert = %+v", a)
	}
	if err := alerts.Move(ctx, ana, alertID, "acked"); err != nil {
		t.Fatal(err)
	}
	for _, n := range must(queue.ForAlert(ctx, alertID)) {
		if n.Status == "pending" {
			t.Fatal("acknowledging must cancel what is waiting")
		}
	}
	if err := s.EscalateNow(ctx, ana, alertID); !errors.Is(err, directory.ErrConflict) {
		t.Fatal(err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
