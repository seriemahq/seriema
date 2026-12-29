package main

import (
	"cmp"
	"context"
	"github.com/seriemahq/seriema/internal/ack"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/dispatch"
	"github.com/seriemahq/seriema/internal/escalation"
	"github.com/seriemahq/seriema/internal/outbox"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/api"
	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/chat"
	"github.com/seriemahq/seriema/internal/config"
	"github.com/seriemahq/seriema/internal/db"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/handover"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/metrics"
	"github.com/seriemahq/seriema/internal/organize"
	"github.com/seriemahq/seriema/internal/settings"
	"github.com/seriemahq/seriema/web"
)

// version is set when a release is built.
var version = "dev"

func main() {
	if err := command(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx := context.Background()
	// The database may still be starting, as after installing both together.
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	for wait := 0; err != nil && wait < 30; wait++ {
		log.Printf("waiting for the database: %v", err)
		time.Sleep(2 * time.Second)
		pool, err = db.Open(ctx, cfg.DatabaseURL)
	}
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	cat, err := i18n.New()
	if err != nil {
		return err
	}
	cfgStore, err := settings.NewStore(pool, cfg.SecretKey)
	if err != nil {
		return err
	}
	contacts, queue := contact.NewStore(pool), outbox.NewStore(pool)
	dir := directory.NewStore(pool)
	alerts := alert.NewStore(pool)
	policies := escalation.NewStore(pool, contacts, queue, dir)
	links := ack.New(cfg.SecretKey)
	sender := &dispatch.Dispatcher{Queue: queue, Settings: cfgStore, Alerts: alerts, Links: links,
		Catalog: cat, DefaultLanguage: cfg.DefaultLanguage}
	actions := &chat.Actions{Pool: pool, Alerts: alerts, Catalog: cat}
	go chat.Lead(ctx, pool, func(ctx context.Context) {
		chat.Supervise(ctx, 10*time.Second, cfgStore.Listeners, func(ctx context.Context, l settings.Listener) {
			switch l.Kind {
			case "telegram":
				_ = chat.Telegram(ctx, chat.TelegramBot(l.Token), actions.Do)
			case "slack":
				_ = chat.Slack(ctx, l.AppToken, actions.Do)
			}
		})
	})
	go work(ctx, policies, sender, cfgStore, cfg.DefaultLanguage)
	go tend(ctx, alerts, cfgStore, cat, cfg.DefaultLanguage)
	if cfg.MetricsAddr != "" {
		go func() {
			m := &http.Server{Addr: cfg.MetricsAddr, Handler: metrics.Handler(pool), ReadHeaderTimeout: 10 * time.Second}
			log.Printf("metrics on %s", cfg.MetricsAddr)
			log.Print(m.ListenAndServe())
		}()
	}
	over := &handover.Store{Pool: pool, Directory: dir, Catalog: cat, Group: cfgStore.SlackGroup}
	go func() {
		for now := range time.Tick(30 * time.Second) {
			g, err := cfgStore.General(ctx)
			if err == nil {
				err = over.Run(ctx, now, cmp.Or(g.Language, cfg.DefaultLanguage))
			}
			if err != nil {
				log.Printf("handover: %v", err)
			}
		}
	}()
	handler := api.New(api.Deps{
		Version: version, Handover: over, Organize: organize.NewStore(pool),
		Contacts: contacts, Queue: queue, Policies: policies, Links: links, Dispatch: sender,
		CodeLimiter: auth.NewLimiter(5, 10*time.Minute), Actions: actions,
		Settings: cfgStore, Services: catalog.NewStore(pool),
		Alerts: alerts, IngestLimiter: auth.NewLimiter(600, time.Minute),
		Store: dir, Sessions: auth.NewSessions(pool, 7*24*time.Hour),
		Limiter: auth.NewLimiter(10, time.Minute), Catalog: cat,
		DefaultLanguage: cfg.DefaultLanguage, SecureCookies: cfg.SecureCookies,
	})
	root := http.NewServeMux()
	root.Handle("/api/", handler)
	root.Handle("/ical/", handler)
	root.Handle("/healthz", handler)
	root.Handle("/", web.Handler(web.Dist()))
	srv := &http.Server{Addr: cfg.Addr, Handler: root, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("seriema listening on %s", cfg.Addr)
	return srv.ListenAndServe()
}

// work advances escalations and drains the queue every few seconds.
func work(ctx context.Context, p *escalation.Store, d *dispatch.Dispatcher, s *settings.Store, fallback string) {
	for range time.Tick(3 * time.Second) {
		g, err := s.General(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
			continue
		}
		for {
			did, err := p.Tick(ctx, time.Now(), cmp.Or(g.Language, fallback))
			if err != nil {
				log.Printf("escalation: %v", err)
			}
			if err != nil || !did {
				break
			}
		}
		if err := d.Run(ctx, time.Now()); err != nil {
			log.Printf("dispatch: %v", err)
		}
	}
}

// tend watches the heartbeats and, once an hour, closes and forgets old alerts.
func tend(ctx context.Context, alerts *alert.Store, s *settings.Store, cat *i18n.Catalog, fallback string) {
	var cleaned time.Time
	for now := range time.Tick(10 * time.Second) {
		g, err := s.General(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
			continue
		}
		title := func(name string) string {
			return strings.ReplaceAll(cat.T(cmp.Or(g.Language, fallback), "msg.heartbeat"), "{name}", name)
		}
		for {
			found, err := alerts.Silent(ctx, now, title)
			if err != nil {
				log.Printf("heartbeats: %v", err)
			}
			if err != nil || !found {
				break
			}
		}
		if now.Sub(cleaned) >= time.Hour {
			if err := alerts.Housekeeping(ctx, now, g.AutoCloseDays, g.CleanupDays); err != nil {
				log.Printf("housekeeping: %v", err)
			} else {
				cleaned = now
			}
		}
	}
}
