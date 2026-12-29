package api

import (
	"io"
	"strings"
	"testing"
)

func (c *client) text(path string) (int, string) {
	c.t.Helper()
	res, err := c.http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body)
}

func TestCalendarFeed(t *testing.T) {
	a, _, _, _ := onCallTeam(t)
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	first := b.expect(200, "POST", "/api/me/calendar-token", nil)["path"].(string)

	code, body := a.fresh().text(first) // no session: the token is the credential
	if code != 200 || !strings.Contains(body, "SUMMARY:On call: Primary") {
		t.Fatalf("%d %s", code, body)
	}
	second := b.expect(200, "POST", "/api/me/calendar-token", nil)["path"].(string)
	if code, _ := a.text(first); code != 404 {
		t.Fatalf("old link still works: %d", code)
	}
	b.expect(204, "DELETE", "/api/me/calendar-token", nil)
	if code, _ := a.text(second); code != 404 {
		t.Fatalf("revoked link still works: %d", code)
	}
}
