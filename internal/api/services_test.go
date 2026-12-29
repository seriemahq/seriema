package api

import (
	"fmt"
	"strings"
	"testing"
)

// withService returns an admin client, a team, a service and a generic key.
func withService(t *testing.T) (a *client, teamID, serviceID, key string) {
	t.Helper()
	a = newClient(t)
	a.setup()
	teamID = a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})["id"].(string)
	serviceID = a.expect(201, "POST", "/api/services",
		map[string]any{"teamId": teamID, "name": "payments"})["id"].(string)
	key = a.expect(201, "POST", "/api/services/"+serviceID+"/keys",
		map[string]any{"name": "ci", "kind": "generic"})["key"].(string)
	return
}

func TestServicesAndKeys(t *testing.T) {
	a, teamID, serviceID, key := withService(t)
	if !strings.HasPrefix(key, "srm_") || len(key) < 40 {
		t.Fatalf("key = %q", key)
	}
	list := a.raw("/api/services")
	if strings.Contains(list, key) || !strings.Contains(list, fmt.Sprintf(`"last4":"%s"`, key[len(key)-4:])) {
		t.Fatalf("list = %s", list)
	}
	a.expect(409, "POST", "/api/services", map[string]any{"teamId": teamID, "name": "PAYMENTS"})
	a.expect(400, "POST", "/api/services", map[string]any{"teamId": teamID, "name": " "})
	a.expect(400, "POST", "/api/services/"+serviceID+"/keys", map[string]any{"name": "x", "kind": "nope"})
	a.expect(204, "PATCH", "/api/services/"+serviceID, map[string]any{"name": "billing"})

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "GET", "/api/services", nil)
	b.expect(403, "POST", "/api/services/"+serviceID+"/keys", map[string]any{"name": "x", "kind": "generic"})

	a.expect(204, "DELETE", "/api/services/"+serviceID, nil)
	a.expect(404, "DELETE", "/api/services/"+serviceID, nil)
}
