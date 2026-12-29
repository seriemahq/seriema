package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"
)

func (c *client) getJSON(path string, v any) {
	c.t.Helper()
	res, err := c.http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		c.t.Fatalf("GET %s: %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		c.t.Fatal(err)
	}
}

// onCallTeam creates a team with Bob (member) and a daily schedule for him.
func onCallTeam(t *testing.T) (a *client, teamID, bobID string, scheduleURL string) {
	t.Helper()
	a = newClient(t)
	a.setup()
	bob := a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})
	teamID, bobID = team["id"].(string), bob["id"].(string)
	a.expect(204, "PUT", fmt.Sprintf("/api/teams/%s/members/%s", teamID, bobID), map[string]any{"role": "member"})
	s := a.expect(201, "POST", fmt.Sprintf("/api/teams/%s/schedules", teamID), map[string]any{
		"name": "Primary", "timezone": "UTC",
		"layers": []any{map[string]any{"participants": []any{bobID}, "start": "2020-01-01T00:00",
			"rotation": map[string]any{"kind": "daily"}}},
	})
	return a, teamID, bobID, fmt.Sprintf("/api/schedules/%s", s["id"])
}

func TestSchedules(t *testing.T) {
	a, teamID, bobID, url := onCallTeam(t)

	var oncall []struct {
		ScheduleName string
		Users        []struct{ Name string }
	}
	a.getJSON("/api/oncall", &oncall)
	if len(oncall) != 1 || len(oncall[0].Users) != 1 || oncall[0].Users[0].Name != "Bob" {
		t.Fatalf("oncall = %+v", oncall)
	}

	// Participants must belong to the team (the admin does not).
	a.expect(400, "POST", fmt.Sprintf("/api/teams/%s/schedules", teamID), map[string]any{
		"name": "Bad", "timezone": "UTC", "layers": []any{map[string]any{"participants": []any{a.expect(200, "GET", "/api/me", nil)["id"]},
			"start": "2020-01-01T00:00", "rotation": map[string]any{"kind": "daily"}}}})

	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "DELETE", url, nil)
	now := time.Now().UTC()
	o := b.expect(201, "POST", url+"/overrides", map[string]any{"kind": "remove", "userId": bobID,
		"startsAt": now.Add(-time.Hour), "endsAt": now.Add(time.Hour)})
	a.getJSON("/api/oncall", &oncall)
	if len(oncall[0].Users) != 0 {
		t.Fatalf("override ignored: %+v", oncall)
	}
	var shifts []struct{ Users []struct{ Name string } }
	a.getJSON(url+"/shifts?from="+now.Format(time.RFC3339)+"&to="+now.Add(48*time.Hour).Format(time.RFC3339), &shifts)
	if len(shifts) != 2 {
		t.Fatalf("shifts = %+v", shifts)
	}
	a.expect(400, "GET", url+"/shifts?from=2027-01-01T00:00:00Z&to=2028-01-01T00:00:00Z", nil)
	b.expect(204, "DELETE", fmt.Sprintf("/api/overrides/%s", o["id"]), nil)
	a.expect(204, "DELETE", url, nil)
}

func TestNewMembersCanJoinARotation(t *testing.T) {
	a, teamID, bobID, url := onCallTeam(t)
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	scheduleID := url[len("/api/schedules/"):]
	members := fmt.Sprintf("/api/teams/%s/members", teamID)
	body := func(schedule string, layer int) map[string]any {
		return map[string]any{"members": []any{map[string]any{"userId": me, "role": "member"}},
			"rotations": []any{map[string]any{"scheduleId": schedule, "layer": layer}}}
	}
	participants := func() []any {
		s := a.expect(200, "GET", url, nil)["schedule"].(map[string]any)
		return s["layers"].([]any)[0].(map[string]any)["participants"].([]any)
	}

	a.expect(400, "POST", members, body("nope", 0))
	a.expect(404, "POST", members, body("00000000-0000-7000-8000-000000000000", 0))
	a.expect(404, "POST", members, body(scheduleID, 3))
	if len(a.expect(200, "GET", fmt.Sprintf("/api/teams/%s", teamID), nil)["members"].([]any)) != 1 {
		t.Fatal("a failed request added the member")
	}
	a.expect(204, "POST", members, body(scheduleID, 0))
	if p := participants(); len(p) != 2 || !slices.Contains(p, any(me)) || !slices.Contains(p, any(bobID)) {
		t.Fatalf("participants = %v", p)
	}
}
