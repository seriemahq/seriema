package outbox

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ByCode finds a sent message by the number quoted in a reply. Nothing found
// is an empty id.
func (s *Store) ByCode(ctx context.Context, provider, address, code string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id FROM notifications WHERE code::text = $1 AND provider = $2
		AND address = $3 AND status = 'sent'`, code, provider, address).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}
