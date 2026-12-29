package alert

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ingest"
	"github.com/seriemahq/seriema/internal/outbox"
)

var noise = []string{"", "false_positive", "not_actionable", "duplicate", "test"}

// SetNoise records why an alert should not have happened.
func (s *Store) SetNoise(ctx context.Context, actorID, id, reason string) error {
	if !slices.Contains(noise, reason) {
		return ErrInvalid
	}
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE alerts SET noise_reason = $2 WHERE id = $1", id, reason); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "noise", "alert", id)
	}))
}

func missed(id, title string, resolved bool) ingest.Alert {
	return ingest.Alert{DedupKey: "heartbeat:" + id, Title: title, Priority: 2, Resolved: resolved}
}

// Ping records a sign of life and closes the alert its silence had opened.
func (s *Store) Ping(ctx context.Context, token string, now time.Time) error {
	hash := sha256.Sum256([]byte(token))
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id, serviceID string
		var down bool
		err := tx.QueryRow(ctx, "SELECT id, service_id, down FROM heartbeats WHERE hash = $1 FOR UPDATE", hash[:]).
			Scan(&id, &serviceID, &down)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE heartbeats SET last_ping_at = $2, down = false WHERE id = $1", id, now); err != nil {
			return err
		}
		if !down {
			return nil
		}
		return receive(ctx, tx, serviceID, missed(id, "", true))
	}))
}

// Silent opens an alert for one heartbeat that stopped and reports whether it
// found one. A heartbeat that never called is not watched yet.
func (s *Store) Silent(ctx context.Context, now time.Time, title func(name string) string) (bool, error) {
	found := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id, serviceID, name string
		err := tx.QueryRow(ctx, `UPDATE heartbeats SET down = true WHERE id = (SELECT id FROM heartbeats
			WHERE NOT down AND last_ping_at + make_interval(mins => timeout_minutes) <= $1
			FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id, service_id, name`, now).Scan(&id, &serviceID, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		return receive(ctx, tx, serviceID, missed(id, title(name), false))
	})
	return found, err
}

// Housekeeping closes alerts nobody touched and forgets old closed ones.
func (s *Store) Housekeeping(ctx context.Context, now time.Time, closeDays, cleanupDays int) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if closeDays > 0 {
			rows, err := tx.Query(ctx, `UPDATE alerts SET status = 'closed', next_step_at = NULL, updated_at = $1
				WHERE status <> 'closed' AND updated_at < $1::timestamptz - make_interval(days => $2) RETURNING id`, now, closeDays)
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			for _, id := range ids {
				if err := outbox.Cancel(ctx, tx, id); err != nil {
					return err
				}
				if err := event(ctx, tx, id, "expired", nil); err != nil {
					return err
				}
			}
		}
		if cleanupDays > 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM alerts WHERE status = 'closed'
				AND updated_at < $1::timestamptz - make_interval(days => $2)`, now, cleanupDays); err != nil {
				return err
			}
		}
		return nil
	})
}
