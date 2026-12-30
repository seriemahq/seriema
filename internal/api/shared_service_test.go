package api

import (
	"strings"
	"testing"
)

func TestServiceOfAllTeams(t *testing.T) {
	a := newClient(t)
	a.setup()
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})["id"].(string)

	// A missing team is a mistake, not "all of them".
	a.expect(400, "POST", "/api/services", map[string]any{"name": "database"})
	id := a.expect(201, "POST", "/api/services", map[string]any{"teamId": "all", "name": "database"})["id"].(string)
	a.expect(409, "POST", "/api/services", map[string]any{"teamId": "all", "name": "DATABASE"})
	if list := a.raw("/api/services"); !strings.Contains(list, `"teamId":""`) {
		t.Fatalf("list = %s", list)
	}

	// Any policy of any team can be used.
	policy := a.expect(201, "POST", "/api/teams/"+team+"/policies", map[string]any{"name": "p", "repeat": 0,
		"steps": []any{map[string]any{"waitMinutes": 5,
			"targets": []any{map[string]any{"kind": "user", "id": me}}}}})["id"].(string)
	a.expect(204, "PUT", "/api/services/"+id+"/policy", map[string]any{"policyId": policy})
	a.expect(409, "DELETE", "/api/policies/"+policy, nil)

	alertID := a.expect(201, "POST", "/api/alerts",
		map[string]any{"serviceId": id, "title": "Disk", "priority": 2})["id"].(string)
	a.expect(200, "GET", "/api/alerts/"+alertID, nil)
	if got := a.raw("/api/report.csv?days=1"); !strings.Contains(got, "database") {
		t.Fatalf("csv = %s", got)
	}

	// Whoever is in some team may act; whoever is in none may not.
	for _, email := range []string{"bob@x.test", "eve@x.test"} {
		a.expect(201, "POST", "/api/users", map[string]any{"name": email, "email": email,
			"password": "test-password-1", "role": "member"})
	}
	bob := a.fresh()
	bob.login("bob@x.test", "test-password-1")
	bobID := bob.expect(200, "GET", "/api/me", nil)["id"].(string)
	other := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Data"})["id"].(string)
	a.expect(204, "POST", "/api/teams/"+other+"/members",
		map[string]any{"members": []any{map[string]any{"userId": bobID, "role": "member"}}})
	eve := a.fresh()
	eve.login("eve@x.test", "test-password-1")
	eve.expect(403, "POST", "/api/alerts/"+alertID+"/ack", nil)
	bob.expect(204, "POST", "/api/alerts/"+alertID+"/ack", nil)

	// Deleting the team whose policy it used leaves the service, without policy.
	a.expect(204, "DELETE", "/api/teams/"+team, nil)
	if list := a.raw("/api/services"); !strings.Contains(list, `"name":"database"`) || !strings.Contains(list, `"policyId":null`) {
		t.Fatalf("list = %s", list)
	}
}
