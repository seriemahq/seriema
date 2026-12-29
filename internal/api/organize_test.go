package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLabelsFavoritesAndLimits(t *testing.T) {
	a, teamID, serviceID, _ := withService(t)
	settings := map[string]any{"organization": "Acme", "publicUrl": "", "language": "en", "timezone": "UTC",
		"emailProvider": "", "requiredLabels": " tier , ", "limits": map[string]any{"keysPerService": 1}}
	a.expect(204, "PUT", "/api/settings", settings)
	got := a.expect(200, "GET", "/api/settings", nil)
	if got["requiredLabels"] != "tier" || got["limits"].(map[string]any)["contactsPerUser"] != float64(10) {
		t.Fatal(got)
	}
	a.expect(400, "POST", "/api/services", map[string]any{"teamId": teamID, "name": "bare"})
	a.expect(201, "POST", "/api/services", map[string]any{"teamId": teamID, "name": "tagged", "labels": map[string]any{"tier": "1"}})
	a.expect(409, "POST", "/api/services/"+serviceID+"/keys", map[string]any{"name": "second", "kind": "generic"})

	a.expect(400, "PUT", "/api/labels/service/"+serviceID, map[string]any{"labels": map[string]any{"env": "prod"}})
	a.expect(204, "PUT", "/api/labels/service/"+serviceID, map[string]any{"labels": map[string]any{"tier": "2", "env": "prod"}})
	a.expect(204, "PUT", "/api/favorites", map[string]any{"kind": "team", "id": teamID, "favorite": true})
	a.expect(400, "PUT", "/api/favorites", map[string]any{"kind": "planet", "id": teamID, "favorite": true})
	all, _ := json.Marshal(a.expect(200, "GET", "/api/organize", nil))
	if !strings.Contains(string(all), teamID) || !strings.Contains(string(all), `"env":"prod"`) {
		t.Fatal(string(all))
	}
}
