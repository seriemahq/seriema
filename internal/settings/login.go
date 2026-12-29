package settings

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
)

// LoginConfig is one way of signing in through someone else.
type LoginConfig struct {
	Kind      string `json:"kind"` // oidc or github
	Enabled   bool   `json:"enabled"`
	Name      string `json:"name"`   // on the button
	Issuer    string `json:"issuer"` // OIDC issuer, or the address of a GitHub Enterprise
	ClientID  string `json:"clientId"`
	Scopes    string `json:"scopes"`
	NewUsers  bool   `json:"newUsers"`
	TrustMail bool   `json:"trustEmail"` // accept an e-mail the provider does not mark as verified
	Domains   string `json:"allowedDomains"`
	Users     string `json:"allowedUsers"` // GitHub logins
	Orgs      string `json:"allowedOrgs"`
	NameClaim string `json:"nameClaim"`
	MailClaim string `json:"emailClaim"`
	HasSecret bool   `json:"hasSecret"`
}

// List splits a comma separated field.
func List(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
}

var loginKinds = []string{"oidc", "github"}

func loginOwner(kind string) string { return "login:" + kind }

// Logins returns both kinds, configured or not.
func (s *Store) Logins(ctx context.Context) ([]LoginConfig, error) {
	out := make([]LoginConfig, len(loginKinds))
	for i, kind := range loginKinds {
		c := LoginConfig{}
		err := s.pool.QueryRow(ctx, "SELECT config, enabled, secret IS NOT NULL FROM login_providers WHERE kind = $1", kind).
			Scan(&c, &c.Enabled, &c.HasSecret)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		c.Kind = kind
		out[i] = c
	}
	return out, nil
}

// Login returns an enabled provider with its secret.
func (s *Store) Login(ctx context.Context, kind string) (LoginConfig, string, error) {
	var c LoginConfig
	var sealed []byte
	err := s.pool.QueryRow(ctx, "SELECT config, secret FROM login_providers WHERE kind = $1 AND enabled", kind).Scan(&c, &sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, "", directory.ErrNotFound
	}
	if err != nil {
		return c, "", err
	}
	if s.box == nil {
		return c, "", ErrNoSecretKey
	}
	plain, err := s.box.open(sealed, loginOwner(kind))
	c.Kind, c.Enabled, c.HasSecret = kind, true, true
	return c, string(plain), err
}

func secureURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
}

// SaveLogin stores a provider; an empty secret keeps the one already there.
func (s *Store) SaveLogin(ctx context.Context, actorID string, c LoginConfig, secret string) error {
	c.Name, c.ClientID = strings.TrimSpace(c.Name), strings.TrimSpace(c.ClientID)
	c.Issuer = strings.TrimSpace(c.Issuer)
	if !slices.Contains(loginKinds, c.Kind) || len(c.Name) > 60 {
		return ErrInvalid
	}
	if c.Enabled {
		switch {
		case c.ClientID == "":
			return ErrInvalid
		case c.Kind == "oidc" && !secureURL(c.Issuer):
			return ErrInvalid
		case c.Kind == "github" && c.Issuer != "" && !secureURL(c.Issuer):
			return ErrInvalid
		// Anyone on GitHub could otherwise make themselves an account.
		case c.Kind == "github" && c.NewUsers && len(List(c.Users)) == 0 && len(List(c.Orgs)) == 0:
			return ErrInvalid
		case c.Kind == "oidc" && c.NewUsers && strings.Contains(c.Issuer, "accounts.google.com") && len(List(c.Domains)) == 0:
			return ErrInvalid
		}
	}
	if secret != "" && s.box == nil {
		return ErrNoSecretKey
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var sealed []byte
		if secret != "" {
			sealed = s.box.seal([]byte(secret), loginOwner(c.Kind))
		}
		var has bool
		if err := tx.QueryRow(ctx, `INSERT INTO login_providers (kind, enabled, config, secret) VALUES ($1,$2,$3,$4)
			ON CONFLICT (kind) DO UPDATE SET enabled = $2, config = $3, secret = coalesce($4, login_providers.secret)
			RETURNING secret IS NOT NULL`, c.Kind, c.Enabled, c, sealed).Scan(&has); err != nil {
			return err
		}
		if c.Enabled && !has {
			return ErrSecretRequired
		}
		var id string
		if err := tx.QueryRow(ctx, "SELECT id FROM settings").Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "login", id)
	})
}

// PasswordLogin tells whether the password form is on. It can only be off while
// another way in is enabled, so that nobody is locked out by accident.
func (s *Store) PasswordLogin(ctx context.Context) (bool, error) {
	var on bool
	err := s.pool.QueryRow(ctx, `SELECT NOT (disable_password AND EXISTS (SELECT 1 FROM login_providers WHERE enabled))
		FROM settings`).Scan(&on)
	return on, err
}

func (s *Store) SetPasswordLogin(ctx context.Context, on bool) error {
	_, err := s.pool.Exec(ctx, "UPDATE settings SET disable_password = $1", !on)
	return err
}
