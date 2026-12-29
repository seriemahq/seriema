package api

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// browser follows the sign-in round trip one hop at a time.
func (c *client) location(path string) string {
	c.t.Helper()
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := c.http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusFound {
		c.t.Fatalf("GET %s: %d", path, res.StatusCode)
	}
	return res.Header.Get("Location")
}

func TestSignInThroughAProvider(t *testing.T) {
	c := newClient(t)
	c.setup()

	claims := map[string]any{}
	var idp *httptest.Server
	idp = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]string{"issuer": idp.URL,
				"authorization_endpoint": idp.URL + "/auth", "token_endpoint": idp.URL + "/token"})
		case "/token":
			id, secret, _ := r.BasicAuth()
			if id != "seriema" || secret != "shh" || r.FormValue("code_verifier") == "" {
				w.WriteHeader(401)
				return
			}
			raw, _ := json.Marshal(claims)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"id_token": "e30." + base64.RawURLEncoding.EncodeToString(raw) + ".sig"})
		}
	}))
	t.Cleanup(idp.Close)

	// The password form cannot be turned off while it is the only way in.
	c.expect(204, "PUT", "/api/password-login", map[string]any{"on": false})
	if c.expect(200, "GET", "/api/status", nil)["passwordLogin"] != true {
		t.Fatal("locked out")
	}
	c.expect(204, "PUT", "/api/settings", map[string]any{"organization": "Acme", "publicUrl": c.url, "language": "en",
		"timezone": "UTC", "emailProvider": ""})
	login := map[string]any{"enabled": true, "name": "Acme ID", "issuer": idp.URL, "clientId": "seriema", "secret": "shh"}
	c.expect(204, "PUT", "/api/logins/oidc", login)
	c.expect(400, "PUT", "/api/logins/github", map[string]any{"enabled": true, "clientId": "x", "secret": "y", "newUsers": true})

	signIn := func(email, subject string, verified bool) (*client, string) {
		v := c.fresh()
		to, err := url.Parse(v.location("/api/auth/oidc/start"))
		if err != nil || to.Query().Get("redirect_uri") != c.url+"/api/auth/oidc/callback" {
			t.Fatal(to, err)
		}
		clear(claims)
		for k, val := range map[string]any{"iss": idp.URL, "aud": "seriema", "exp": time.Now().Add(time.Minute).Unix(),
			"nonce": to.Query().Get("nonce"), "sub": subject, "email": email, "email_verified": verified, "name": "Bia"} {
			claims[k] = val
		}
		return v, v.location("/api/auth/oidc/callback?code=abc&state=" + to.Query().Get("state"))
	}
	if _, to := signIn("bia@x.test", "b1", true); to != "/?sso_error=sso_unknown_user" {
		t.Fatal(to)
	}
	if _, to := signIn("ana@x.test", "a1", false); to != "/?sso_error=sso_not_allowed" {
		t.Fatal(to)
	}
	v, to := signIn("ana@x.test", "a1", true)
	if to != "/" || v.expect(200, "GET", "/api/me", nil)["email"] != "ana@x.test" {
		t.Fatal(to)
	}
	login["newUsers"] = true
	c.expect(204, "PUT", "/api/logins/oidc", login)
	bia, to := signIn("bia@x.test", "b1", true)
	if to != "/" || bia.expect(200, "GET", "/api/me", nil)["role"] != "member" {
		t.Fatal(to)
	}
	// The same account at the provider stays the same person under a new e-mail.
	again, _ := signIn("renamed@x.test", "b1", true)
	if again.expect(200, "GET", "/api/me", nil)["email"] != "bia@x.test" {
		t.Fatal("identity was not remembered")
	}
	forged := c.fresh()
	forged.location("/api/auth/oidc/start")
	if to := forged.location("/api/auth/oidc/callback?code=abc&state=other"); to != "/?sso_error=sso_failed" {
		t.Fatal(to)
	}

	c.expect(204, "PUT", "/api/password-login", map[string]any{"on": false})
	c.fresh().expect(403, "POST", "/api/login", map[string]any{"email": "ana@x.test", "password": "test-password-1"})
}

func TestSessionsMessagesAndExport(t *testing.T) {
	c := newClient(t)
	c.setup()
	other := c.fresh()
	other.expect(200, "POST", "/api/login", map[string]any{"email": "ana@x.test", "password": "test-password-1"})

	list := func() []map[string]any {
		res, err := c.http.Get(c.url + "/api/me/sessions")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out []map[string]any
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	all := list()
	if len(all) != 2 {
		t.Fatal(all)
	}
	for _, s := range all {
		if s["current"] == false {
			c.expect(204, "DELETE", "/api/me/sessions/"+s["id"].(string), nil)
		}
	}
	other.expect(401, "GET", "/api/me", nil)
	if len(list()) != 1 {
		t.Fatal("still there")
	}

	for _, path := range []string{"/api/messages?q=ana&status=failed", "/api/report.csv?days=7"} {
		res, err := c.http.Get(c.url + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || strings.Contains(path, "csv") && !strings.HasPrefix(string(body), "id,service,") {
			t.Fatal(path, res.StatusCode, string(body))
		}
	}
	if cell(`=HYPERLINK("x")`)[0] != '\'' || cell("Disk full") != "Disk full" {
		t.Fatal("cell")
	}
}
