// Package outbox is the queue of messages waiting to be sent.
package outbox

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrPermanent = errors.New("cannot be delivered")

var backoff = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute}

type Item struct {
	ID, AlertID, UserID, Kind, Provider, Address, Lang string
	RunAt                                              time.Time
	Attempts                                           int
	Code                                               int    // quoted back in an SMS reply
	Body                                               string // ready text, when there is no alert
}

// Job is one message to send; Also are others it stands for.
type Job struct {
	Item
	Also []string
}

type Sent struct {
	UserName string     `json:"userName"`
	Kind     string     `json:"kind"`
	Provider string     `json:"provider"`
	Status   string     `json:"status"`
	Error    string     `json:"error"`
	RunAt    time.Time  `json:"runAt"`
	SentAt   *time.Time `json:"sentAt"`
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Enqueue skips a message already waiting for the same alert and destination.
func (s *Store) Enqueue(ctx context.Context, tx pgx.Tx, i Item) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at)
		SELECT nullif($1,'')::uuid, nullif($2,'')::uuid, $3, $4, $5, $6, $7
		WHERE $1 = '' OR NOT EXISTS (SELECT 1 FROM notifications WHERE alert_id = nullif($1,'')::uuid
			AND user_id IS NOT DISTINCT FROM nullif($2,'')::uuid AND kind = $3 AND provider = $4
			AND address = $5 AND run_at = $7 AND status = 'pending')`,
		i.AlertID, i.UserID, i.Kind, i.Provider, i.Address, i.Lang, i.RunAt)
	return err
}

// Claim reserves the next due message for one minute.
func (s *Store) Claim(ctx context.Context, now time.Time) (Job, bool, error) {
	var j Job
	err := s.pool.QueryRow(ctx, `UPDATE notifications SET run_at = $1::timestamptz + interval '1 minute'
		WHERE id = (SELECT id FROM notifications WHERE status = 'pending' AND run_at <= $1
			ORDER BY run_at, id FOR UPDATE SKIP LOCKED LIMIT 1)
		RETURNING id, coalesce(alert_id::text,''), coalesce(user_id::text,''), kind, provider, address, lang, attempts, code, body`, now).
		Scan(&j.ID, &j.AlertID, &j.UserID, &j.Kind, &j.Provider, &j.Address, &j.Lang, &j.Attempts, &j.Code, &j.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return j, false, nil
	}
	if err != nil {
		return j, false, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id FROM notifications WHERE status = 'pending' AND run_at <= $1
		AND kind = 'alert' AND provider = $2 AND address = $3 AND id <> $4`, now, j.Provider, j.Address, j.ID)
	if err != nil {
		return j, false, err
	}
	also, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if len(also)+1 > 5 && j.Kind == "alert" {
		j.Also = also
	}
	return j, true, err
}

func (s *Store) Finish(ctx context.Context, now time.Time, j Job, sendErr error) error {
	ids := append([]string{j.ID}, j.Also...)
	if sendErr == nil {
		_, err := s.pool.Exec(ctx, "UPDATE notifications SET status = 'sent', sent_at = $2, last_error = '' WHERE id = ANY($1)", ids, now)
		return err
	}
	status, next := "pending", now
	if errors.Is(sendErr, ErrPermanent) || j.Attempts >= len(backoff) {
		status = "failed"
	} else {
		next = now.Add(backoff[j.Attempts])
	}
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET status = $2, run_at = $3, attempts = attempts + 1, last_error = $4
		WHERE id = ANY($1) AND status = 'pending'`, ids, status, next, sendErr.Error())
	return err
}

// Cancel drops what has not left yet. Change notices are kept.
func Cancel(ctx context.Context, tx pgx.Tx, alertID string) error {
	_, err := tx.Exec(ctx, "UPDATE notifications SET status = 'canceled' WHERE alert_id = $1 AND status = 'pending' AND kind = 'alert'", alertID)
	return err
}

func (s *Store) ForAlert(ctx context.Context, alertID string) ([]Sent, error) {
	rows, err := s.pool.Query(ctx, `SELECT coalesce(u.name,''), n.kind, n.provider, n.status, n.last_error, n.run_at, n.sent_at
		FROM notifications n LEFT JOIN users u ON u.id = n.user_id WHERE n.alert_id = $1 ORDER BY n.id`, alertID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Sent])
}

// Late reports whether something has been waiting since before the given time.
func (s *Store) Late(ctx context.Context, before time.Time) (bool, error) {
	var late bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM notifications WHERE status = 'pending' AND run_at < $1)", before).Scan(&late)
	return late, err
}
