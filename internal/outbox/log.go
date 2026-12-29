package outbox

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Entry is one message as the administrator sees it.
type Entry struct {
	ID         string     `json:"id"`
	CreatedAt  time.Time  `json:"createdAt"`
	SentAt     *time.Time `json:"sentAt"`
	Kind       string     `json:"kind"`
	Provider   string     `json:"provider"`
	Address    string     `json:"address"`
	Status     string     `json:"status"`
	Attempts   int        `json:"attempts"`
	Error      string     `json:"error"`
	Person     string     `json:"person"`
	AlertID    *string    `json:"alertId"`
	AlertTitle string     `json:"alertTitle"`
}

// Log returns the latest 100 messages, filtered by status and by a search in
// the person, the address, the channel and the alert.
func (s *Store) Log(ctx context.Context, query, status string) ([]Entry, error) {
	rows, err := s.pool.Query(ctx, `SELECT n.id, n.created_at, n.sent_at, n.kind, n.provider, n.address, n.status,
			n.attempts, n.last_error, coalesce(u.name, ''), a.id::text, coalesce(a.title, '')
		FROM notifications n LEFT JOIN users u ON u.id = n.user_id LEFT JOIN alerts a ON a.id = n.alert_id
		WHERE ($2 = '' OR n.status = $2)
			AND ($1 = '' OR strpos(lower(concat_ws(' ', u.name, n.address, n.provider, a.title)), lower($1)) > 0)
		ORDER BY n.id DESC LIMIT 100`, query, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Entry])
}
