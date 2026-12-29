package api

import (
	"context"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
)

func TestHeartbeatMaintenanceBulkAndHousekeeping(t *testing.T) {
	a, _, serviceID, _ := withService(t)
	ctx, store := context.Background(), alert.NewStore(a.pool)
	open := func() []any {
		var n []any
		rows, err := a.pool.Query(ctx, "SELECT title FROM alerts WHERE status <> 'closed' ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var title string
			_ = rows.Scan(&title)
			n = append(n, title)
		}
		return n
	}
	token := a.expect(201, "POST", "/api/services/"+serviceID+"/heartbeats",
		map[string]any{"name": "cron", "timeoutMinutes": 5})["token"].(string)
	title := func(name string) string { return "gone " + name }
	// Never heard from: not watched.
	if found, err := store.Silent(ctx, time.Now().Add(time.Hour), title); found || err != nil {
		t.Fatal(found, err)
	}
	anon := a.fresh()
	anon.expect(204, "GET", "/api/heartbeat/"+token, nil)
	anon.expect(404, "GET", "/api/heartbeat/hb_wrong", nil)
	if found, err := store.Silent(ctx, time.Now().Add(time.Hour), title); !found || err != nil {
		t.Fatal(found, err)
	}
	if got := open(); len(got) != 1 || got[0] != "gone cron" {
		t.Fatal(got)
	}
	anon.expect(204, "POST", "/api/heartbeat/"+token, nil)
	if got := open(); len(got) != 0 {
		t.Fatal("the ping did not close the alert", got)
	}

	a.expect(400, "PUT", "/api/services/"+serviceID+"/maintenance", map[string]any{"hours": 3})
	a.expect(204, "PUT", "/api/services/"+serviceID+"/maintenance", map[string]any{"hours": 1})
	id := a.expect(201, "POST", "/api/alerts",
		map[string]any{"serviceId": serviceID, "title": "Help", "priority": 2})["id"].(string)
	if got := a.expect(200, "GET", "/api/alerts/"+id, nil)["alert"].(map[string]any); got["maintenanceUntil"] == nil {
		t.Fatal(got)
	}
	a.expect(204, "PUT", "/api/alerts/"+id+"/noise", map[string]any{"reason": "test"})
	a.expect(400, "PUT", "/api/alerts/"+id+"/noise", map[string]any{"reason": "because"})
	got := a.expect(200, "POST", "/api/alerts/bulk", map[string]any{"ids": []any{id}, "action": "ack"})
	if got["done"] != float64(1) {
		t.Fatal(got)
	}
	got = a.expect(200, "POST", "/api/alerts/bulk", map[string]any{"ids": []any{id}, "action": "ack"})
	if got["skipped"] != float64(1) {
		t.Fatal(got)
	}

	if err := store.Housekeeping(ctx, time.Now().Add(48*time.Hour), 1, 0); err != nil {
		t.Fatal(err)
	}
	if got := open(); len(got) != 0 {
		t.Fatal("not closed", got)
	}
	if err := store.Housekeeping(ctx, time.Now().Add(96*time.Hour), 0, 1); err != nil {
		t.Fatal(err)
	}
	a.expect(404, "GET", "/api/alerts/"+id, nil)
}
