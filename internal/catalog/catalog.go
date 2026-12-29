// Package catalog stores the services that raise alerts and their API keys.
package catalog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/limits"
)

var ErrInvalid = errors.New("invalid service or key")

var kinds = []string{"alertmanager", "grafana", "generic"}

type Key struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Last4      string     `json:"last4"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

type Service struct {
	ID          string  `json:"id"`
	TeamID      string  `json:"teamId"`
	TeamName    string  `json:"teamName"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PolicyID    *string `json:"policyId"`
	HasSchedule bool    `json:"hasSchedule"` // its team has someone to call by default
	Keys        []Key   `json:"keys"`

	MaintenanceUntil *time.Time `json:"maintenanceUntil"` // only while it lasts
	// BrokenPolicy is true when its policy points at a schedule that is gone.
	BrokenPolicy bool        `json:"brokenPolicy"`
	Heartbeats   []Heartbeat `json:"heartbeats"`
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) write(ctx context.Context, fn func(pgx.Tx) error) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, fn))
}

func (s *Store) Services(ctx context.Context) ([]Service, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id, s.team_id, t.name, s.name, s.description, s.policy_id,
		EXISTS (SELECT 1 FROM schedules c WHERE c.team_id = s.team_id),
		CASE WHEN s.maintenance_until > now() THEN s.maintenance_until END,
		EXISTS (SELECT 1 FROM escalation_policies p, jsonb_array_elements(p.steps) st, jsonb_array_elements(st->'targets') tg
			WHERE p.id = s.policy_id AND tg->>'kind' IN ('schedule', 'rotation')
			AND NOT EXISTS (SELECT 1 FROM schedules c WHERE c.id::text = split_part(tg->>'id', '/', 1)
				AND (tg->>'kind' = 'schedule' OR c.layers @> jsonb_build_array(jsonb_build_object('id', split_part(tg->>'id', '/', 2))))))
		FROM services s JOIN teams t ON t.id = s.team_id ORDER BY lower(s.name), lower(t.name)`)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Service, error) {
		v := Service{Keys: []Key{}, Heartbeats: []Heartbeat{}}
		return v, row.Scan(&v.ID, &v.TeamID, &v.TeamName, &v.Name, &v.Description, &v.PolicyID, &v.HasSchedule, &v.MaintenanceUntil, &v.BrokenPolicy)
	})
	if err != nil {
		return nil, err
	}
	rows, err = s.pool.Query(ctx, `SELECT service_id, id, name, kind, last4, created_at, last_used_at
		FROM api_keys WHERE revoked_at IS NULL ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var serviceID string
		var k Key
		if err := rows.Scan(&serviceID, &k.ID, &k.Name, &k.Kind, &k.Last4, &k.CreatedAt, &k.LastUsedAt); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(list, func(v Service) bool { return v.ID == serviceID }); i >= 0 {
			list[i].Keys = append(list[i].Keys, k)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, s.heartbeats(ctx, list)
}

func (s *Store) CreateService(ctx context.Context, actorID, teamID, name, description string) (string, error) {
	if name = strings.TrimSpace(name); name == "" {
		return "", ErrInvalid
	}
	var id string
	err := s.write(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "INSERT INTO services (team_id, name, description) VALUES ($1,$2,$3) RETURNING id",
			teamID, name, description).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "service", id)
	})
	return id, err
}

// change runs a statement that must touch the row id, then audits it.
func (s *Store) change(ctx context.Context, actorID, action, target, id, sql string, args ...any) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrNotFound
		}
		return directory.Audit(ctx, tx, actorID, action, target, id)
	})
}

func (s *Store) UpdateService(ctx context.Context, actorID, id, name, description string) error {
	if name = strings.TrimSpace(name); name == "" {
		return ErrInvalid
	}
	return s.change(ctx, actorID, "update", "service", id,
		"UPDATE services SET name = $2, description = $3 WHERE id = $1", id, name, description)
}

func (s *Store) DeleteService(ctx context.Context, actorID, id string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		// The row lock makes a concurrent alert insert wait, then fail.
		if err := tx.QueryRow(ctx, "SELECT id FROM services WHERE id = $1 FOR UPDATE", id).Scan(&id); err != nil {
			return err
		}
		var open bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM alerts WHERE service_id = $1 AND status <> 'closed')",
			id).Scan(&open); err != nil {
			return err
		}
		if open {
			return directory.ErrHasOpenAlerts
		}
		if _, err := tx.Exec(ctx, "DELETE FROM services WHERE id = $1", id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "delete", "service", id)
	})
}

func hash(key string) []byte { sum := sha256.Sum256([]byte(key)); return sum[:] }

// CreateKey returns the key itself, which is never readable again.
func (s *Store) CreateKey(ctx context.Context, actorID, serviceID, name, kind string) (string, error) {
	if name = strings.TrimSpace(name); name == "" || !slices.Contains(kinds, kind) {
		return "", ErrInvalid
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	key := "srm_" + base64.RawURLEncoding.EncodeToString(raw)
	err := s.write(ctx, func(tx pgx.Tx) error {
		if err := limits.Room(ctx, tx, "keysPerService", "SELECT count(*) FROM api_keys WHERE service_id = $1 AND revoked_at IS NULL", serviceID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO api_keys (service_id, name, kind, hash, last4)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, serviceID, name, kind, hash(key), key[len(key)-4:]).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "api_key", id)
	})
	return key, err
}

func (s *Store) RevokeKey(ctx context.Context, actorID, id string) error {
	return s.change(ctx, actorID, "revoke", "api_key", id,
		"UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL", id)
}

// Authenticate finds the service of a live key and notes that it was used.
func (s *Store) Authenticate(ctx context.Context, key string) (serviceID, kind string, err error) {
	err = s.pool.QueryRow(ctx, `UPDATE api_keys SET last_used_at = now()
		WHERE hash = $1 AND revoked_at IS NULL RETURNING service_id, kind`, hash(key)).Scan(&serviceID, &kind)
	return serviceID, kind, directory.Translate(err)
}

// SetPolicy links a service to a policy of its own team; "" unlinks it.
func (s *Store) SetPolicy(ctx context.Context, actorID, id, policyID string) error {
	return s.change(ctx, actorID, "update", "service", id, `UPDATE services s SET policy_id = nullif($2, '')::uuid
		WHERE s.id = $1 AND ($2 = '' OR EXISTS (SELECT 1 FROM escalation_policies p
		WHERE p.id::text = $2 AND p.team_id = s.team_id))`, id, policyID)
}
