package api

import "testing"

func TestOverviewSaysWhatIsStillMissing(t *testing.T) {
	a := newClient(t)
	a.setup()
	state := func() map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, s := range a.expect(200, "GET", "/api/overview", nil)["steps"].([]any) {
			step := s.(map[string]any)
			out[step["key"].(string)] = step
		}
		return out
	}
	got := state()
	if len(got) != 10 {
		t.Fatalf("steps = %v", got)
	}
	for key, step := range got {
		if step["done"] != false {
			t.Errorf("%s is done on an empty install", key)
		}
	}

	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Ops", "description": ""})["id"].(string)
	got = state()
	if got["teams"]["done"] != true || got["members"]["done"] != false {
		t.Fatalf("teams = %v, members = %v", got["teams"], got["members"])
	}
	missing := got["members"]["missing"].([]any)[0].(map[string]any)
	if missing["id"] != team || missing["name"] != "Ops" {
		t.Fatalf("missing = %v", missing)
	}
	if got["policies"]["optional"] != true {
		t.Fatal("a service without a policy still calls whoever is on call")
	}

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "GET", "/api/overview", nil)
}
