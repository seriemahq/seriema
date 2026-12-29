package outbox

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Edit struct{ ID, AlertID, Provider, Lang, Ref string }

func (s *Store) SetRef(ctx context.Context, id, ref string) error {
	_, err := s.pool.Exec(ctx, "UPDATE notifications SET external_ref = $2 WHERE id = $1", id, ref)
	return err
}

// ClaimEdit reserves a message whose alert changed since it was last written.
func (s *Store) ClaimEdit(ctx context.Context, now time.Time) (Edit, bool, error) {
	var e Edit
	err := s.pool.QueryRow(ctx, `UPDATE notifications SET edit_after = $1::timestamptz + interval '1 minute'
		WHERE id = (SELECT n.id FROM notifications n JOIN alerts a ON a.id = n.alert_id
			WHERE n.external_ref <> '' AND n.provider IN ('slack', 'telegram') AND n.kind = 'alert' AND n.status = 'sent' AND a.status <> n.shown_status
			AND n.edit_attempts < 5 AND (n.edit_after IS NULL OR n.edit_after <= $1)
			ORDER BY n.id FOR UPDATE OF n SKIP LOCKED LIMIT 1)
		RETURNING id, alert_id, provider, lang, external_ref`, now).Scan(&e.ID, &e.AlertID, &e.Provider, &e.Lang, &e.Ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, false, nil
	}
	return e, err == nil, err
}

// Edited records the outcome. A failed edit is tried again, up to five times.
func (s *Store) Edited(ctx context.Context, id, status string, editErr error) error {
	sql := "UPDATE notifications SET shown_status = $2, edit_attempts = 0, edit_after = NULL WHERE id = $1"
	if editErr != nil {
		sql = "UPDATE notifications SET edit_attempts = edit_attempts + 1 WHERE id = $1 AND $2 <> ''"
	}
	_, err := s.pool.Exec(ctx, sql, id, status)
	return err
}
