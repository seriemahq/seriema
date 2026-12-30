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
	alertID, err := alerts.Create(ctx, ana, service, "Disk full", "", 1, nil)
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

type broken struct{}

func (broken) OnCall(context.Context, string, time.Time) ([]string, error) {
	return nil, errors.New("schedule cannot be read")
}

func TestOneBrokenAlertDoesNotBlockTheQueue(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	s := NewStore(pool, contact.NewStore(pool), outbox.NewStore(pool), broken{})
	var schedule string
	if err := pool.QueryRow(ctx, "INSERT INTO schedules (team_id, name, timezone, layers) VALUES ($1,'s','UTC','[]') RETURNING id",
		team).Scan(&schedule); err != nil {
		t.Fatal(err)
	}
	id := must(s.Save(ctx, ana, Policy{TeamID: team, Name: "p", Steps: []Step{
		{WaitMinutes: 5, Targets: []Target{{Kind: "schedule", ID: schedule}}}}}))
	if err := catalog.NewStore(pool).SetPolicy(ctx, ana, service, id); err != nil {
		t.Fatal(err)
	}
	must(alert.NewStore(pool).Create(ctx, ana, service, "Stuck", "", 1, nil))
	now := time.Now().Add(time.Second)
	if _, err := s.Tick(ctx, now, "en"); err == nil {
		t.Fatal("expected the schedule error")
	}
	if did, err := s.Tick(ctx, now, "en"); did || err != nil {
		t.Fatalf("the broken alert is still first in line: %v %v", did, err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestOthersAreToldAboutAChangeOnlyIfTheyAsked(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, _, service := seed(t, pool)
	var bob, carla string
	for name, p := range map[string]*string{"bob": &bob, "carla": &carla} {
		if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role, language, timezone, notify_changes)
			VALUES ($1, $1 || '@x.test', 'x', 'member', 'en', 'UTC', $2) RETURNING id`, name, name == "bob").Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	alerts := alert.NewStore(pool)
	id := must(alerts.Create(ctx, ana, service, "Disk", "", 1, nil))
	for _, u := range []string{ana, bob, carla} {
		if _, err := pool.Exec(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at, status)
			VALUES ($1, $2, 'alert', 'email', 'a@x.test', 'en', now(), 'sent')`, id, u); err != nil {
			t.Fatal(err)
		}
	}
	if err := alerts.Move(ctx, ana, id, "acked"); err != nil {
		t.Fatal(err)
	}
	var who []string
	if err := pool.QueryRow(ctx, "SELECT array_agg(user_id::text) FROM notifications WHERE kind = 'change'").Scan(&who); err != nil {
		t.Fatal(err)
	}
	if len(who) != 1 || who[0] != bob {
		t.Fatalf("told %v, want only bob", who)
	}
}

type always struct{ user string }

func (a always) OnCall(context.Context, string, time.Time) ([]string, error) {
	return []string{a.user}, nil
}

func TestWithoutAPolicyTheOnCallPersonIsNotified(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	queue, alerts := outbox.NewStore(pool), alert.NewStore(pool)
	s := NewStore(pool, contact.NewStore(pool), queue, always{ana})

	// A team with no schedule has nobody to call.
	id, err := alerts.Create(ctx, ana, service, "quiet", "", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a, _, _ := alerts.Get(ctx, id); a.NextStepAt != nil || a.Notifies {
		t.Fatalf("alert = %+v", a)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO schedules (team_id, name, timezone, layers) VALUES ($1,'s','UTC','[]')", team); err != nil {
		t.Fatal(err)
	}
	if id, err = alerts.Create(ctx, ana, service, "Disk full", "", 1, nil); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Second)
	if did, err := s.Tick(ctx, now, "en"); err != nil || !did {
		t.Fatal(did, err)
	}
	if list := must(queue.ForAlert(ctx, id)); len(list) != 1 {
		t.Fatalf("queued %d", len(list))
	}
	if _, err := s.Tick(ctx, now.Add(5*time.Minute), "en"); err != nil {
		t.Fatal(err)
	}
	a, _, _ := alerts.Get(ctx, id)
	if !a.Notifies || !a.Exhausted || a.NextStepAt != nil || len(must(queue.ForAlert(ctx, id))) != 1 {
		t.Fatalf("notified once, then stops: %+v", a)
	}
}

type perSchedule map[string]string

func (p perSchedule) OnCall(_ context.Context, id string, _ time.Time) ([]string, error) {
	return []string{p[id]}, nil
}

func TestServiceOfAllTeamsCallsEveryOnCall(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, _ := seed(t, pool)
	insert := func(sql string, args ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	other := insert("INSERT INTO teams (name) VALUES ('Data') RETURNING id")
	bob := insert(`INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Bob','bob@x.test','x','member','en','UTC') RETURNING id`)
	shared := insert("INSERT INTO services (name, description) VALUES ('database','') RETURNING id")
	calls := perSchedule{}
	queue := outbox.NewStore(pool)
	s := NewStore(pool, contact.NewStore(pool), queue, calls)

	// Nobody has a schedule yet: there is no one to tell.
	alerts := alert.NewStore(pool)
	quiet, err := alerts.Create(ctx, ana, shared, "Nobody", "", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a, _, _ := alerts.Get(ctx, quiet); a.Notifies || a.NextStepAt != nil || a.TeamID != "" {
		t.Fatalf("alert = %+v", a)
	}

	for teamID, user := range map[string]string{team: ana, other: bob} {
		id := insert("INSERT INTO schedules (team_id, name, timezone, layers) VALUES ($1,'s','UTC','[]') RETURNING id", teamID)
		calls[id] = user
		contacts := insert(`INSERT INTO contact_methods (user_id, kind, address, verified_at)
			VALUES ($1::uuid,'email',$1::text || '@x.test', now()) RETURNING id`, user)
		insert("INSERT INTO notification_rules (user_id, contact_id, delay_minutes) VALUES ($1,$2,0) RETURNING id", user, contacts)
	}
	alertID, err := alerts.Create(ctx, ana, shared, "Disk full", "", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if did, err := s.Tick(ctx, time.Now().Add(time.Second), "en"); err != nil || !did {
		t.Fatal(did, err)
	}
	called := map[string]bool{}
	for _, n := range must(queue.ForAlert(ctx, alertID)) {
		called[n.UserName] = true
	}
	if len(called) != 2 {
		t.Fatalf("called %v", called)
	}
}
