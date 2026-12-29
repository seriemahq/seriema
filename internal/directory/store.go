// Package directory stores people, teams and membership.
package directory

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrConflict      = errors.New("conflict")
	ErrLastAdmin     = errors.New("last active admin")
	ErrHasOpenAlerts = errors.New("has open alerts")
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func translate(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505":
		return ErrConflict
	case errors.As(err, &pg) && pg.Code == "23503":
		return ErrNotFound
	}
	return err
}

// write runs a change and its audit entry in one transaction.
func (s *Store) write(ctx context.Context, fn func(pgx.Tx) error) error {
	return translate(pgx.BeginFunc(ctx, s.pool, fn))
}

func audit(ctx context.Context, tx pgx.Tx, actorID string, action, targetType string, targetID string) error {
	_, err := tx.Exec(ctx, "INSERT INTO audit_log (actor_id, action, target_type, target_id) VALUES ($1,$2,$3,$4)",
		actorID, action, targetType, targetID)
	return err
}

// Audit records a configuration change inside the caller's transaction.
func Audit(ctx context.Context, tx pgx.Tx, actorID, action, targetType, targetID string) error {
	return audit(ctx, tx, actorID, action, targetType, targetID)
}

// Translate turns database errors into the errors of this package.
func Translate(err error) error { return translate(err) }
