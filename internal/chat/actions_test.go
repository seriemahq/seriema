package chat

import (
	"context"
	"testing"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/i18n"
)

func TestOnlyTheRightPersonMayAct(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	q := func(sql string, args ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return
	}
	user := func(name, role, chatID string) string {
		id := q(`INSERT INTO users (name, email, password_hash, role, language, timezone)
			VALUES ($1, $1 || '@x.test', 'x', $2, 'en', 'UTC')`, name, role)
		q(`INSERT INTO contact_methods (user_id, kind, address, verified_at) VALUES ($1, 'telegram', $2, now())`, id, chatID)
		return id
	}
	user("ana", "admin", "111")
	user("bob", "member", "222")
	team := q("INSERT INTO teams (name) VALUES ('t')")
	service := q("INSERT INTO services (team_id, name) VALUES ($1, 's')", team)
	alertID := q(`INSERT INTO alerts (service_id, dedup_key, title, labels, annotations, priority)
		VALUES ($1, 'k', 'x', '{}', '{}', 1)`, service)
	notificationID := q(`INSERT INTO notifications (alert_id, kind, provider, lang, run_at, status, external_ref)
		VALUES ($1, 'alert', 'telegram', 'en', now(), 'sent', '-42/7')`, alertID)
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	a := &Actions{Pool: pool, Alerts: alert.NewStore(pool), Catalog: cat}
	press := func(user, ref, action string) string {
		return a.Do(ctx, Press{Provider: "telegram", User: user, Ref: ref, ID: notificationID, Action: action})
	}
	for _, c := range []struct{ name, user, ref, action, want string }{
		{"stranger", "999", "-42/7", "ack", "msg.reply.unknown"},
		{"outsider", "222", "-42/7", "ack", "msg.reply.forbidden"},
		{"wrong message", "111", "-42/8", "ack", "msg.reply.failed"},
		{"ack", "111", "-42/7", "ack", "msg.reply.acked"},
		{"again", "111", "-42/7", "ack", "msg.reply.conflict"},
	} {
		if got := press(c.user, c.ref, c.action); got != cat.T("en", c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}
