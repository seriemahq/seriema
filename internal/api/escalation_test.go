package api

import (
	"bytes"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/ack"
)

func TestPolicyContactsAndManualAlert(t *testing.T) {
	a, teamID, serviceID, _ := withService(t)
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	policy := map[string]any{"name": "p", "repeat": 1, "steps": []any{map[string]any{"waitMinutes": 5,
		"targets": []any{map[string]any{"kind": "user", "id": me}}}}}
	id := a.expect(201, "POST", "/api/teams/"+teamID+"/policies", policy)["id"].(string)
	a.expect(204, "PUT", "/api/services/"+serviceID+"/policy", map[string]any{"policyId": id})
	a.expect(409, "DELETE", "/api/policies/"+id, nil)

	// No e-mail provider yet: the contact is saved, the code cannot be sent.
	a.expect(502, "POST", "/api/me/contacts", map[string]any{"kind": "email", "address": "a@x.test"})
	a.expect(400, "POST", "/api/me/contacts", map[string]any{"kind": "pager", "address": "1"})

	alertID := a.expect(201, "POST", "/api/alerts",
		map[string]any{"serviceId": serviceID, "title": "Help", "priority": 2})["id"].(string)
	got := a.expect(200, "GET", "/api/alerts/"+alertID, nil)
	if got["alert"].(map[string]any)["hasPolicy"] != true {
		t.Fatalf("alert = %v", got)
	}
	a.expect(204, "POST", "/api/alerts/"+alertID+"/escalate", nil)
	a.expect(404, "GET", "/api/ack/not-a-token", nil)
	a.expect(404, "POST", "/api/ack/not-a-token/ack", nil)
}

func TestSignedLinkActsOnlyWhenAsked(t *testing.T) {
	a, _, serviceID, _ := withService(t)
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	id := a.expect(201, "POST", "/api/alerts",
		map[string]any{"serviceId": serviceID, "title": "Help", "priority": 2})["id"].(string)
	token := ack.New(bytes.Repeat([]byte{7}, 32)).Sign(id, me, time.Now().Add(time.Hour))
	anon := a.fresh()
	if got := anon.expect(200, "GET", "/api/ack/"+token, nil); got["status"] != "open" || got["title"] != "Help" {
		t.Fatalf("link = %v", got)
	}
	anon.expect(400, "POST", "/api/ack/"+token+"/delete", nil)
	anon.expect(204, "POST", "/api/ack/"+token+"/ack", nil)
	anon.expect(409, "POST", "/api/ack/"+token+"/ack", nil)
}
