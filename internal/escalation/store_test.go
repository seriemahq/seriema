package escalation

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/directory"
)

func seed(t *testing.T, pool *pgxpool.Pool) (ana, team, service string) {
	t.Helper()
	ctx := context.Background()
	q := func(sql string, args ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return
	}
	ana = q(`INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'en', 'UTC')`)
	team = q("INSERT INTO teams (name) VALUES ('Platform')")
	service = q("INSERT INTO services (team_id, name) VALUES ($1, 'payments')", team)
	return
}

func TestPolicyCRUD(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	s := NewStore(pool, nil, nil, nil)
	services := catalog.NewStore(pool)
	p := Policy{TeamID: team, Name: "Default", Steps: []Step{{WaitMinutes: 5, Targets: []Target{{Kind: "user", ID: ana}}}}}
	id, err := s.Save(ctx, ana, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := services.SetPolicy(ctx, ana, service, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, ana, id); !errors.Is(err, directory.ErrConflict) {
		t.Fatalf("deleted a policy in use: %v", err)
	}
	// A schedule of another team is not a valid target.
	p.Name, p.Steps[0].Targets[0] = "Other", Target{Kind: "schedule", ID: "01900000-0000-7000-8000-000000000000"}
	if _, err := s.Save(ctx, ana, p); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := services.SetPolicy(ctx, ana, service, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, ana, id); err != nil {
		t.Fatal(err)
	}
}
