package api

import (
	"strings"
	"testing"
)

func TestCommentsAndLinksOnAnAlert(t *testing.T) {
	a := newClient(t)
	a.setup()
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Ops", "description": ""})["id"].(string)
	service := a.expect(201, "POST", "/api/services", map[string]any{"teamId": team, "name": "api", "description": ""})["id"].(string)
	body := map[string]any{"serviceId": service, "title": "Disk", "priority": 1, "playbookUrl": "javascript:alert(1)"}
	a.expect(400, "POST", "/api/alerts", body)
	body["playbookUrl"], body["graphUrl"] = "https://wiki.test/disk", "https://grafana.test/d/1"
	id := a.expect(201, "POST", "/api/alerts", body)["id"].(string)

	a.expect(400, "POST", "/api/alerts/"+id+"/comments", map[string]any{"text": "   "})
	a.expect(400, "POST", "/api/alerts/"+id+"/comments", map[string]any{"text": strings.Repeat("x", 2001)})
	a.expect(204, "POST", "/api/alerts/"+id+"/comments", map[string]any{"text": " cleaning /var/log "})

	got := a.expect(200, "GET", "/api/alerts/"+id, nil)
	links := got["alert"].(map[string]any)["annotations"].(map[string]any)
	if links["runbook_url"] != "https://wiki.test/disk" || links["dashboard_url"] != "https://grafana.test/d/1" {
		t.Fatalf("annotations = %v", links)
	}
	events := got["events"].([]any)
	last := events[len(events)-1].(map[string]any)
	if last["kind"] != "comment" || last["note"] != "cleaning /var/log" || last["actorName"] != "Ana" {
		t.Fatalf("event = %v", last)
	}

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "POST", "/api/alerts/"+id+"/comments", map[string]any{"text": "not my team"})
}
