package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/notify"
	"github.com/seriemahq/seriema/internal/outbox"
)

var ErrSecretRequired = errors.New("secret required")

type Provider struct {
	Kind        string        `json:"kind"`
	Enabled     bool          `json:"enabled"`
	Config      notify.Config `json:"config"`
	HasSecret   bool          `json:"hasSecret"`
	HasAppToken bool          `json:"hasAppToken"`
	TestedAt    *time.Time    `json:"testedAt"`
	LastError   string        `json:"lastError"`
}

// Providers lists every supported kind, configured or not.
func (s *Store) Providers(ctx context.Context) ([]Provider, error) {
	rows, err := s.pool.Query(ctx, "SELECT kind, enabled, config, secret IS NOT NULL, app_secret IS NOT NULL, tested_at, last_error FROM providers")
	if err != nil {
		return nil, err
	}
	saved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Provider, error) {
		var p Provider
		return p, row.Scan(&p.Kind, &p.Enabled, &p.Config, &p.HasSecret, &p.HasAppToken, &p.TestedAt, &p.LastError)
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
		if kind == "slack" && c.Buttons {
			var has bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM providers WHERE kind = 'slack' AND app_secret IS NOT NULL)").Scan(&has); err != nil {
				return err
			}
			if !has {
				return ErrSecretRequired
			}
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

// load reads a saved provider with its secret opened.
func (s *Store) load(ctx context.Context, kind string) (enabled bool, c notify.Config, secret string, err error) {
	var sealed []byte
	err = s.pool.QueryRow(ctx, "SELECT enabled, config, secret FROM providers WHERE kind = $1", kind).Scan(&enabled, &c, &sealed)
	if err != nil || sealed == nil {
		return enabled, c, "", directory.Translate(err)
	}
	if s.box == nil {
		return enabled, c, "", ErrNoSecretKey
	}
	plain, err := s.box.open(sealed, kind)
	if err != nil {
		return enabled, c, "", errUnreadable
	}
	return enabled, c, string(plain), nil
}

var errUnreadable = errors.New("cannot read the saved secret; enter it again")

// Test sends m with the saved configuration and records the outcome. The
// first result is the delivery failure; the second, a failure of our own.
func (s *Store) Test(ctx context.Context, kind, to string, m notify.Message) (error, error) {
	_, c, secret, err := s.load(ctx, kind)
	if errors.Is(err, errUnreadable) {
		return err, nil
	}
	if err != nil {
		return nil, err
	}
	m.To = to
	sendErr := notify.Send(ctx, kind, c, secret, m)
	text := ""
	if sendErr != nil {
		text = sendErr.Error()
	}
	_, err = s.pool.Exec(ctx, "UPDATE providers SET tested_at = now(), last_error = $2 WHERE kind = $1", kind, text)
	return sendErr, err
}

// Deliver sends m through an enabled provider and returns the reference of the
// chat message, if any. "email" picks SMTP or Resend.
func (s *Store) Deliver(ctx context.Context, kind string, m notify.Message) (string, error) {
	if kind == "email" {
		var err error
		if kind, err = s.EmailProvider(ctx); err != nil {
			return "", err
		}
	}
	provider := kind
	if kind == "sms" || kind == "voice" {
		provider = "twilio"
	}
	c, secret, err := s.available(ctx, provider)
	if err != nil {
		return "", err
	}
	if !c.Buttons {
		m.Buttons = nil
	}
	return notify.Post(ctx, kind, c, secret, m)
}

// EditMessage rewrites a chat message already posted.
func (s *Store) EditMessage(ctx context.Context, kind, ref string, m notify.Message) error {
	c, secret, err := s.available(ctx, kind)
	if err != nil {
		return err
	}
	if !c.Buttons {
		m.Buttons = nil
	}
	return notify.Edit(ctx, kind, secret, ref, m)
}

func (s *Store) available(ctx context.Context, kind string) (notify.Config, string, error) {
	enabled, c, secret, err := s.load(ctx, kind)
	if err != nil || !enabled {
		return c, "", fmt.Errorf("%w: provider %s is not available", outbox.ErrPermanent, kind)
	}
	return c, secret, nil
}

// EmailProvider is the chosen e-mail provider, or the first enabled one.
func (s *Store) EmailProvider(ctx context.Context) (string, error) {
	var kind string
	err := s.pool.QueryRow(ctx, `SELECT p.kind FROM providers p, settings s
		WHERE p.enabled AND p.kind IN ('smtp', 'resend')
		ORDER BY p.kind = s.email_provider DESC, p.kind = 'smtp' DESC LIMIT 1`).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: no e-mail provider is enabled", outbox.ErrPermanent)
	}
	return kind, err
}
