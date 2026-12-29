package api

import (
	"bytes"
	"encoding/json"
	"github.com/seriemahq/seriema/internal/ack"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/dispatch"
	"github.com/seriemahq/seriema/internal/escalation"
	"github.com/seriemahq/seriema/internal/outbox"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/chat"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/handover"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/organize"
	"github.com/seriemahq/seriema/internal/settings"
)

type client struct {
	t    *testing.T
	http *http.Client
	url  string
	pool *pgxpool.Pool
}

func newClient(t *testing.T) *client {
	t.Helper()
	pool := dbtest.New(t)
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	cfgStore, err := settings.NewStore(pool, bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	queue, contacts := outbox.NewStore(pool), contact.NewStore(pool)
	links := ack.New(bytes.Repeat([]byte{7}, 32))
	srv := httptest.NewServer(New(Deps{
		Queue: queue, Contacts: contacts, Links: links, CodeLimiter: auth.NewLimiter(100, time.Minute),
		Policies: escalation.NewStore(pool, contacts, queue, directory.NewStore(pool)),
		Dispatch: &dispatch.Dispatcher{Queue: queue, Settings: cfgStore, Alerts: alert.NewStore(pool), Links: links, Catalog: cat},
		Settings: cfgStore, Services: catalog.NewStore(pool), Organize: organize.NewStore(pool), Pool: pool,
		Handover: &handover.Store{Pool: pool, Directory: directory.NewStore(pool), Catalog: cat},
		Actions:  &chat.Actions{Pool: pool, Alerts: alert.NewStore(pool), Catalog: cat},
		Alerts:   alert.NewStore(pool), IngestLimiter: auth.NewLimiter(1000, time.Minute),
		Store: directory.NewStore(pool), Sessions: auth.NewSessions(pool, time.Hour),
		Limiter: auth.NewLimiter(5, time.Minute), Catalog: cat, DefaultLanguage: "en",
	}))
	t.Cleanup(srv.Close)
	return (&client{t: t, url: srv.URL, pool: pool}).fresh()
}

// fresh returns a client of the same server with no cookies.
func (c *client) fresh() *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: c.t, url: c.url, pool: c.pool, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, c.url+path, &buf)
	req.Header.Set("X-Requested-With", "seriema")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) expect(status int, method, path string, body any) map[string]any {
	c.t.Helper()
	got, out := c.do(method, path, body)
	if got != status {
		c.t.Fatalf("%s %s: status %d %v, want %d", method, path, got, out, status)
	}
	return out
}

var admin = map[string]any{"name": "Ana", "email": "ana@x.test", "password": "test-password-1",
	"language": "pt-BR", "timezone": "America/Sao_Paulo"}

func (c *client) setup() { c.t.Helper(); c.expect(201, "POST", "/api/setup", admin) }

func TestSetupLoginLogout(t *testing.T) {
	c := newClient(t)
	if c.expect(200, "GET", "/api/status", nil)["needsSetup"] != true {
		t.Fatal("expected needsSetup")
	}
	c.expect(401, "GET", "/api/me", nil)
	c.setup()
	if c.expect(200, "GET", "/api/me", nil)["email"] != "ana@x.test" {
		t.Fatal("setup should sign in")
	}
	c.expect(409, "POST", "/api/setup", admin)
	c.expect(204, "POST", "/api/logout", nil)
	c.expect(401, "GET", "/api/me", nil)
	c.expect(401, "POST", "/api/login", map[string]any{"email": "ana@x.test", "password": "nope"})
	c.expect(401, "POST", "/api/login", map[string]any{"email": "who@x.test", "password": "nope"})
	c.expect(200, "POST", "/api/login", map[string]any{"email": "ANA@x.test", "password": "test-password-1"})
}

func TestProfile(t *testing.T) {
	c := newClient(t)
	c.setup()
	got := c.expect(200, "PATCH", "/api/me", map[string]any{"language": "es", "role": "member"})
	if got["language"] != "es" || got["role"] != "admin" {
		t.Fatalf("%v", got)
	}
	c.expect(400, "PATCH", "/api/me", map[string]any{"language": "fr"})
	c.expect(400, "PATCH", "/api/me", map[string]any{"timezone": "Mars/Base"})
	c.expect(401, "PUT", "/api/me/password", map[string]any{"current": "wrong", "new": "test-password-2"})
	c.expect(400, "PUT", "/api/me/password", map[string]any{"current": "test-password-1", "new": "short"})
	c.expect(204, "PUT", "/api/me/password", map[string]any{"current": "test-password-1", "new": "test-password-2"})
	c.expect(200, "GET", "/api/me", nil)
}

func TestLoginIsRateLimited(t *testing.T) {
	c := newClient(t)
	c.setup()
	bad := map[string]any{"email": "ana@x.test", "password": "nope"}
	for range 5 {
		c.expect(401, "POST", "/api/login", bad)
	}
	c.expect(429, "POST", "/api/login", bad)
}

func TestMutationsNeedCSRFHeader(t *testing.T) {
	c := newClient(t)
	req, _ := http.NewRequest("POST", c.url+"/api/setup", bytes.NewBufferString("{}"))
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("status %d", res.StatusCode)
	}
}
