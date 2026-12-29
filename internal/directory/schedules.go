package directory

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/schedule"
)

type Schedule struct {
	ID       string           `json:"id"`
	TeamID   string           `json:"teamId"`
	TeamName string           `json:"teamName"`
	Name     string           `json:"name"`
	Timezone string           `json:"timezone"`
	Layers   []schedule.Layer `json:"layers"`
	// Temporaries are loaded with the schedule, so that every reader sees them.
	Temporaries []Temporary `json:"temporaries"`
	SlackGroup  string      `json:"slackGroup"`
}

type Override struct {
	ID             string    `json:"id"`
	ScheduleID     string    `json:"scheduleId"`
	Kind           string    `json:"kind"`
	UserID         string    `json:"userId"`
	ReplacedUserID *string   `json:"replacedUserId"`
	StartsAt       time.Time `json:"startsAt"`
	EndsAt         time.Time `json:"endsAt"`
	CreatedBy      *string   `json:"createdBy"`
}

// Engine builds the pure schedule, leaving out people who are not in active.
func (s Schedule) Engine(active map[string]string) (schedule.Schedule, error) {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return schedule.Schedule{}, err
	}
	layers := make([]schedule.Layer, len(s.Layers))
	for i, l := range s.Layers {
		l.Participants = slices.DeleteFunc(slices.Clone(l.Participants),
			func(id string) bool { _, ok := active[id]; return !ok })
		layers[i] = l
	}
	temps := make([]schedule.Temporary, len(s.Temporaries))
	for i, t := range s.Temporaries {
		shifts := slices.DeleteFunc(slices.Clone(t.Shifts),
			func(a schedule.Assignment) bool { _, ok := active[a.UserID]; return !ok })
		temps[i] = schedule.Temporary{Start: t.StartsAt, End: t.EndsAt, Shifts: shifts}
	}
	return schedule.Schedule{Location: loc, Layers: layers, Temporaries: temps}, nil
}

// EngineOverrides drops overrides that point at someone who can no longer serve.
func EngineOverrides(list []Override, active map[string]string) []schedule.Override {
	var out []schedule.Override
	for _, o := range list {
		if _, ok := active[o.UserID]; !ok && o.Kind != schedule.Remove {
			continue
		}
		e := schedule.Override{Kind: o.Kind, UserID: o.UserID, Start: o.StartsAt, End: o.EndsAt}
		if o.ReplacedUserID != nil {
			e.ReplacedID = *o.ReplacedUserID
		}
		out = append(out, e)
	}
	return out
}

const scheduleSelect = `SELECT s.id, s.team_id, t.name, s.name, s.timezone, s.layers,
	(SELECT coalesce(jsonb_agg(jsonb_build_object('id', p.id, 'startsAt', p.starts_at, 'endsAt', p.ends_at, 'shifts', p.shifts)
		ORDER BY p.starts_at), '[]') FROM temporaries p WHERE p.schedule_id = s.id AND p.ends_at > now() - interval '62 days'),
	s.slack_group
	FROM schedules s JOIN teams t ON t.id = s.team_id`

func scanSchedule(row pgx.Row) (Schedule, error) {
	var s Schedule
	err := row.Scan(&s.ID, &s.TeamID, &s.TeamName, &s.Name, &s.Timezone, &s.Layers, &s.Temporaries, &s.SlackGroup)
	return s, translate(err)
}

func (st *Store) Schedule(ctx context.Context, id string) (Schedule, error) {
	return scanSchedule(st.pool.QueryRow(ctx, scheduleSelect+" WHERE s.id = $1", id))
}

// Schedules lists a team's schedules, or all of them when teamID is empty.
func (st *Store) Schedules(ctx context.Context, teamID string) ([]Schedule, error) {
	rows, err := st.pool.Query(ctx, scheduleSelect+
		" WHERE $1 = '' OR s.team_id = NULLIF($1, '')::uuid ORDER BY lower(t.name), lower(s.name)", teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Schedule, error) { return scanSchedule(r) })
}

