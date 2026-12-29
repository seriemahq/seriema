package chat

import (
	"context"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/settings"
)

func TestSuperviseRestartsWhatChanged(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, b := settings.Listener{Kind: "telegram", Token: "1"}, settings.Listener{Kind: "telegram", Token: "2"}
	calls := 0
	events := make(chan string, 10)
	go Supervise(ctx, 5*time.Millisecond,
		func(context.Context) ([]settings.Listener, error) {
			if calls++; calls < 4 {
				return []settings.Listener{a}, nil
			}
			return []settings.Listener{b}, nil
		},
		func(c context.Context, l settings.Listener) {
			events <- "start " + l.Token
			<-c.Done()
			events <- "stop " + l.Token
		})
	got := map[string]int{}
	for range 3 {
		select {
		case e := <-events:
			got[e]++
		case <-time.After(2 * time.Second):
			t.Fatalf("events = %v", got)
		}
	}
	if got["start 1"] != 1 || got["stop 1"] != 1 || got["start 2"] != 1 {
		t.Fatalf("events = %v", got)
	}
}

func TestOnlyOneLeads(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool := dbtest.New(t)
	leads := make(chan int, 2)
	done := make(chan struct{})
	for i := range 2 {
		go func() {
			Lead(ctx, pool, func(c context.Context) { leads <- i; <-c.Done() })
			done <- struct{}{}
		}()
	}
	<-leads
	select {
	case <-leads:
		t.Fatal("two leaders")
	case <-time.After(500 * time.Millisecond):
	}
	cancel()
	<-done
	<-done
}
