package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func (c *client) ingest(kind, key, body string) int {
	c.t.Helper()
	// No cookie and no CSRF header, like a monitoring tool.
	req, _ := http.NewRequest("POST", c.url+"/api/ingest/"+kind, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Error(err)
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

func (c *client) alerts(query string) []map[string]any {
	c.t.Helper()
	var list []map[string]any
	if err := json.Unmarshal([]byte(c.raw("/api/alerts"+query)), &list); err != nil {
		c.t.Fatal(err)
	}
	return list
}

const firing = `{"status":"firing","dedupKey":"d1","title":"Disk full","priority":2}`
const resolved = `{"status":"resolved","dedupKey":"d1"}`

func TestAlertLifecycle(t *testing.T) {
	a, teamID, serviceID, key := withService(t)
	for _, c := range []struct {
		kind, key, body string
		want            int
	}{
		{"generic", "srm_wrong", firing, 401},
		{"grafana", key, firing, 401}, // the key is for another format
		{"generic", key, `{`, 400},
		{"generic", key, strings.Repeat("x", 2<<20), 413},
		{"generic", key, resolved, 202}, // nothing open: ignored
	} {
		if got := a.ingest(c.kind, c.key, c.body); got != c.want {
			t.Errorf("%s %.20s: %d, want %d", c.kind, c.body, got, c.want)
		}
	}

	// Concurrent repeats become one alert.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if got := a.ingest("generic", key, firing); got != 202 {
				t.Errorf("status %d", got)
			}
		})
	}
	wg.Wait()
	list := a.alerts("")
	if len(list) != 1 || list[0]["count"] != float64(4) || list[0]["status"] != "open" {
		t.Fatalf("list = %v", list)
	}
	url := "/api/alerts/" + list[0]["id"].(string)

	// Open alerts protect the service and the team.
	a.expect(409, "DELETE", "/api/services/"+serviceID, nil)
	a.expect(409, "DELETE", "/api/teams/"+teamID, nil)

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	if b.expect(200, "GET", url, nil)["canAct"] != false {
		t.Fatal("outsider can act")
	}
	b.expect(403, "POST", url+"/ack", nil)

	a.expect(204, "POST", url+"/ack", nil)
	a.expect(409, "POST", url+"/ack", nil)
	if a.ingest("generic", key, resolved) != 202 {
		t.Fatal("resolve")
	}
	detail := a.expect(200, "GET", url, nil)
	if detail["alert"].(map[string]any)["status"] != "closed" || len(detail["events"].([]any)) != 3 {
		t.Fatalf("detail = %v", detail)
	}
	a.expect(409, "POST", url+"/close", nil)
	if len(a.alerts("")) != 0 || len(a.alerts("?status=closed")) != 1 {
		t.Fatal("filters")
	}
	// The same key may open a new alert after closing.
	a.ingest("generic", key, firing)
	if len(a.alerts("")) != 1 {
		t.Fatal("not reopened")
	}
}
