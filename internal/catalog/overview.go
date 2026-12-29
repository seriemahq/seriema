package catalog

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Missing names one thing that keeps a setup step from being done.
type Missing struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SetupStep is one thing an administrator has to configure. Missing is empty
// when there is nothing to point at, such as when no team exists yet.
type SetupStep struct {
	Key      string    `json:"key"`
	Done     bool      `json:"done"`
	Optional bool      `json:"optional"`
	Missing  []Missing `json:"missing"`
}

// Overview says what is configured and what is not.
func (s *Store) Overview(ctx context.Context) ([]SetupStep, error) {
	steps := []struct {
		key      string
		optional bool
		exists   string // what has to be there at all
		missing  string // id and name of what is still incomplete
	}{
		{key: "publicUrl", exists: "SELECT 1 FROM settings WHERE public_url <> ''"},
		{key: "providers", exists: "SELECT 1 FROM providers WHERE enabled"},
		{key: "people", exists: "SELECT 1 FROM users WHERE active OFFSET 1"},
		{key: "teams", exists: "SELECT 1 FROM teams"},
		{key: "members", exists: "SELECT 1 FROM teams", missing: `SELECT t.id, t.name FROM teams t
			WHERE NOT EXISTS (SELECT 1 FROM team_members m JOIN users u ON u.id = m.user_id WHERE m.team_id = t.id AND u.active)`},
		{key: "schedules", exists: "SELECT 1 FROM teams", missing: `SELECT t.id, t.name FROM teams t
			WHERE NOT EXISTS (SELECT 1 FROM schedules c WHERE c.team_id = t.id)`},
		{key: "services", exists: "SELECT 1 FROM services"},
		{key: "keys", exists: "SELECT 1 FROM api_keys WHERE revoked_at IS NULL"},
		// Optional: without a policy, whoever is on call is still notified.
		{key: "policies", optional: true, exists: "SELECT 1 FROM services", missing: `SELECT id, name FROM services WHERE policy_id IS NULL`},
		{key: "contacts", exists: "SELECT 1 FROM users WHERE active", missing: `SELECT u.id, u.name FROM users u WHERE u.active AND NOT EXISTS
			(SELECT 1 FROM notification_rules r JOIN contact_methods c ON c.id = r.contact_id
			 WHERE c.user_id = u.id AND c.verified_at IS NOT NULL)`},
	}
	out := make([]SetupStep, 0, len(steps))
	for _, q := range steps {
		step := SetupStep{Key: q.key, Optional: q.optional, Missing: []Missing{}}
		if err := s.pool.QueryRow(ctx, "SELECT EXISTS ("+q.exists+")").Scan(&step.Done); err != nil {
			return nil, err
		}
		if q.missing != "" {
			rows, err := s.pool.Query(ctx, q.missing+" ORDER BY 2 LIMIT 100")
			if err != nil {
				return nil, err
			}
			if step.Missing, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Missing]); err != nil {
				return nil, err
			}
			step.Done = step.Done && len(step.Missing) == 0
		}
		out = append(out, step)
	}
	return out, nil
}
