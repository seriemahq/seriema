package settings

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/seriemahq/seriema/internal/directory"
)

type Listener struct{ Kind, Token, AppToken string }

const appOwner = "slack:app"

// SaveAppToken stores the token Slack needs to open a socket.
func (s *Store) SaveAppToken(ctx context.Context, actorID, token string) error {
	if !strings.HasPrefix(token, "xapp-") {
		return ErrInvalid
	}
	if s.box == nil {
		return ErrNoSecretKey
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO providers (kind, enabled, config, app_secret) VALUES ('slack', false, '{}', $1)
			ON CONFLICT (kind) DO UPDATE SET app_secret = $1 RETURNING id`, s.box.seal([]byte(token), appOwner)).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "provider", id)
	})
}

// Listeners returns the enabled providers that have buttons turned on.
func (s *Store) Listeners(ctx context.Context) ([]Listener, error) {
	if s.box == nil {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT kind, secret, app_secret FROM providers
		WHERE enabled AND kind IN ('slack', 'telegram') AND config->>'buttons' = 'true' AND secret IS NOT NULL ORDER BY kind`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Listener
	for rows.Next() {
		var kind string
		var secret, app []byte
		if err := rows.Scan(&kind, &secret, &app); err != nil {
			return nil, err
		}
		token, err := s.box.open(secret, kind)
		if err != nil {
			continue // unreadable: the provider screen already says so on test
		}
		l := Listener{Kind: kind, Token: string(token)}
		if kind == "slack" {
			plain, err := s.box.open(app, appOwner)
			if err != nil {
				continue
			}
			l.AppToken = string(plain)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
