package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/handover"
	"github.com/seriemahq/seriema/internal/i18n"
)

func TestTemporaryRotationTargetCalendarAndNotices(t *testing.T) {
	a, teamID, _, _ := withService(t)
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	a.expect(204, "POST", "/api/teams/"+teamID+"/members", map[string]any{"members": []any{map[string]any{"userId": me, "role": "manager"}}})
	sc := a.expect(201, "POST", "/api/teams/"+teamID+"/schedules", map[string]any{"name": "Primary", "timezone": "UTC",
		"layers": []any{map[string]any{"participants": []any{me}, "start": "2020-01-01T09:00", "rotation": map[string]any{"kind": "monthly"}}}})
	id := sc["id"].(string)
	layer := sc["layers"].([]any)[0].(map[string]any)["id"].(string)
	policy := map[string]any{"name": "p", "steps": []any{map[string]any{"waitMinutes": 5,
		"targets": []any{map[string]any{"kind": "rotation", "id": id + "/" + layer}}}}}
	a.expect(201, "POST", "/api/teams/"+teamID+"/policies", policy)
	ctx := context.Background()
	dir := directory.NewStore(a.pool)
	if got, err := dir.OnCall(ctx, id+"/"+layer, time.Now()); err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}

	from, to := time.Now().UTC().Truncate(time.Hour), time.Now().UTC().Truncate(time.Hour).Add(48*time.Hour)
	temp := map[string]any{"startsAt": from, "endsAt": to,
		"shifts": []any{map[string]any{"userId": me, "start": from, "end": from.Add(time.Hour)}}}
	a.expect(400, "POST", "/api/schedules/"+id+"/temporaries", temp)
	temp["allowGaps"] = true
	a.expect(201, "POST", "/api/schedules/"+id+"/temporaries", temp)
	a.expect(409, "POST", "/api/schedules/"+id+"/temporaries", temp)
	if got, _ := dir.OnCall(ctx, id, from.Add(2*time.Hour)); len(got) != 0 {
		t.Fatal("the gap should leave nobody", got)
	}

	path := a.expect(201, "POST", "/api/schedules/"+id+"/subscriptions",
		map[string]any{"name": "phone", "reminders": []any{30}, "full": true})["path"].(string)
	res, err := http.Get(a.url + path)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "TRIGGER:-PT30M") || !strings.Contains(string(body), "Ana") {
		t.Fatal(string(body))
	}

	a.expect(400, "POST", "/api/schedules/"+id+"/notices", map[string]any{"provider": "slack"})
	a.expect(204, "POST", "/api/schedules/"+id+"/notices", map[string]any{"provider": "webhook"})
	a.expect(400, "PUT", "/api/schedules/"+id+"/slack-group", map[string]any{"group": "nope"})
	cat, _ := i18n.New()
	over := &handover.Store{Pool: a.pool, Directory: dir, Catalog: cat}
	queued := func() (n int) {
		_ = a.pool.QueryRow(ctx, "SELECT count(*) FROM notifications WHERE kind = 'oncall'").Scan(&n)
		return
	}
	// The first look remembers; the change after it is announced once.
	for _, at := range []time.Time{from.Add(30 * time.Minute), from.Add(2 * time.Hour), from.Add(3 * time.Hour)} {
		if err := over.Run(ctx, at, "en"); err != nil {
			t.Fatal(err)
		}
	}
	if n := queued(); n != 1 {
		t.Fatal("notices queued:", n)
	}
}
