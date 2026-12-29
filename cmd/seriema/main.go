package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/seriemahq/seriema/internal/config"
)

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	srv := &http.Server{Addr: cfg.Addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("seriema listening on %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
