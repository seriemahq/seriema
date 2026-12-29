package escalation

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/outbox"
)

type OnCaller interface {
	OnCall(ctx context.Context, scheduleID string, at time.Time) ([]string, error)
}

type Store struct {
	pool     *pgxpool.Pool
	contacts *contact.Store
	queue    *outbox.Store
	oncall   OnCaller
}

func NewStore(pool *pgxpool.Pool, contacts *contact.Store, queue *outbox.Store, oncall OnCaller) *Store {
	return &Store{pool, contacts, queue, oncall}
}

const selectPolicies = "SELECT id, team_id, name, repeat, steps FROM escalation_policies"

func (s *Store) Policies(ctx context.Context, teamID string) ([]Policy, error) {
	rows, err := s.pool.Query(ctx, selectPolicies+" WHERE team_id = $1 ORDER BY lower(name)", teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Policy])
}

func (s *Store) Policy(ctx context.Context, id string) (Policy, error) {
	rows, err := s.pool.Query(ctx, selectPolicies+" WHERE id = $1", id)
	if err != nil {
		return Policy{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Policy])
	return p, directory.Translate(err)
}

// Save creates p when it has no id and replaces it otherwise.
func (s *Store) Save(ctx context.Context, actorID string, p Policy) (string, error) {
	p.Name = strings.TrimSpace(p.Name)
	if err := Validate(p); err != nil {
		return "", err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, step := range p.Steps {
			for _, t := range step.Targets {
				var ok bool
				var err error
				switch t.Kind {
				case "schedule":
					err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schedules WHERE id::text = $1 AND team_id = $2)",
						t.ID, p.TeamID).Scan(&ok)
				case "rotation":
					id, layer, _ := strings.Cut(t.ID, "/")
					err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schedules WHERE id::text = $1 AND team_id = $2
						AND layers @> jsonb_build_array(jsonb_build_object('id', $3::text)))`, id, p.TeamID, layer).Scan(&ok)
				case "user":
					err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE id::text = $1 AND active)", t.ID).Scan(&ok)
				default:
					ok = true
				}
				if err != nil {
					return err
				}
				if !ok {
					return ErrInvalid
				}
			}
		}
		action := "update"
		var err error
		if p.ID == "" {
			action = "create"
			err = tx.QueryRow(ctx, "INSERT INTO escalation_policies (team_id, name, repeat, steps) VALUES ($1,$2,$3,$4) RETURNING id",
				p.TeamID, p.Name, p.Repeat, p.Steps).Scan(&p.ID)
		} else {
			err = tx.QueryRow(ctx, "UPDATE escalation_policies SET name=$2, repeat=$3, steps=$4 WHERE id=$1 RETURNING id",
				p.ID, p.Name, p.Repeat, p.Steps).Scan(&p.ID)
		}
		if err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, action, "policy", p.ID)
	})
	return p.ID, directory.Translate(err)
}

func (s *Store) Delete(ctx context.Context, actorID, id string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM escalation_policies WHERE id = $1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return directory.Audit(ctx, tx, actorID, "delete", "policy", id)
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return directory.ErrConflict // a service still uses it
	}
	return directory.Translate(err)
}
