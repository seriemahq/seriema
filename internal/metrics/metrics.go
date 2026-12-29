// Package metrics exposes counts for Prometheus, on a port of their own so that
// they are never reachable from where the interface is.
package metrics

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Each query yields the labels, already written, and the count.
var gauges = []struct {
	name, help, sql string
}{
	{"seriema_alerts", "Alerts by status.",
		`SELECT 'status="' || status || '"', count(*) FROM alerts GROUP BY 1`},
	{"seriema_notifications", "Messages by channel and outcome.",
		`SELECT 'provider="' || provider || '",status="' || status || '"', count(*) FROM notifications GROUP BY 1`},
	{"seriema_notifications_overdue", "Messages waiting for more than five minutes.",
		`SELECT '', count(*) FROM notifications WHERE status = 'pending' AND run_at < now() - interval '5 minutes'`},
	{"seriema_heartbeats", "Heartbeats by state.",
		`SELECT CASE WHEN down THEN 'state="down"' WHEN last_ping_at IS NULL THEN 'state="waiting"'
			ELSE 'state="up"' END, count(*) FROM heartbeats GROUP BY 1`},
}

func write(ctx context.Context, w io.Writer, pool *pgxpool.Pool) error {
	for _, g := range gauges {
		rows, err := pool.Query(ctx, g.sql)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s gauge\n", g.name, g.help, g.name)
		for rows.Next() {
			var labels string
			var n int64
			if err := rows.Scan(&labels, &n); err != nil {
				rows.Close()
				return err
			}
			if labels != "" {
				labels = "{" + labels + "}"
			}
			fmt.Fprintf(w, "%s%s %d\n", g.name, labels, n)
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

func Handler(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		if err := write(r.Context(), w, pool); err != nil {
			http.Error(w, "metrics unavailable", http.StatusInternalServerError)
		}
	})
	return mux
}
