package directory

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Register creates an account that nobody else is creating: one that signs
// itself up through a provider, or one made on the command line.
func (s *Store) Register(ctx context.Context, n NewUser) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		if u, err = insertUser(ctx, tx, n); err != nil {
			return err
		}
		return audit(ctx, tx, u.ID, "create", "user", u.ID)
	})
	return u, err
}

// Linked returns the user that this provider account belongs to.
func (s *Store) Linked(ctx context.Context, provider, subject string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+
		" FROM users WHERE id = (SELECT user_id FROM identities WHERE provider = $1 AND subject = $2)", provider, subject))
}

func (s *Store) Link(ctx context.Context, userID, provider, subject string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO identities (provider, subject, user_id) VALUES ($1,$2,$3)
		ON CONFLICT (provider, subject) DO UPDATE SET user_id = $3`, provider, subject, userID)
	return translate(err)
}
