package directory

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/schedule"
)

type Team struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Member struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

func scanTeam(row pgx.Row) (Team, error) {
	var t Team
	err := row.Scan(&t.ID, &t.Name, &t.Description)
	return t, translate(err)
}

func (s *Store) CreateTeam(ctx context.Context, actorID string, name, description string) (Team, error) {
	var t Team
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		t, err = scanTeam(tx.QueryRow(ctx,
			"INSERT INTO teams (name, description) VALUES ($1,$2) RETURNING id, name, description", name, description))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "team", t.ID)
	})
	return t, err
}

func (s *Store) Teams(ctx context.Context) ([]Team, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, description FROM teams ORDER BY lower(name)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Team, error) { return scanTeam(r) })
}

func (s *Store) Team(ctx context.Context, id string) (Team, error) {
	return scanTeam(s.pool.QueryRow(ctx, "SELECT id, name, description FROM teams WHERE id = $1", id))
}

func (s *Store) UpdateTeam(ctx context.Context, actorID, id string, name, description string) (Team, error) {
	var t Team
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		t, err = scanTeam(tx.QueryRow(ctx,
			"UPDATE teams SET name = $2, description = $3 WHERE id = $1 RETURNING id, name, description",
			id, name, description))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "update", "team", id)
	})
	return t, err
}

// exec runs one team statement and records it; no affected row means not found.
func (s *Store) exec(ctx context.Context, actorID, teamID string, action, sql string, args ...any) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, action, "team", teamID)
	})
}

func (s *Store) DeleteTeam(ctx context.Context, actorID, id string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		var open bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM alerts a JOIN services s ON s.id = a.service_id
			WHERE s.team_id = $1 AND a.status <> 'closed')`, id).Scan(&open); err != nil {
			return err
		}
		if open {
			return ErrHasOpenAlerts
		}
		// Shared services outlive the team whose policy they used.
		if _, err := tx.Exec(ctx, `UPDATE services SET policy_id = NULL WHERE team_id IS NULL
			AND policy_id IN (SELECT id FROM escalation_policies WHERE team_id = $1)`, id); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "DELETE FROM teams WHERE id = $1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "delete", "team", id)
	})
}

func (s *Store) Members(ctx context.Context, teamID string) ([]Member, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id, u.name, u.email, m.role FROM team_members m
		JOIN users u ON u.id = m.user_id WHERE m.team_id = $1 ORDER BY lower(u.name), u.id`, teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
}

func (s *Store) SetMember(ctx context.Context, actorID, teamID, userID string, role string) error {
	return s.exec(ctx, actorID, teamID, "set_member", `INSERT INTO team_members (team_id, user_id, role)
		VALUES ($1,$2,$3) ON CONFLICT (team_id, user_id) DO UPDATE SET role = excluded.role`, teamID, userID, role)
}

// Rotation names one layer of a schedule.
type Rotation struct {
	ScheduleID string `json:"scheduleId"`
	Layer      int    `json:"layer"`
}

// SetMembers adds or updates several people and puts them at the end of the
// chosen rotations. One failure changes nothing.
func (s *Store) SetMembers(ctx context.Context, actorID, teamID string, members []Member, rotations []Rotation) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		for _, m := range members {
			if _, err := tx.Exec(ctx, `INSERT INTO team_members (team_id, user_id, role) VALUES ($1,$2,$3)
				ON CONFLICT (team_id, user_id) DO UPDATE SET role = excluded.role`, teamID, m.UserID, m.Role); err != nil {
				return err
			}
			if err := audit(ctx, tx, actorID, "set_member", "team", teamID); err != nil {
				return err
			}
		}
		ids := make([]string, len(members))
		for i, m := range members {
			ids[i] = m.UserID
		}
		for _, r := range rotations {
			if err := joinRotation(ctx, tx, actorID, teamID, r, ids); err != nil {
				return err
			}
		}
		return nil
	})
}

func joinRotation(ctx context.Context, tx pgx.Tx, actorID, teamID string, r Rotation, ids []string) error {
	var zone string
	var layers []schedule.Layer
	if err := tx.QueryRow(ctx, "SELECT timezone, layers FROM schedules WHERE id = $1 AND team_id = $2 FOR UPDATE",
		r.ScheduleID, teamID).Scan(&zone, &layers); err != nil {
		return err
	}
	if r.Layer < 0 || r.Layer >= len(layers) {
		return ErrNotFound
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return err
	}
	layers[r.Layer] = layers[r.Layer].Join(ids, time.Now(), loc)
	if _, err := tx.Exec(ctx, "UPDATE schedules SET layers = $2 WHERE id = $1", r.ScheduleID, layers); err != nil {
		return err
	}
	return audit(ctx, tx, actorID, "update", "schedule", r.ScheduleID)
}

func (s *Store) RemoveMember(ctx context.Context, actorID, teamID, userID string) error {
	return s.exec(ctx, actorID, teamID, "remove_member",
		"DELETE FROM team_members WHERE team_id = $1 AND user_id = $2", teamID, userID)
}

func (s *Store) IsManager(ctx context.Context, teamID, userID string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM team_members
		WHERE team_id = $1 AND user_id = $2 AND role = 'manager')`, teamID, userID).Scan(&ok)
	return ok, err
}

func (s *Store) IsMember(ctx context.Context, teamID, userID string) (bool, error) {
	var ok bool
	// An empty team stands for a service of all teams: any membership counts.
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM team_members WHERE ($1 = '' OR team_id::text = $1) AND user_id = $2)",
		teamID, userID).Scan(&ok)
	return ok, err
}
