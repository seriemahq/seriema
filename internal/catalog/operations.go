package catalog

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/limits"
)

type Heartbeat struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	TimeoutMinutes int        `json:"timeoutMinutes"`
	Last4          string     `json:"last4"`
	LastPingAt     *time.Time `json:"lastPingAt"`
	Down           bool       `json:"down"`
}

func (s *Store) heartbeats(ctx context.Context, list []Service) error {
	rows, err := s.pool.Query(ctx, `SELECT service_id, id, name, timeout_minutes, last4, last_ping_at, down
		FROM heartbeats ORDER BY lower(name), id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var serviceID string
		var h Heartbeat
		if err := rows.Scan(&serviceID, &h.ID, &h.Name, &h.TimeoutMinutes, &h.Last4, &h.LastPingAt, &h.Down); err != nil {
			return err
		}
		if i := slices.IndexFunc(list, func(v Service) bool { return v.ID == serviceID }); i >= 0 {
			list[i].Heartbeats = append(list[i].Heartbeats, h)
		}
	}
	return rows.Err()
}

// CreateHeartbeat returns the token of its address, which is never shown again.
func (s *Store) CreateHeartbeat(ctx context.Context, actorID, serviceID, name string, minutes int) (string, error) {
	if name = strings.TrimSpace(name); name == "" || len(name) > 100 || minutes < 1 || minutes > 10080 {
		return "", ErrInvalid
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := "hb_" + base64.RawURLEncoding.EncodeToString(raw)
	err := s.write(ctx, func(tx pgx.Tx) error {
		if err := limits.Room(ctx, tx, "heartbeatsPerService", "SELECT count(*) FROM heartbeats WHERE service_id = $1", serviceID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO heartbeats (service_id, name, timeout_minutes, hash, last4)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, serviceID, name, minutes, hash(token), token[len(token)-4:]).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "heartbeat", id)
	})
	return token, err
}

// DeleteHeartbeat also closes the alert it may have left open.
func (s *Store) DeleteHeartbeat(ctx context.Context, actorID, id string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		var serviceID string
		if err := tx.QueryRow(ctx, "DELETE FROM heartbeats WHERE id = $1 RETURNING service_id", id).Scan(&serviceID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE alerts SET status = 'closed', next_step_at = NULL, updated_at = now()
			WHERE service_id = $1 AND dedup_key = 'heartbeat:' || $2 AND status <> 'closed'`, serviceID, id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "delete", "heartbeat", id)
	})
}

// Maintenance holds the notifications of a service for some hours; zero ends it.
// Alerts still open start over, so that they warn someone when it is done.
func (s *Store) Maintenance(ctx context.Context, actorID, id string, hours int) error {
	if !slices.Contains([]int{0, 1, 2, 4}, hours) {
		return ErrInvalid
	}
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE services SET maintenance_until = CASE WHEN $2 > 0 THEN now() + make_interval(hours => $2) END
			WHERE id = $1`, id, hours)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrNotFound
		}
		if hours > 0 {
			if _, err := tx.Exec(ctx, `UPDATE notifications SET status = 'canceled' WHERE status = 'pending' AND kind = 'alert'
				AND alert_id IN (SELECT id FROM alerts WHERE service_id = $1)`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE alerts SET steps_run = 0, exhausted = false, next_step_at = now()
				WHERE service_id = $1 AND status = 'open' AND (next_step_at IS NOT NULL OR exhausted)`, id); err != nil {
				return err
			}
		}
		return directory.Audit(ctx, tx, actorID, "maintenance", "service", id)
	})
}
