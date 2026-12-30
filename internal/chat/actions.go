// Package chat receives button presses from Telegram and Slack.
package chat

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
)

type Press struct{ Provider, User, Ref, ID, Action string }

type Actions struct {
	Pool    *pgxpool.Pool
	Alerts  *alert.Store
	Catalog *i18n.Catalog
}

// Do applies a press and returns what to tell the person who pressed.
func (a *Actions) Do(ctx context.Context, p Press) string {
	var alertID, teamID, lang string
	// The id must belong to this very message: the callback data is not trusted alone.
	err := a.Pool.QueryRow(ctx, `SELECT al.id, coalesce(s.team_id::text, ''), n.lang FROM notifications n
		JOIN alerts al ON al.id = n.alert_id JOIN services s ON s.id = al.service_id
		WHERE n.id::text = $1 AND n.provider = $2 AND n.external_ref = $3`, p.ID, p.Provider, p.Ref).
		Scan(&alertID, &teamID, &lang)
	reply := func(key string) string { return a.Catalog.T(lang, "msg.reply."+key) }
	to := map[string]string{"ack": "acked", "close": "closed"}[p.Action]
	if err != nil || to == "" {
		return reply("failed")
	}
	rows, err := a.Pool.Query(ctx, `SELECT u.id, u.language, u.role = 'admin'
		OR EXISTS (SELECT 1 FROM team_members m WHERE ($3 = '' OR m.team_id::text = $3) AND m.user_id = u.id)
		OR EXISTS (SELECT 1 FROM notifications n WHERE n.alert_id = $4 AND n.user_id = u.id)
		FROM contact_methods c JOIN users u ON u.id = c.user_id
		WHERE c.kind = $1 AND c.address = $2 AND c.verified_at IS NOT NULL AND u.active`, p.Provider, p.User, teamID, alertID)
	if err != nil {
		return reply("failed")
	}
	type person struct {
		ID, Lang string
		Allowed  bool
	}
	people, err := pgx.CollectRows(rows, pgx.RowToStructByPos[person])
	if err != nil {
		return reply("failed")
	}
	// Two accounts claiming one chat identity cannot be told apart.
	if len(people) != 1 {
		return reply("unknown")
	}
	lang = people[0].Lang
	if !people[0].Allowed {
		return reply("forbidden")
	}
	switch err := a.Alerts.Move(ctx, people[0].ID, alertID, to); {
	case errors.Is(err, directory.ErrConflict):
		return reply("conflict")
	case err != nil:
		return reply("failed")
	}
	return reply(to)
}
