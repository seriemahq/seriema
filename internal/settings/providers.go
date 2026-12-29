package settings

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/notify"
)

var ErrSecretRequired = errors.New("secret required")

type Provider struct {
	Kind      string        `json:"kind"`
	Enabled   bool          `json:"enabled"`
	Config    notify.Config `json:"config"`
	HasSecret bool          `json:"hasSecret"`
	TestedAt  *time.Time    `json:"testedAt"`
	LastError string        `json:"lastError"`
}

// Providers lists every supported kind, configured or not.
func (s *Store) Providers(ctx context.Context) ([]Provider, error) {
	rows, err := s.pool.Query(ctx, "SELECT kind, enabled, config, secret IS NOT NULL, tested_at, last_error FROM providers")
	if err != nil {
		return nil, err
	}
	saved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Provider, error) {
		var p Provider
		return p, row.Scan(&p.Kind, &p.Enabled, &p.Config, &p.HasSecret, &p.TestedAt, &p.LastError)
	})
	if err != nil {
		return nil, err
	}
	out := make([]Provider, len(notify.Kinds))
	for i, kind := range notify.Kinds {
		out[i] = Provider{Kind: kind}
		if j := slices.IndexFunc(saved, func(p Provider) bool { return p.Kind == kind }); j >= 0 {
			out[i] = saved[j]
		}
	}
	return out, nil
}

// destination is where the secret would be sent.
func destination(c notify.Config) string {
	b, _ := json.Marshal([]any{c.Host, c.Port, c.TLS, c.User, c.URL})
	return string(b)
}

func (s *Store) SaveProvider(ctx context.Context, actorID, kind string, enabled bool, c notify.Config, secret string) error {
	if err := notify.Validate(kind, c); err != nil {
		return ErrInvalid
	}
	needsSecret := kind != "smtp" || c.User != ""
	if secret != "" && notify.ValidateSecret(kind, secret) != nil {
		return ErrInvalid
	}
	if secret != "" && s.box == nil {
		return ErrNoSecretKey
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var old notify.Config
		var sealed []byte
		err := tx.QueryRow(ctx, "SELECT config, secret FROM providers WHERE kind = $1 FOR UPDATE", kind).Scan(&old, &sealed)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch {
		case secret != "":
			sealed = s.box.seal([]byte(secret), kind)
		case !needsSecret:
			sealed = nil
		case sealed == nil || destination(old) != destination(c):
			return ErrSecretRequired
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO providers (kind, enabled, config, secret) VALUES ($1,$2,$3,$4)
			ON CONFLICT (kind) DO UPDATE SET enabled = $2, config = $3, secret = $4, tested_at = NULL, last_error = ''
			RETURNING id`, kind, enabled, c, sealed).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "provider", id)
	})
}

// Test sends m with the saved configuration and records the outcome. The
// first result is the delivery failure; the second, a failure of our own.
func (s *Store) Test(ctx context.Context, kind, to string, m notify.Message) (error, error) {
	var c notify.Config
	var sealed []byte
	err := s.pool.QueryRow(ctx, "SELECT config, secret FROM providers WHERE kind = $1", kind).Scan(&c, &sealed)
	if err != nil {
		return nil, directory.Translate(err)
	}
	var secret []byte
	if sealed != nil {
		if s.box == nil {
			return nil, ErrNoSecretKey
		}
		if secret, err = s.box.open(sealed, kind); err != nil {
			return errors.New("cannot read the saved secret; enter it again"), nil
		}
	}
	m.To = to
	sendErr := notify.Send(ctx, kind, c, string(secret), m)
	text := ""
	if sendErr != nil {
		text = sendErr.Error()
	}
	_, err = s.pool.Exec(ctx, "UPDATE providers SET tested_at = now(), last_error = $2 WHERE kind = $1", kind, text)
	return sendErr, err
}
