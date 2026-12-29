package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/seriemahq/seriema/internal/ack"
	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/notify"
	"github.com/seriemahq/seriema/internal/outbox"
	"github.com/seriemahq/seriema/internal/settings"
)

func TestSendsWithALinkAndNoDetails(t *testing.T) {
	var got map[string]string
	hook := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer hook.Close()
	ctx, pool := context.Background(), dbtest.New(t)
	q := func(sql string, args ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return
	}
	ana := q(`INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'en', 'UTC')`)
	team := q("INSERT INTO teams (name) VALUES ('Platform')")
	service := q("INSERT INTO services (team_id, name) VALUES ($1, 'payments')", team)
	cfg, _ := settings.NewStore(pool, bytes.Repeat([]byte{7}, 32))
	if err := cfg.SaveProvider(ctx, ana, "webhook", true, notify.Config{URL: hook.URL}, "k"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveGeneral(ctx, ana, settings.General{Organization: "x", Timezone: "UTC", PublicURL: "https://s.example"}); err != nil {
		t.Fatal(err)
	}
	alerts, queue := alert.NewStore(pool), outbox.NewStore(pool)
	id, _ := alerts.Create(ctx, ana, service, "Disk full", "password=hunter2", 1, nil)
	cat, _ := i18n.New()
	d := &Dispatcher{Queue: queue, Settings: cfg, Alerts: alerts, Links: ack.New(bytes.Repeat([]byte{7}, 32)), Catalog: cat, DefaultLanguage: "en"}
	now := time.Now()
	_ = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return queue.Enqueue(ctx, tx, outbox.Item{AlertID: id, UserID: ana, Kind: "alert", Provider: "webhook", Lang: "en", RunAt: now})
	})
	if err := d.Run(ctx, now); err != nil {
		t.Fatal(err)
	}
	all := got["subject"] + got["text"]
	if !strings.Contains(all, "Disk full") || !strings.Contains(all, "https://s.example/a/") || strings.Contains(all, "hunter2") {
		t.Fatalf("message = %q", all)
	}
}

func TestButtonsFollowTheState(t *testing.T) {
	cat, _ := i18n.New()
	d := &Dispatcher{Catalog: cat}
	for status, want := range map[string]int{"open": 2, "acked": 1, "closed": 0} {
		if got := d.buttons("pt-BR", "n", status); len(got) != want {
			t.Errorf("%s: %d buttons", status, len(got))
		}
	}
}
