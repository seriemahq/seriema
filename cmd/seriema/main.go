package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/api"
	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/config"
	"github.com/seriemahq/seriema/internal/db"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/settings"
	"github.com/seriemahq/seriema/web"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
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
	handler := api.New(api.Deps{
		Settings: cfgStore, Services: catalog.NewStore(pool),
		Alerts: alert.NewStore(pool), IngestLimiter: auth.NewLimiter(600, time.Minute),
		Store: directory.NewStore(pool), Sessions: auth.NewSessions(pool, 7*24*time.Hour),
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
