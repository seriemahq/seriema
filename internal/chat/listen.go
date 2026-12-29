package chat

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/seriemahq/seriema/internal/settings"
)

// Supervise runs one listener per configured provider and restarts it when it changes.
func Supervise(ctx context.Context, every time.Duration, source func(context.Context) ([]settings.Listener, error),
	run func(context.Context, settings.Listener)) {
	running := map[settings.Listener]context.CancelFunc{}
	defer func() {
		for _, stop := range running {
			stop()
		}
	}()
	for {
		if wanted, err := source(ctx); err != nil {
			log.Printf("listeners: %v", err)
		} else {
			for l, stop := range running {
				if !slices.Contains(wanted, l) {
					stop()
					delete(running, l)
				}
			}
			for _, l := range wanted {
				if _, ok := running[l]; !ok {
					c, stop := context.WithCancel(ctx)
					running[l] = stop
					go run(c, l)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Lead calls run while this process holds the listener lock, so that only one
// replica talks to Telegram and Slack.
func Lead(ctx context.Context, pool *pgxpool.Pool, run func(context.Context)) {
	const lock = 0x5e71e3a
	for ctx.Err() == nil {
		conn, err := pool.Acquire(ctx)
		var got bool
		if err == nil {
			err = conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lock).Scan(&got)
		}
		if err == nil && got {
			lead, stop := context.WithCancel(ctx)
			watched := make(chan struct{})
			// Losing the connection loses the lock, so stop listening.
			go func() {
				defer close(watched)
				defer stop()
				for conn.Ping(lead) == nil {
					select {
					case <-lead.Done():
						return
					case <-time.After(10 * time.Second):
					}
				}
			}()
			run(lead)
			stop()
			<-watched // the connection must be idle before it is closed
		}
		if conn != nil {
			// Closing the connection releases the lock.
			_ = conn.Conn().Close(context.Background())
			conn.Release()
		}
		select {
		case <-ctx.Done():
		case <-time.After(15 * time.Second):
		}
	}
}
