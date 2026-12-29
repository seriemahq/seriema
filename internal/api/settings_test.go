package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (c *client) raw(path string) string {
	c.t.Helper()
	res, err := c.http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return string(body)
}

func TestProviderSettings(t *testing.T) {
	a := newClient(t)
	a.setup()
	var got map[string]string
	hook := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer hook.Close()

	a.expect(400, "PUT", "/api/providers/fax", map[string]any{})
	a.expect(204, "PUT", "/api/providers/webhook", map[string]any{"enabled": true,
		"config": map[string]any{"url": hook.URL}, "secret": "top-secret-key"})
	if list := a.raw("/api/providers"); strings.Contains(list, "top-secret-key") || !strings.Contains(list, `"hasSecret":true`) {
		t.Fatalf("list = %s", list)
	}
	if res := a.expect(200, "POST", "/api/providers/webhook/test", map[string]any{}); res["ok"] != true {
		t.Fatalf("test = %v", res)
	}
	if got["text"] == "" {
		t.Fatalf("hook got %v", got)
	}

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "GET", "/api/providers", nil)
	b.expect(403, "GET", "/api/settings", nil)
	b.expect(403, "PUT", "/api/providers/webhook", map[string]any{})
}

func TestSavedDefaultsWin(t *testing.T) {
	a := newClient(t)
	a.setup()
	a.expect(204, "PUT", "/api/settings", map[string]any{"organization": "Acme", "publicUrl": "",
		"language": "es", "timezone": "America/Lima"})
	if got := a.expect(200, "GET", "/api/status", nil)["defaultLanguage"]; got != "es" {
		t.Fatalf("status language = %v", got)
	}
	bob := a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	if bob["language"] != "es" || bob["timezone"] != "America/Lima" {
		t.Fatalf("bob = %v", bob)
	}
}

func TestSlackButtons(t *testing.T) {
	a := newClient(t)
	a.setup()
	body := map[string]any{"enabled": true, "config": map[string]any{"buttons": true}, "secret": "xoxb-secret"}
	a.expect(400, "PUT", "/api/providers/slack", body)
	body["appToken"] = "xapp-secret"
	a.expect(204, "PUT", "/api/providers/slack", body)
	list := a.raw("/api/providers")
	if !strings.Contains(list, `"hasAppToken":true`) || strings.Contains(list, "xapp-secret") {
		t.Fatalf("list = %s", list)
	}
}
