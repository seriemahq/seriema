package directory

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/schedule"
)

type Temporary struct {
	ID       string                `json:"id"`
	StartsAt time.Time             `json:"startsAt"`
	EndsAt   time.Time             `json:"endsAt"`
	Shifts   []schedule.Assignment `json:"shifts"`
}

// Covered reports whether someone is assigned through the whole period.
func (t Temporary) Covered() bool {
	list := slices.Clone(t.Shifts)
	slices.SortFunc(list, func(a, b schedule.Assignment) int { return a.Start.Compare(b.Start) })
	reached := t.StartsAt
	for _, a := range list {
		if a.Start.After(reached) {
			return false
		}
		if a.End.After(reached) {
			reached = a.End
		}
	}
	return !reached.Before(t.EndsAt)
}

// CreateTemporary refuses a period that overlaps another of the same schedule.
func (st *Store) CreateTemporary(ctx context.Context, actorID, scheduleID string, t Temporary) (string, error) {
	err := st.write(ctx, func(tx pgx.Tx) error {
		// The lock makes two overlapping requests take turns.
		if _, err := tx.Exec(ctx, "SELECT 1 FROM schedules WHERE id = $1 FOR UPDATE", scheduleID); err != nil {
			return err
		}
		var overlaps bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM temporaries WHERE schedule_id = $1
			AND starts_at < $3 AND ends_at > $2)`, scheduleID, t.StartsAt, t.EndsAt).Scan(&overlaps); err != nil {
			return err
		}
		if overlaps {
			return ErrConflict
		}
		if err := tx.QueryRow(ctx, "INSERT INTO temporaries (schedule_id, starts_at, ends_at, shifts) VALUES ($1,$2,$3,$4) RETURNING id",
			scheduleID, t.StartsAt, t.EndsAt, t.Shifts).Scan(&t.ID); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "temporary", t.ID)
	})
	return t.ID, err
}

func (st *Store) DeleteTemporary(ctx context.Context, actorID, scheduleID, id string) error {
	return st.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM temporaries WHERE id = $1 AND schedule_id = $2", id, scheduleID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "delete", "temporary", id)
	})
}
