package directory

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Subscription struct {
	ID           string     `json:"id"`
	UserID       string     `json:"-"`
	ScheduleID   string     `json:"scheduleId"`
	ScheduleName string     `json:"scheduleName"`
	Name         string     `json:"name"`
	Reminders    []int32    `json:"reminders"`
	FullSchedule bool       `json:"full"`
	LastAccessAt *time.Time `json:"lastAccessAt"`
}

func (st *Store) Subscriptions(ctx context.Context, userID string) ([]Subscription, error) {
	rows, err := st.pool.Query(ctx, `SELECT c.id, c.user_id, c.schedule_id, s.name, c.name, c.reminders, c.full_schedule, c.last_access_at
		FROM calendar_subscriptions c JOIN schedules s ON s.id = c.schedule_id WHERE c.user_id = $1 ORDER BY c.id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Subscription])
}

// UseSubscription finds a subscription by its token and notes the access.
func (st *Store) UseSubscription(ctx context.Context, hash []byte) (Subscription, error) {
	var c Subscription
	err := st.pool.QueryRow(ctx, `UPDATE calendar_subscriptions SET last_access_at = now() WHERE hash = $1
		RETURNING user_id, schedule_id, reminders, full_schedule`, hash).Scan(&c.UserID, &c.ScheduleID, &c.Reminders, &c.FullSchedule)
	return c, translate(err)
}

func (st *Store) CreateSubscription(ctx context.Context, userID, scheduleID, name string, hash []byte, reminders []int32, full bool) error {
	_, err := st.pool.Exec(ctx, `INSERT INTO calendar_subscriptions (user_id, schedule_id, name, hash, reminders, full_schedule)
		VALUES ($1,$2,$3,$4,$5,$6)`, userID, scheduleID, name, hash, reminders, full)
	return translate(err)
}

func (st *Store) DeleteSubscription(ctx context.Context, userID, id string) error {
	tag, err := st.pool.Exec(ctx, "DELETE FROM calendar_subscriptions WHERE id = $1 AND user_id = $2", id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