// SaveSchedule inserts when ID is 0 and updates otherwise.
func (st *Store) SaveSchedule(ctx context.Context, actorID string, s Schedule) (Schedule, error) {
	action := "update"
	err := st.write(ctx, func(tx pgx.Tx) error {
		var err error
		if s.ID == "" {
			action = "create"
			err = tx.QueryRow(ctx, "INSERT INTO schedules (team_id, name, timezone, layers) VALUES ($1,$2,$3,$4) RETURNING id",
				s.TeamID, s.Name, s.Timezone, s.Layers).Scan(&s.ID)
		} else {
			err = tx.QueryRow(ctx, "UPDATE schedules SET name = $2, timezone = $3, layers = $4 WHERE id = $1 RETURNING id",
				s.ID, s.Name, s.Timezone, s.Layers).Scan(&s.ID)
		}
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, action, "schedule", s.ID)
	})
	if err != nil {
		return Schedule{}, err
	}
	return st.Schedule(ctx, s.ID)
}

func (st *Store) remove(ctx context.Context, actorID, id string, target, sql string) error {
	return st.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "delete", target, id)
	})
}

func (st *Store) DeleteSchedule(ctx context.Context, actorID, id string) error {
	return st.remove(ctx, actorID, id, "schedule", "DELETE FROM schedules WHERE id = $1")
}

const overrideColumns = "id, schedule_id, kind, user_id, replaced_user_id, starts_at, ends_at, created_by"

// Overrides returns those that touch [from, to), oldest first.
func (st *Store) Overrides(ctx context.Context, scheduleID string, from, to time.Time) ([]Override, error) {
	rows, err := st.pool.Query(ctx, "SELECT "+overrideColumns+
		" FROM overrides WHERE schedule_id = $1 AND ends_at > $2 AND starts_at < $3 ORDER BY id", scheduleID, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Override])
}

func (st *Store) Override(ctx context.Context, id string) (Override, error) {
	rows, _ := st.pool.Query(ctx, "SELECT "+overrideColumns+" FROM overrides WHERE id = $1", id)
	o, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Override])
	return o, translate(err)
}

func (st *Store) CreateOverride(ctx context.Context, actorID string, o Override) (Override, error) {
	err := st.write(ctx, func(tx pgx.Tx) error {
		if err := limits.Room(ctx, tx, "overridesPerSchedule",
			"SELECT count(*) FROM overrides WHERE schedule_id = $1 AND ends_at > now()", o.ScheduleID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO overrides
			(schedule_id, kind, user_id, replaced_user_id, starts_at, ends_at, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			o.ScheduleID, o.Kind, o.UserID, o.ReplacedUserID, o.StartsAt, o.EndsAt, actorID).Scan(&o.ID); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "override", o.ID)
	})
	o.CreatedBy = &actorID
	return o, err
}

func (st *Store) DeleteOverride(ctx context.Context, actorID, id string) error {
	return st.remove(ctx, actorID, id, "override", "DELETE FROM overrides WHERE id = $1")
}

// ActiveMembers maps the ids of a team's active members to their names.
func (st *Store) ActiveMembers(ctx context.Context, teamID string) (map[string]string, error) {
	rows, err := st.pool.Query(ctx, `SELECT u.id, u.name FROM team_members m JOIN users u ON u.id = m.user_id
		WHERE m.team_id = $1 AND u.active`, teamID)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var id string
	var name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error { out[id] = name; return nil })
	return out, err
}

// SetFeedToken stores the hash of a person's calendar token; nil revokes it.
func (st *Store) SetFeedToken(ctx context.Context, userID string, hash []byte) error {
	_, err := st.pool.Exec(ctx, "UPDATE users SET ical_token_hash = $2 WHERE id = $1", userID, hash)
	return err
}

func (st *Store) UserByFeedToken(ctx context.Context, hash []byte) (User, error) {
	return scanUser(st.pool.QueryRow(ctx,
		"SELECT "+userColumns+" FROM users WHERE ical_token_hash = $1 AND active", hash))
}
