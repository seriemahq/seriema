package directory

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
	Active   bool   `json:"active"`
	// Teams holds team names; only the user list fills it.
	Teams []string `json:"teams,omitempty"`
}

type NewUser struct {
	Name, Email, PasswordHash, Role, Language, Timezone string
}

type UserPatch struct {
	Name, Role, Language, Timezone *string
	Active                         *bool
}

const userColumns = "id, name, email, role, language, timezone, active"

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Language, &u.Timezone, &u.Active)
	return u, translate(err)
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n)
	return n, err
}

func insertUser(ctx context.Context, tx pgx.Tx, n NewUser) (User, error) {
	return scanUser(tx.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+userColumns,
		n.Name, n.Email, n.PasswordHash, n.Role, n.Language, n.Timezone))
}

func (s *Store) CreateFirstAdmin(ctx context.Context, n NewUser) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE users IN EXCLUSIVE MODE"); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return ErrConflict
		}
		n.Role = "admin"
		var err error
		if u, err = insertUser(ctx, tx, n); err != nil {
			return err
		}
		return audit(ctx, tx, u.ID, "create", "user", u.ID)
	})
	return u, err
}

func (s *Store) CreateUser(ctx context.Context, actorID string, n NewUser) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		if u, err = insertUser(ctx, tx, n); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "user", u.ID)
	})
	return u, err
}

func (s *Store) User(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id))
}

func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+userColumns+`,
		ARRAY(SELECT t.name FROM team_members m JOIN teams t ON t.id = m.team_id
			WHERE m.user_id = users.id ORDER BY lower(t.name))
		FROM users ORDER BY lower(name), id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (User, error) {
		var u User
		err := r.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Language, &u.Timezone, &u.Active, &u.Teams)
		return u, err
	})
}

func (s *Store) Credentials(ctx context.Context, email string) (id string, hash string, active bool, err error) {
	err = s.pool.QueryRow(ctx, "SELECT id, password_hash, active FROM users WHERE lower(email) = lower($1)", email).
		Scan(&id, &hash, &active)
	return id, hash, active, translate(err)
}

func (s *Store) PasswordHash(ctx context.Context, id string) (string, error) {
	var hash string
	err := s.pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = $1", id).Scan(&hash)
	return hash, translate(err)
}

func (s *Store) SetPassword(ctx context.Context, actorID, id string, hash string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", id, hash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "set_password", "user", id)
	})
}

func (s *Store) UpdateUser(ctx context.Context, actorID, id string, p UserPatch) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		// Locking every active admin serializes concurrent demotions.
		rows, err := tx.Query(ctx, "SELECT id FROM users WHERE role = 'admin' AND active FOR UPDATE")
		if err != nil {
			return err
		}
		admins, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		u, err = scanUser(tx.QueryRow(ctx, `UPDATE users SET
			name = coalesce($2, name), role = coalesce($3, role), language = coalesce($4, language),
			timezone = coalesce($5, timezone), active = coalesce($6, active)
			WHERE id = $1 RETURNING `+userColumns, id, p.Name, p.Role, p.Language, p.Timezone, p.Active))
		if err != nil {
			return err
		}
		if len(admins) == 1 && admins[0] == id && (u.Role != "admin" || !u.Active) {
			return ErrLastAdmin
		}
		return audit(ctx, tx, actorID, "update", "user", id)
	})
	if err != nil {
		return User{}, err
	}
	return u, nil
}
