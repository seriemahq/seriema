// Package settings stores what administrators configure for the whole install.
package settings

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
)

var ErrInvalid = errors.New("invalid settings")

type General struct {
	Organization  string `json:"organization"`
	PublicURL     string `json:"publicUrl"`
	Language      string `json:"language"`
	Timezone      string `json:"timezone"`
	EmailProvider string `json:"emailProvider"`
}

type Store struct {
	pool *pgxpool.Pool
	box  *box
}

// NewStore accepts a nil key: everything works except saving secrets.
func NewStore(pool *pgxpool.Pool, key []byte) (*Store, error) {
	s := &Store{pool: pool}
	if len(key) == 0 {
		return s, nil
	}
	b, err := newBox(key)
	s.box = b
	return s, err
}

func (s *Store) CanStoreSecrets() bool { return s.box != nil }

func (s *Store) General(ctx context.Context) (General, error) {
	var g General
	err := s.pool.QueryRow(ctx, "SELECT organization, public_url, language, timezone, email_provider FROM settings").
		Scan(&g.Organization, &g.PublicURL, &g.Language, &g.Timezone, &g.EmailProvider)
	return g, err
}

func httpURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *Store) SaveGeneral(ctx context.Context, actorID string, g General) error {
	g.Organization = strings.TrimSpace(g.Organization)
	if _, err := time.LoadLocation(g.Timezone); err != nil || g.Timezone == "" ||
		g.Organization == "" || !slices.Contains([]string{"", "smtp", "resend"}, g.EmailProvider) || (g.PublicURL != "" && !httpURL(g.PublicURL)) {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `UPDATE settings SET organization=$1, public_url=$2, language=$3, timezone=$4, email_provider=$5
			RETURNING id`, g.Organization, g.PublicURL, g.Language, g.Timezone, g.EmailProvider).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "settings", id)
	})
}
