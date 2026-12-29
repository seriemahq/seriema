// Package limits keeps one person or service from growing without end.
package limits

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrReached = errors.New("limit reached")

// Defaults are what applies to a limit the administrator has not changed.
var Defaults = map[string]int{
	"contactsPerUser":      10,
	"rulesPerUser":         20,
	"keysPerService":       20,
	"heartbeatsPerService": 20,
	"openAlertsPerService": 1000,
	"overridesPerSchedule": 100,
	"peoplePerRotation":    50,
}

// Querier is satisfied by both the pool and a transaction.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Of returns the value in force.
func Of(ctx context.Context, q Querier, name string) (int, error) {
	n := Defaults[name]
	err := q.QueryRow(ctx, "SELECT coalesce((limits->>$1)::int, $2) FROM settings", name, n).Scan(&n)
	return n, err
}

// Room fails when one more would pass the limit; count is a query of what exists.
func Room(ctx context.Context, q Querier, name, count string, args ...any) error {
	max, err := Of(ctx, q, name)
	if err != nil {
		return err
	}
	var have int
	if err := q.QueryRow(ctx, count, args...).Scan(&have); err != nil {
		return err
	}
	if have >= max {
		return ErrReached
	}
	return nil
}
