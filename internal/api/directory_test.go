package api

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/seriemahq/seriema/internal/directory"
)

func (c *client) login(email, password string) {
	c.t.Helper()
	c.expect(200, "POST", "/api/login", map[string]any{"email": email, "password": password})
}

func TestPermissions(t *testing.T) {
	a := newClient(t)
	a.setup()
	bob := a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})
	teamURL := fmt.Sprintf("/api/teams/%s", team["id"])
	memberURL := fmt.Sprintf("%s/members/%s", teamURL, bob["id"])
	bobURL := fmt.Sprintf("/api/users/%s", bob["id"])

	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "POST", "/api/users", map[string]any{})
	b.expect(403, "PATCH", bobURL, map[string]any{"role": "admin"})
	b.expect(403, "POST", "/api/teams", map[string]any{"name": "Other"})
	b.expect(403, "PUT", memberURL, map[string]any{"role": "manager"})

	a.expect(204, "PUT", memberURL, map[string]any{"role": "manager"})
	if b.expect(200, "GET", teamURL, nil)["canManage"] != true {
		t.Fatal("manager should manage")
	}
	b.expect(200, "PATCH", teamURL, map[string]any{"name": "Platform SRE"})
	b.expect(403, "DELETE", teamURL, nil)

	a.expect(400, "PUT", memberURL, map[string]any{"role": "boss"})
	a.expect(409, "POST", "/api/teams", map[string]any{"name": "platform sre"})
	a.expect(200, "PATCH", bobURL, map[string]any{"active": false})
	b.expect(401, "GET", "/api/me", nil)

	a.expect(204, "DELETE", memberURL, nil)
	a.expect(204, "DELETE", teamURL, nil)
	a.expect(404, "GET", teamURL, nil)
}

func TestUserListCarriesTeamNames(t *testing.T) {
	a := newClient(t)
	a.setup()
	for _, name := range []string{"SRE", "platform"} {
		team := a.expect(201, "POST", "/api/teams", map[string]any{"name": name})
		me := a.expect(200, "GET", "/api/me", nil)
		a.expect(204, "PUT", fmt.Sprintf("/api/teams/%s/members/%s", team["id"], me["id"]),
			map[string]any{"role": "member"})
	}

	res, err := a.http.Get(a.url + "/api/users")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var users []directory.User
	if err := json.NewDecoder(res.Body).Decode(&users); err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || !slices.Equal(users[0].Teams, []string{"platform", "SRE"}) {
		t.Fatalf("users = %+v", users)
	}
}

func TestIDsAreUUIDv7(t *testing.T) {
	a := newClient(t)
	a.setup()
	v7 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})
	me := a.expect(200, "GET", "/api/me", nil)
	for _, id := range []any{team["id"], me["id"]} {
		if s, _ := id.(string); !v7.MatchString(s) {
			t.Fatalf("id %v is not a UUIDv7", id)
		}
	}
	a.expect(404, "GET", "/api/teams/1", nil)
}

func TestAddSeveralMembersAtOnce(t *testing.T) {
	a := newClient(t)
	a.setup()
	me := a.expect(200, "GET", "/api/me", nil)["id"]
	bob := a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})["id"]
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})
	url := fmt.Sprintf("/api/teams/%s", team["id"])
	members := func() int { return len(a.expect(200, "GET", url, nil)["members"].([]any)) }
	add := func(status int, list ...any) {
		a.expect(status, "POST", url+"/members", map[string]any{"members": list})
	}
	entry := func(id any, role string) any { return map[string]any{"userId": id, "role": role} }

	add(400)
	add(400, entry(me, "boss"))
	add(400, entry("1", "member"))
	// One unknown person rejects the whole request.
	add(404, entry(bob, "member"), entry("00000000-0000-7000-8000-000000000000", "member"))
	if members() != 0 {
		t.Fatal("partial insert")
	}
	add(204, entry(me, "manager"), entry(bob, "member"))
	if members() != 2 {
		t.Fatalf("members = %d", members())
	}

	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "POST", url+"/members", map[string]any{"members": []any{entry(bob, "manager")}})
}
