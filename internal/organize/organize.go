// Package organize keeps the labels of things and each person's favorites.
package organize

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
)

var ErrInvalid = errors.New("invalid label or favorite")

var tables = map[string]string{"service": "services", "schedule": "schedules", "policy": "escalation_policies"}

var key = regexp.MustCompile(`^[A-Za-z0-9_./-]{1,60}$`)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool} }

type All struct {
	Favorites []string                     `json:"favorites"`
	Labels    map[string]map[string]string `json:"labels"`
}

// All returns this person's favorites and every label, by id.
func (s *Store) All(ctx context.Context, userID string) (All, error) {
	out := All{Favorites: []string{}, Labels: map[string]map[string]string{}}
	rows, err := s.pool.Query(ctx, "SELECT target_id::text FROM favorites WHERE user_id = $1", userID)
	if err != nil {
		return out, err
	}
	if out.Favorites, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return out, err
	}
	rows, err = s.pool.Query(ctx, `SELECT id::text, labels FROM services WHERE labels <> '{}'
		UNION ALL SELECT id::text, labels FROM schedules WHERE labels <> '{}'
		UNION ALL SELECT id::text, labels FROM escalation_policies WHERE labels <> '{}'`)
	if err != nil {
		return out, err
	}
	var id string
	var labels map[string]string
	_, err = pgx.ForEachRow(rows, []any{&id, &labels}, func() error {
		out.Labels[id], labels = labels, nil
		return nil
	})
	return out, err
}

func (s *Store) Favorite(ctx context.Context, userID, kind, id string, on bool) error {
	if kind != "team" && tables[kind] == "" {
		return ErrInvalid
	}
	sql := "INSERT INTO favorites (user_id, kind, target_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING"
	if !on {
		sql = "DELETE FROM favorites WHERE user_id = $1 AND kind = $2 AND target_id = $3"
	}
	_, err := s.pool.Exec(ctx, sql, userID, kind, id)
	return directory.Translate(err)
}

// Team is the team that a labelled thing belongs to.
func (s *Store) Team(ctx context.Context, kind, id string) (string, error) {
	if tables[kind] == "" {
		return "", ErrInvalid
	}
	var team string
	err := s.pool.QueryRow(ctx, "SELECT coalesce(team_id::text, '') FROM "+tables[kind]+" WHERE id = $1", id).Scan(&team)
	return team, directory.Translate(err)
}

// Check validates labels and, for services, that the required keys are there.
func (s *Store) Check(ctx context.Context, kind string, labels map[string]string) error {
	if len(labels) > 20 {
		return ErrInvalid
	}
	for k, v := range labels {
		if !key.MatchString(k) || strings.TrimSpace(v) == "" || len(v) > 200 {
			return ErrInvalid
		}
	}
	if kind != "service" {
		return nil
	}
	var required string
	if err := s.pool.QueryRow(ctx, "SELECT required_labels FROM settings").Scan(&required); err != nil || required == "" {
		return err
	}
	if slices.ContainsFunc(strings.Split(required, ","), func(k string) bool { return labels[k] == "" }) {
		return ErrMissing
	}
	return nil
}

var ErrMissing = errors.New("a required label is missing")

func (s *Store) SetLabels(ctx context.Context, actorID, kind, id string, labels map[string]string) error {
	if tables[kind] == "" {
		return ErrInvalid
	}
	if err := s.Check(ctx, kind, labels); err != nil {
		return err
	}
	if labels == nil {
		labels = map[string]string{}
	}
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE "+tables[kind]+" SET labels = $2 WHERE id = $1", id, labels)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrNotFound
		}
		return directory.Audit(ctx, tx, actorID, "labels", kind, id)
	}))
}
