// Package handover tells channels who is on call and keeps a Slack user group
// equal to it.
package handover

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
)

type Notice struct {
	ID       string  `json:"id"`
	Provider string  `json:"provider"`
	Address  string  `json:"address"`
	At       string  `json:"at"` // empty: at every change
	Days     []int16 `json:"days"`
}

// Grouper replaces the members of a Slack user group.
type Grouper func(ctx context.Context, group string, members []string) error

type Store struct {
	Pool      *pgxpool.Pool
	Directory *directory.Store
	Catalog   *i18n.Catalog
	Group     Grouper
}

func (s *Store) Notices(ctx context.Context, scheduleID string) ([]Notice, error) {
	rows, err := s.Pool.Query(ctx, "SELECT id, provider, address, at_time, days FROM oncall_notices WHERE schedule_id = $1 ORDER BY id", scheduleID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Notice])
}

func (s *Store) audited(ctx context.Context, actorID, action, id, sql string, args ...any) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrNotFound
		}
		return directory.Audit(ctx, tx, actorID, action, "schedule", id)
	}))
}

func (s *Store) Add(ctx context.Context, actorID, scheduleID, provider, address, at string, days []int16) error {
	return s.audited(ctx, actorID, "notice", scheduleID,
		"INSERT INTO oncall_notices (schedule_id, provider, address, at_time, days) VALUES ($1,$2,$3,$4,$5)",
		scheduleID, provider, address, at, days)
}

func (s *Store) Delete(ctx context.Context, actorID, scheduleID, id string) error {
	return s.audited(ctx, actorID, "notice", scheduleID,
		"DELETE FROM oncall_notices WHERE id = $1 AND schedule_id = $2", id, scheduleID)
}

func (s *Store) SetSlackGroup(ctx context.Context, actorID, scheduleID, group string) error {
	return s.audited(ctx, actorID, "slack_group", scheduleID,
		"UPDATE schedules SET slack_group = $2, slack_members = '' WHERE id = $1", scheduleID, group)
}

// onCall returns the ids, sorted, and the names of who is on call.
func (s *Store) onCall(ctx context.Context, sc directory.Schedule, now time.Time) ([]string, []string, error) {
	ids, err := s.Directory.OnCall(ctx, sc.ID, now)
	if err != nil {
		return nil, nil, err
	}
	members, err := s.Directory.ActiveMembers(ctx, sc.TeamID)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, id := range ids {
		names = append(names, members[id])
	}
	ids = slices.Clone(ids)
	slices.Sort(ids)
	slices.Sort(names)
	return ids, names, nil
}

// due reports whether a timed notice should go out now.
func due(n Notice, lastDay *time.Time, local time.Time) bool {
	today := local.Format(time.DateOnly)
	return slices.Contains(n.Days, int16(local.Weekday())) && local.Format("15:04") >= n.At &&
		(lastDay == nil || lastDay.Format(time.DateOnly) != today)
}

// Run queues the notices that are due and updates the Slack groups. A failure
// in one schedule does not hold back the others.
func (s *Store) Run(ctx context.Context, now time.Time, lang string) error {
	list, err := s.Directory.Schedules(ctx, "")
	if err != nil {
		return err
	}
	var failed []error
	for _, sc := range list {
		if err := s.run(ctx, sc, now, lang); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(failed...)
}

func (s *Store) run(ctx context.Context, sc directory.Schedule, now time.Time, lang string) error {
	notices, err := s.Notices(ctx, sc.ID)
	if err != nil || (len(notices) == 0 && sc.SlackGroup == "") {
		return err
	}
	loc, err := time.LoadLocation(sc.Timezone)
	if err != nil {
		return err
	}
	ids, names, err := s.onCall(ctx, sc, now)
	if err != nil {
		return err
	}
	who := strings.Join(ids, ",")
	key, people := "msg.oncall", strings.Join(names, ", ")
	if len(names) == 0 {
		key = "msg.oncall_nobody"
	}
	text := strings.NewReplacer("{schedule}", sc.Name, "{team}", sc.TeamName, "{people}", people).Replace(s.Catalog.T(lang, key))
	for _, n := range notices {
		if err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
			var lastUsers *string
			var lastDay *time.Time
			err := tx.QueryRow(ctx, "SELECT last_users, last_day FROM oncall_notices WHERE id = $1 FOR UPDATE SKIP LOCKED", n.ID).
				Scan(&lastUsers, &lastDay)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			send := false
			if n.At == "" {
				// The first look only remembers; nothing has changed yet.
				send = lastUsers != nil && *lastUsers != who
			} else {
				send = due(n, lastDay, now.In(loc))
			}
			day := lastDay
			if send && n.At != "" {
				local := now.In(loc)
				day = &local
			}
			if _, err := tx.Exec(ctx, "UPDATE oncall_notices SET last_users = $2, last_day = $3 WHERE id = $1", n.ID, who, day); err != nil {
				return err
			}
			if !send {
				return nil
			}
			_, err = tx.Exec(ctx, `INSERT INTO notifications (kind, provider, address, lang, run_at, body)
				VALUES ('oncall', $1, $2, $3, $4, $5)`, n.Provider, n.Address, lang, now, text)
			return err
		}); err != nil {
			return err
		}
	}
	return s.syncGroup(ctx, sc, ids)
}

// syncGroup tells Slack only when the members change. Slack refuses an empty
// group, so nobody with a Slack contact leaves it as it was.
func (s *Store) syncGroup(ctx context.Context, sc directory.Schedule, ids []string) error {
	if sc.SlackGroup == "" || s.Group == nil {
		return nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT DISTINCT address FROM contact_methods WHERE kind = 'slack'
		AND verified_at IS NOT NULL AND user_id::text = ANY($1) ORDER BY 1`, ids)
	if err != nil {
		return err
	}
	members, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(members) == 0 {
		return err
	}
	want := strings.Join(members, ",")
	var have string
	if err := s.Pool.QueryRow(ctx, "SELECT slack_members FROM schedules WHERE id = $1", sc.ID).Scan(&have); err != nil || have == want {
		return err
	}
	if err := s.Group(ctx, sc.SlackGroup, members); err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, "UPDATE schedules SET slack_members = $2 WHERE id = $1", sc.ID, want)
	return err
}
