package api

import (
	"testing"
	"time"
)

func TestAlertReportIsForEveryone(t *testing.T) {
	a := newClient(t)
	a.setup()
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Ops", "description": ""})["id"].(string)
	service := a.expect(201, "POST", "/api/services", map[string]any{"teamId": team, "name": "api", "description": ""})["id"].(string)
	var first string
	for _, title := range []string{"one", "two", "three"} {
		id := a.expect(201, "POST", "/api/alerts", map[string]any{"serviceId": service, "title": title, "priority": 1})["id"].(string)
		if first == "" {
			first = id
		}
	}
	a.expect(204, "POST", "/api/alerts/"+first+"/ack", map[string]any{})

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")

	got := b.expect(200, "GET", "/api/report?days=7", nil)
	if got["created"] != 3.0 || got["open"] != 2.0 || got["acked"] != 1.0 || got["ackSeconds"] == nil {
		t.Fatalf("report = %v", got)
	}
	days := got["days"].([]any)
	today := days[len(days)-1].(map[string]any)
	// The admin's and the member's time zone decide where a day ends.
	if len(days) != 7 || today["count"] != 3.0 {
		t.Fatalf("days = %v at %v", days, time.Now())
	}
	top := got["services"].([]any)[0].(map[string]any)
	if top["name"] != "api" || top["team"] != "Ops" || top["count"] != 3.0 || top["open"] != 2.0 {
		t.Fatalf("services = %v", top)
	}
	b.expect(400, "GET", "/api/report?days=1000", nil)
}
