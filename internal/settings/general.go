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
	AutoCloseDays int    `json:"autoCloseDays"` // zero means never
	CleanupDays   int    `json:"cleanupDays"`

	RequiredLabels string `json:"requiredLabels"` // label keys, comma separated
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
	err := s.pool.QueryRow(ctx, "SELECT organization, public_url, language, timezone, email_provider, auto_close_days, cleanup_days, required_labels FROM settings").
		Scan(&g.Organization, &g.PublicURL, &g.Language, &g.Timezone, &g.EmailProvider, &g.AutoCloseDays, &g.CleanupDays, &g.RequiredLabels)
	return g, err
}

func httpURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *Store) SaveGeneral(ctx context.Context, actorID string, g General) error {
	g.Organization = strings.TrimSpace(g.Organization)
	var keys []string
	for _, k := range strings.Split(g.RequiredLabels, ",") {
		if k = strings.TrimSpace(k); k != "" {
			keys = append(keys, k)
		}
	}
	g.RequiredLabels = strings.Join(keys, ",")
	if len(g.RequiredLabels) > 500 {
		return ErrInvalid
	}
	if _, err := time.LoadLocation(g.Timezone); err != nil || g.Timezone == "" ||
		g.Organization == "" || g.AutoCloseDays < 0 || g.AutoCloseDays > 3650 || g.CleanupDays < 0 || g.CleanupDays > 3650 || !slices.Contains([]string{"", "smtp", "resend"}, g.EmailProvider) || (g.PublicURL != "" && !httpURL(g.PublicURL)) {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `UPDATE settings SET organization=$1, public_url=$2, language=$3, timezone=$4, email_provider=$5, auto_close_days=$6, cleanup_days=$7, required_labels=$8
			RETURNING id`, g.Organization, g.PublicURL, g.Language, g.Timezone, g.EmailProvider, g.AutoCloseDays, g.CleanupDays, g.RequiredLabels).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "settings", id)
	})
}
