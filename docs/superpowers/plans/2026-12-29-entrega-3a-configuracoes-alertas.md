# Configurações, chaves de API e alertas: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Um administrador configura providers e cria chaves de API; Alertmanager e Grafana entregam alertas que o time reconhece e fecha na tela.

**Architecture:** Cinco pacotes novos (`settings`, `notify`, `catalog`, `alert`, `ingest`) sobre o Postgres existente. `ingest` e `notify` não conhecem o banco. O pacote `api` liga tudo e aplica permissões. Nada é notificado automaticamente nesta etapa.

**Tech Stack:** Go 1.26 (`GOTOOLCHAIN=go1.26.12`), pgx v5, Postgres 18, biblioteca padrão para HTTP, SMTP e cifragem; React 19 + TypeScript, yarn. **Nenhuma dependência nova.**

**Spec:** `docs/superpowers/specs/2026-12-29-seriema-configuracoes-alertas-design.md`

## Global Constraints

- IDs em UUIDv7 (`DEFAULT uuidv7()`); toda rota valida o ID com `pathID`.
- Somente `yarn`. Commits em inglês com `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Todo texto de tela em `en`, `pt-BR` e `es`, com as mesmas chaves.
- Segredos cifrados com AES-256-GCM e nunca devolvidos pela API; chaves de API guardadas só como hash.
- Sem `<select>` nativo: usar `components/Select`.
- Testes Go usam o banco de `docker-compose.dev.yml` (`docker compose -f docker-compose.dev.yml up -d --wait`).
- Nunca rodar testes contra o app da porta 8080 (tem dados reais). Usar a cópia descartável (Tarefa 10).

## Arquivos

| Arquivo | Responsabilidade |
|---|---|
| `internal/db/migrations/0003_alerts.sql` | Tabelas novas |
| `internal/directory/store.go` | Exporta `Audit` e `Translate` |
| `internal/settings/{box,general,providers}.go` | Cifragem, dados gerais, providers |
| `internal/notify/notify.go` | Os quatro envios |
| `internal/catalog/catalog.go` | Serviços e chaves |
| `internal/ingest/ingest.go` | Converte payloads em alertas |
| `internal/alert/store.go` | Ciclo de vida e linha do tempo |
| `internal/api/{settings,services,ingest,alerts}.go` | Rotas |
| `web/src/pages/{Settings,Alerts,AlertDetail}.tsx` | Telas |
| `web/src/components/{GeneralSettings,Providers,Integrations}.tsx` | Abas |

---

### Task 1: Migração, chave de cifragem e dados gerais

**Files:**
- Create: `internal/db/migrations/0003_alerts.sql`, `internal/settings/box.go`, `internal/settings/general.go`, `internal/settings/settings_test.go`
- Modify: `internal/directory/store.go`, `internal/config/config.go`, `internal/config/config_test.go`, `internal/db/db_test.go`

**Interfaces:**
- Produces: `directory.Audit(ctx, tx, actorID, action, targetType, targetID) error`; `directory.Translate(error) error`; `config.Config.SecretKey []byte`; `settings.NewStore(pool, key []byte) (*Store, error)`; `(*Store).General(ctx) (General, error)`; `(*Store).SaveGeneral(ctx, actorID string, g General) error`; `(*Store).CanStoreSecrets() bool`; `settings.ErrInvalid`, `settings.ErrNoSecretKey`.

- [ ] **Step 1: Testes que falham**

`internal/settings/settings_test.go`:

```go
package settings

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/dbtest"
)

var key = bytes.Repeat([]byte{7}, 32)

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	pool := dbtest.New(t)
	s, err := NewStore(pool, key)
	if err != nil {
		t.Fatal(err)
	}
	var actor string
	if err := pool.QueryRow(context.Background(), `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'en', 'UTC') RETURNING id`).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	return s, actor
}

func TestBoxBindsTheSecretToItsOwner(t *testing.T) {
	b, err := newBox(key)
	if err != nil {
		t.Fatal(err)
	}
	sealed := b.seal([]byte("xoxb-1"), "slack")
	if bytes.Contains(sealed, []byte("xoxb-1")) {
		t.Fatal("secret stored in clear")
	}
	if got, err := b.open(sealed, "slack"); err != nil || string(got) != "xoxb-1" {
		t.Fatalf("open = %q, %v", got, err)
	}
	if _, err := b.open(sealed, "telegram"); err == nil {
		t.Fatal("opened another provider's secret")
	}
}

func TestGeneral(t *testing.T) {
	s, actor := newStore(t)
	ctx := context.Background()
	g, err := s.General(ctx)
	if err != nil || g.Organization != "Seriema" || g.Timezone != "UTC" || g.Language != "" {
		t.Fatalf("defaults = %+v, %v", g, err)
	}
	want := General{Organization: "Acme", PublicURL: "https://oncall.example.com", Language: "es", Timezone: "America/Lima"}
	if err := s.SaveGeneral(ctx, actor, want); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.General(ctx); got != want {
		t.Fatalf("got %+v", got)
	}
	for _, bad := range []General{
		{Organization: " ", Timezone: "UTC"},
		{Organization: "A", Timezone: "Mars/Base"},
		{Organization: "A", Timezone: "UTC", PublicURL: "javascript:alert(1)"},
	} {
		if err := s.SaveGeneral(ctx, actor, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v", bad, err)
		}
	}
}
```

Em `internal/config/config_test.go`, acrescentar:

```go
func TestSecretKey(t *testing.T) {
	load := func(key string) (Config, error) {
		return Load(func(name string) string {
			return map[string]string{"SERIEMA_DATABASE_URL": "postgres://x", "SERIEMA_SECRET_KEY": key}[name]
		})
	}
	if c, err := load(""); err != nil || c.SecretKey != nil {
		t.Fatalf("empty: %v %v", c.SecretKey, err)
	}
	if c, err := load(base64.StdEncoding.EncodeToString(make([]byte, 32))); err != nil || len(c.SecretKey) != 32 {
		t.Fatalf("valid: %v %v", c.SecretKey, err)
	}
	if _, err := load("c2hvcnQ="); err == nil {
		t.Fatal("short key accepted")
	}
}
```

(importar `encoding/base64`). Em `internal/db/db_test.go`, a contagem de migrações esperada passa de 2 para 3.

- [ ] **Step 2: Rodar e ver falhar**

Run: `go test ./internal/settings/ ./internal/config/ ./internal/db/`
Expected: FAIL (`undefined: NewStore`, `c.SecretKey undefined`, contagem 2 ≠ 3).

- [ ] **Step 3: Implementar**

`internal/db/migrations/0003_alerts.sql`:

```sql
CREATE TABLE settings (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    single       boolean NOT NULL DEFAULT true UNIQUE CHECK (single),
    organization text NOT NULL DEFAULT 'Seriema',
    public_url   text NOT NULL DEFAULT '',
    language     text NOT NULL DEFAULT '',
    timezone     text NOT NULL DEFAULT 'UTC'
);
INSERT INTO settings DEFAULT VALUES;

CREATE TABLE providers (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    kind       text NOT NULL UNIQUE CHECK (kind IN ('slack', 'telegram', 'smtp', 'webhook')),
    enabled    boolean NOT NULL,
    config     jsonb NOT NULL,
    secret     bytea,
    tested_at  timestamptz,
    last_error text NOT NULL DEFAULT ''
);

CREATE TABLE services (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    team_id     uuid NOT NULL REFERENCES teams ON DELETE CASCADE,
    name        text NOT NULL,
    description text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX services_name_key ON services (team_id, lower(name));

CREATE TABLE api_keys (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    service_id   uuid NOT NULL REFERENCES services ON DELETE CASCADE,
    name         text NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('alertmanager', 'grafana', 'generic')),
    hash         bytea NOT NULL UNIQUE,
    last4        text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);

CREATE TABLE alerts (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    service_id  uuid NOT NULL REFERENCES services ON DELETE CASCADE,
    dedup_key   text NOT NULL,
    title       text NOT NULL,
    details     text NOT NULL DEFAULT '',
    labels      jsonb NOT NULL,
    annotations jsonb NOT NULL,
    source_url  text NOT NULL DEFAULT '',
    priority    smallint NOT NULL CHECK (priority BETWEEN 1 AND 5),
    status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acked', 'closed')),
    count       integer NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX alerts_dedup_key ON alerts (service_id, dedup_key) WHERE status <> 'closed';
CREATE INDEX alerts_status_idx ON alerts (status, created_at DESC);

CREATE TABLE alert_events (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    alert_id   uuid NOT NULL REFERENCES alerts ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('opened', 'acked', 'closed', 'resolved')),
    actor_id   uuid REFERENCES users ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX alert_events_alert_idx ON alert_events (alert_id, id);
```

Acrescentar em `internal/directory/store.go`:

```go
// Audit records a configuration change inside the caller's transaction.
func Audit(ctx context.Context, tx pgx.Tx, actorID, action, targetType, targetID string) error {
	return audit(ctx, tx, actorID, action, targetType, targetID)
}

// Translate turns database errors into the errors of this package.
func Translate(err error) error { return translate(err) }
```

Em `internal/config/config.go`: campo `SecretKey []byte`, imports `encoding/base64` e, antes do `return c, nil`:

```go
	if raw := getenv("SERIEMA_SECRET_KEY"); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) != 32 {
			return Config{}, errors.New("SERIEMA_SECRET_KEY must be 32 bytes in base64 (openssl rand -base64 32)")
		}
		c.SecretKey = key
	}
```

`internal/settings/box.go`:

```go
package settings

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

var ErrNoSecretKey = errors.New("SERIEMA_SECRET_KEY is not set")

type box struct{ aead cipher.AEAD }

func newBox(key []byte) (*box, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &box{aead: aead}, nil
}

// The owner is authenticated, so a secret copied to another row does not open.
// GCM with a random nonce prefixes the nonce itself, hence the nil nonce.
func (b *box) seal(plain []byte, owner string) []byte {
	return b.aead.Seal(nil, nil, plain, []byte(owner))
}

func (b *box) open(sealed []byte, owner string) ([]byte, error) {
	return b.aead.Open(nil, nil, sealed, []byte(owner))
}
```

`internal/settings/general.go`:

```go
// Package settings stores what administrators configure for the whole install.
package settings

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
)

var ErrInvalid = errors.New("invalid settings")

type General struct {
	Organization string `json:"organization"`
	PublicURL    string `json:"publicUrl"`
	Language     string `json:"language"`
	Timezone     string `json:"timezone"`
}

type Store struct {
	pool *pgxpool.Pool
	box  *box
}

// NewStore accepts a nil key: everything works except saving secrets.
func NewStore(pool *pgxpool.Pool, key []byte) (*Store, error) {
	s := &Store{pool: pool}
	if len(key) == 0 {
		return s, nil
	}
	b, err := newBox(key)
	s.box = b
	return s, err
}

func (s *Store) CanStoreSecrets() bool { return s.box != nil }

func (s *Store) General(ctx context.Context) (General, error) {
	var g General
	err := s.pool.QueryRow(ctx, "SELECT organization, public_url, language, timezone FROM settings").
		Scan(&g.Organization, &g.PublicURL, &g.Language, &g.Timezone)
	return g, err
}

func httpURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *Store) SaveGeneral(ctx context.Context, actorID string, g General) error {
	g.Organization = strings.TrimSpace(g.Organization)
	if _, err := time.LoadLocation(g.Timezone); err != nil || g.Timezone == "" ||
		g.Organization == "" || (g.PublicURL != "" && !httpURL(g.PublicURL)) {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `UPDATE settings SET organization=$1, public_url=$2, language=$3, timezone=$4
			RETURNING id`, g.Organization, g.PublicURL, g.Language, g.Timezone).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "settings", id)
	})
}
```

- [ ] **Step 4: Rodar e ver passar**

Run: `go test -count=1 ./internal/settings/ ./internal/config/ ./internal/db/`
Expected: PASS

- [ ] **Step 5: Commit** — `git commit -m "feat: add general settings, secret key and alert schema"`

---

### Task 2: Envio pelos quatro providers

**Files:**
- Create: `internal/notify/notify.go`, `internal/notify/notify_test.go`

**Interfaces:**
- Produces: `notify.Config{Host string; Port int; TLS, User, From, URL string}` (JSON `host`, `port`, `tls`, `user`, `from`, `url`); `notify.Message{To, Subject, Text string}`; `notify.Kinds []string`; `notify.Validate(kind string, c Config) error`; `notify.Send(ctx, kind string, c Config, secret string, m Message) error`; `notify.ErrInvalid`.

- [ ] **Step 1: Teste que falha**

```go
package notify

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

var ctx = context.Background()
var msg = Message{To: "C123", Subject: "Test", Text: "hello"}

func server(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s.URL
}

func TestSlack(t *testing.T) {
	var auth string
	var body map[string]string
	slackURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true}`)
	})
	if err := Send(ctx, "slack", Config{}, "xoxb-1", msg); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer xoxb-1" || body["channel"] != "C123" || !strings.Contains(body["text"], "hello") {
		t.Fatalf("auth=%q body=%v", auth, body)
	}
	slackURL = server(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"ok":false,"error":"channel_not_found"}`)
	})
	if err := Send(ctx, "slack", Config{}, "xoxb-1", msg); err == nil || !strings.Contains(err.Error(), "channel_not_found") {
		t.Fatalf("err = %v", err)
	}
}

func TestTelegramHidesTheToken(t *testing.T) {
	var path string
	telegramURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(401)
	})
	err := Send(ctx, "telegram", Config{}, "123:SECRET", msg)
	if path != "/bot123:SECRET/sendMessage" || err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("path=%q err=%v", path, err)
	}
	telegramURL = "http://127.0.0.1:1"
	if err := Send(ctx, "telegram", Config{}, "123:SECRET", msg); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("network err = %v", err)
	}
}

func TestWebhookSignsTheBodyAndDoesNotFollowRedirects(t *testing.T) {
	var signature string
	var body []byte
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		signature = r.Header.Get("X-Seriema-Signature")
		body, _ = io.ReadAll(r.Body)
	})
	if err := Send(ctx, "webhook", Config{URL: url}, "k", msg); err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte("k"))
	mac.Write(body)
	if signature != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("signature = %q", signature)
	}
	moved := server(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, url, 302) })
	if err := Send(ctx, "webhook", Config{URL: moved}, "k", msg); err == nil {
		t.Fatal("followed a redirect")
	}
}

func TestBlocksLinkLocal(t *testing.T) {
	err := Send(ctx, "webhook", Config{URL: "http://169.254.169.254/latest"}, "k", msg)
	if err == nil || !strings.Contains(err.Error(), "blocked address") {
		t.Fatalf("err = %v", err)
	}
}

// A minimal SMTP server that records the DATA section.
func smtpServer(t *testing.T) (int, <-chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		reply := func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
		reply("220 ok")
		data, inData := strings.Builder{}, false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case inData && line == ".\r\n":
				inData = false
				got <- data.String()
				reply("250 ok")
			case inData:
				data.WriteString(line)
			case strings.HasPrefix(line, "DATA"):
				inData = true
				reply("354 go")
			case strings.HasPrefix(line, "QUIT"):
				reply("221 bye")
				return
			default:
				reply("250 ok")
			}
		}
	}()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	n, _ := strconv.Atoi(port)
	return n, got
}

func TestSMTP(t *testing.T) {
	port, got := smtpServer(t)
	cfg := Config{Host: "127.0.0.1", Port: port, TLS: "none", From: "oncall@example.com"}
	if err := Send(ctx, "smtp", cfg, "", Message{To: "ana@example.com", Subject: "Alerta é", Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	data := <-got
	if !strings.Contains(data, "To: ana@example.com") || !strings.Contains(data, "hello") {
		t.Fatalf("data = %q", data)
	}
	if err := Send(ctx, "smtp", cfg, "", Message{To: "a@b.test\r\nBcc: x@y.test", Text: "x"}); err == nil {
		t.Fatal("header injection accepted")
	}
}

func TestValidate(t *testing.T) {
	for kind, bad := range map[string]Config{
		"webhook": {URL: "file:///etc/passwd"},
		"smtp":    {Host: "mail", Port: 0, TLS: "starttls", From: "a@b.test"},
		"fax":     {},
	} {
		if Validate(kind, bad) == nil {
			t.Errorf("%s accepted %+v", kind, bad)
		}
	}
}
```

- [ ] **Step 2:** `go test ./internal/notify/` → FAIL (`undefined: Send`).

- [ ] **Step 3: Implementar** `internal/notify/notify.go`:

```go
// Package notify delivers one message through a provider.
package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var ErrInvalid = errors.New("invalid provider configuration")

var Kinds = []string{"slack", "telegram", "smtp", "webhook"}

// Variables so tests can point them at fake servers.
var (
	slackURL    = "https://slack.com/api/chat.postMessage"
	telegramURL = "https://api.telegram.org"
)

type Config struct {
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
	TLS  string `json:"tls,omitempty"` // starttls, tls or none
	User string `json:"user,omitempty"`
	From string `json:"from,omitempty"`
	URL  string `json:"url,omitempty"`
}

type Message struct{ To, Subject, Text string }

const timeout = 10 * time.Second

// Private networks are allowed (the install is self-hosted); link-local is
// not, because cloud metadata services live there.
var dialer = &net.Dialer{Timeout: timeout, Control: func(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return errors.New("blocked address")
	}
	return nil
}}

var client = &http.Client{
	Timeout:       timeout,
	Transport:     &http.Transport{DialContext: dialer.DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func Validate(kind string, c Config) error {
	ok := slices.Contains(Kinds, kind)
	switch kind {
	case "webhook":
		u, err := url.Parse(c.URL)
		ok = err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	case "smtp":
		_, err := mail.ParseAddress(c.From)
		ok = err == nil && c.Host != "" && c.Port > 0 && c.Port < 65536 &&
			slices.Contains([]string{"starttls", "tls", "none"}, c.TLS)
	}
	if !ok {
		return ErrInvalid
	}
	return nil
}

// Send delivers m. The secret never appears in the returned error.
func Send(ctx context.Context, kind string, c Config, secret string, m Message) error {
	if err := Validate(kind, c); err != nil {
		return err
	}
	var err error
	switch kind {
	case "slack":
		err = sendSlack(ctx, secret, m)
	case "telegram":
		_, err = post(ctx, telegramURL+"/bot"+secret+"/sendMessage",
			map[string]string{"chat_id": m.To, "text": m.Subject + "\n" + m.Text}, nil)
	case "webhook":
		_, err = post(ctx, c.URL, map[string]string{"subject": m.Subject, "text": m.Text},
			func(h http.Header, body []byte) {
				mac := hmac.New(sha256.New, []byte(secret))
				mac.Write(body)
				h.Set("X-Seriema-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
			})
	case "smtp":
		err = sendSMTP(ctx, c, secret, m)
	}
	// Short strings are not masked: replacing them would garble the message.
	if err != nil && len(secret) >= 8 {
		return errors.New(strings.ReplaceAll(err.Error(), secret, "***"))
	}
	return err
}

func post(ctx context.Context, target string, payload any, sign func(http.Header, []byte)) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("invalid address")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if sign != nil {
		sign(req.Header, body)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return out, fmt.Errorf("unexpected status %d", res.StatusCode)
	}
	return out, nil
}

func sendSlack(ctx context.Context, token string, m Message) error {
	out, err := post(ctx, slackURL, map[string]string{"channel": m.To, "text": "*" + m.Subject + "*\n" + m.Text},
		func(h http.Header, _ []byte) { h.Set("Authorization", "Bearer "+token) })
	if err != nil {
		return err
	}
	var res struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(out, &res); err != nil || !res.OK {
		return fmt.Errorf("slack: %s", res.Error)
	}
	return nil
}

func sendSMTP(ctx context.Context, c Config, password string, m Message) error {
	from, err := mail.ParseAddress(c.From)
	if err != nil {
		return ErrInvalid
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil || strings.ContainsAny(m.To+m.Subject, "\r\n") {
		return errors.New("invalid recipient or subject")
	}
	address := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	tlsConfig := &tls.Config{ServerName: c.Host}
	if c.TLS == "tls" {
		conn = tls.Client(conn, tlsConfig)
	}
	cl, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer cl.Close()
	if c.TLS == "starttls" {
		if err := cl.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if c.User != "" {
		if err := cl.Auth(smtp.PlainAuth("", c.User, password, c.Host)); err != nil {
			return err
		}
	}
	if err := cl.Mail(from.Address); err != nil {
		return err
	}
	if err := cl.Rcpt(to.Address); err != nil {
		return err
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		from.String(), to.Address, mime.QEncoding.Encode("utf-8", m.Subject),
		time.Now().Format(time.RFC1123Z), m.Text)
	if err := w.Close(); err != nil {
		return err
	}
	return cl.Quit()
}
```

- [ ] **Step 4:** `go test -count=1 ./internal/notify/` → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: send messages through Slack, Telegram, SMTP and webhook"`

---

### Task 3: Providers guardados e API de configurações

**Files:**
- Create: `internal/settings/providers.go`, `internal/settings/providers_test.go`, `internal/api/settings.go`, `internal/api/settings_test.go`
- Modify: `internal/api/server.go`, `internal/api/respond.go`, `internal/api/api_test.go`, `cmd/seriema/main.go`, `internal/i18n/locales/{en,pt-BR,es}.json`, `docker-compose.yml`

**Interfaces:**
- Consumes: Task 1 (`Store`, `box`), Task 2 (`notify`).
- Produces: `settings.Provider{Kind string; Enabled bool; Config notify.Config; HasSecret bool; TestedAt *time.Time; LastError string}` (JSON `kind, enabled, config, hasSecret, testedAt, lastError`); `(*Store).Providers(ctx) ([]Provider, error)`; `(*Store).SaveProvider(ctx, actorID, kind string, enabled bool, c notify.Config, secret string) error`; `(*Store).Test(ctx, kind, to string, m notify.Message) (sendErr error, err error)`; `settings.ErrSecretRequired`. Rotas: `GET/PUT /api/settings`, `GET /api/providers`, `PUT /api/providers/{kind}`, `POST /api/providers/{kind}/test` (todas só admin). `api.Deps.Settings *settings.Store`.

- [ ] **Step 1: Testes que falham**

`internal/settings/providers_test.go`:

```go
package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/notify"
)

func TestSecretIsKeptUntilTheDestinationChanges(t *testing.T) {
	s, actor := newStore(t)
	ctx := context.Background()
	cfg := notify.Config{URL: "https://hooks.example.com/a"}
	save := func(c notify.Config, secret string) error {
		return s.SaveProvider(ctx, actor, "webhook", true, c, secret)
	}
	if err := save(cfg, ""); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("first save without secret: %v", err)
	}
	if err := save(cfg, "k1"); err != nil {
		t.Fatal(err)
	}
	if err := save(cfg, ""); err != nil {
		t.Fatal("same destination should keep the secret:", err)
	}
	if err := save(notify.Config{URL: "https://evil.example.com"}, ""); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("new destination kept the secret: %v", err)
	}
	list, err := s.Providers(ctx)
	if err != nil || len(list) != 4 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	for _, p := range list {
		if p.Kind == "webhook" && (!p.HasSecret || !p.Enabled || p.Config != cfg) {
			t.Fatalf("webhook = %+v", p)
		}
	}
}

func TestSavingSecretsNeedsAKey(t *testing.T) {
	s, actor := newStore(t)
	s.box = nil
	err := s.SaveProvider(context.Background(), actor, "slack", true, notify.Config{}, "xoxb")
	if !errors.Is(err, ErrNoSecretKey) {
		t.Fatalf("err = %v", err)
	}
}
```

Em `internal/api/api_test.go`, `newClient` passa a montar também o store de settings:

```go
	cfgStore, err := settings.NewStore(pool, bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	// em New(Deps{...}): Settings: cfgStore,
```

`internal/api/settings_test.go`:

```go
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
```

- [ ] **Step 2:** `go test ./internal/settings/ ./internal/api/` → FAIL.

- [ ] **Step 3: Implementar**

`internal/settings/providers.go`:

```go
package settings

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/notify"
)

var ErrSecretRequired = errors.New("secret required")

type Provider struct {
	Kind      string        `json:"kind"`
	Enabled   bool          `json:"enabled"`
	Config    notify.Config `json:"config"`
	HasSecret bool          `json:"hasSecret"`
	TestedAt  *time.Time    `json:"testedAt"`
	LastError string        `json:"lastError"`
}

// Providers lists every supported kind, configured or not.
func (s *Store) Providers(ctx context.Context) ([]Provider, error) {
	rows, err := s.pool.Query(ctx, "SELECT kind, enabled, config, secret IS NOT NULL, tested_at, last_error FROM providers")
	if err != nil {
		return nil, err
	}
	saved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Provider, error) {
		var p Provider
		return p, row.Scan(&p.Kind, &p.Enabled, &p.Config, &p.HasSecret, &p.TestedAt, &p.LastError)
	})
	if err != nil {
		return nil, err
	}
	out := make([]Provider, len(notify.Kinds))
	for i, kind := range notify.Kinds {
		out[i] = Provider{Kind: kind}
		if j := slices.IndexFunc(saved, func(p Provider) bool { return p.Kind == kind }); j >= 0 {
			out[i] = saved[j]
		}
	}
	return out, nil
}

// destination is where the secret would be sent.
func destination(c notify.Config) string {
	b, _ := json.Marshal([]any{c.Host, c.Port, c.TLS, c.User, c.URL})
	return string(b)
}

func (s *Store) SaveProvider(ctx context.Context, actorID, kind string, enabled bool, c notify.Config, secret string) error {
	if err := notify.Validate(kind, c); err != nil {
		return ErrInvalid
	}
	needsSecret := kind != "smtp" || c.User != ""
	if secret != "" && s.box == nil {
		return ErrNoSecretKey
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var old notify.Config
		var sealed []byte
		err := tx.QueryRow(ctx, "SELECT config, secret FROM providers WHERE kind = $1 FOR UPDATE", kind).Scan(&old, &sealed)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch {
		case secret != "":
			sealed = s.box.seal([]byte(secret), kind)
		case !needsSecret:
			sealed = nil
		case sealed == nil || destination(old) != destination(c):
			return ErrSecretRequired
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO providers (kind, enabled, config, secret) VALUES ($1,$2,$3,$4)
			ON CONFLICT (kind) DO UPDATE SET enabled = $2, config = $3, secret = $4, tested_at = NULL, last_error = ''
			RETURNING id`, kind, enabled, c, sealed).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "provider", id)
	})
}

// Test sends m with the saved configuration and records the outcome. The
// first result is the delivery failure; the second, a failure of our own.
func (s *Store) Test(ctx context.Context, kind, to string, m notify.Message) (error, error) {
	var c notify.Config
	var sealed []byte
	err := s.pool.QueryRow(ctx, "SELECT config, secret FROM providers WHERE kind = $1", kind).Scan(&c, &sealed)
	if err != nil {
		return nil, directory.Translate(err)
	}
	var secret []byte
	if sealed != nil {
		if s.box == nil {
			return nil, ErrNoSecretKey
		}
		if secret, err = s.box.open(sealed, kind); err != nil {
			return errors.New("cannot read the saved secret; enter it again"), nil
		}
	}
	m.To = to
	sendErr := notify.Send(ctx, kind, c, string(secret), m)
	text := ""
	if sendErr != nil {
		text = sendErr.Error()
	}
	_, err = s.pool.Exec(ctx, "UPDATE providers SET tested_at = now(), last_error = $2 WHERE kind = $1", kind, text)
	return sendErr, err
}
```

`internal/api/settings.go`:

```go
package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/notify"
	"github.com/seriemahq/seriema/internal/settings"
)

func (s *server) getSettings(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	g, err := s.Settings.General(r.Context())
	if err != nil {
		return err
	}
	if g.Language == "" {
		g.Language = s.DefaultLanguage
	}
	writeJSON(w, 200, g)
	return nil
}

func (s *server) saveSettings(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var g settings.General
	if err := decode(w, r, &g); err != nil {
		return err
	}
	if !s.Catalog.Supports(g.Language) {
		return errInvalid
	}
	if err := s.Settings.SaveGeneral(r.Context(), me.ID, g); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) listProviders(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Settings.Providers(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"providers": list, "canStoreSecrets": s.Settings.CanStoreSecrets()})
	return nil
}

func (s *server) saveProvider(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		Enabled bool
		Config  notify.Config
		Secret  string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Settings.SaveProvider(r.Context(), me.ID, r.PathValue("kind"), in.Enabled, in.Config, in.Secret); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) testProvider(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct{ To string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	g, err := s.Settings.General(r.Context())
	if err != nil {
		return err
	}
	lang := g.Language
	if lang == "" {
		lang = s.DefaultLanguage
	}
	sendErr, err := s.Settings.Test(r.Context(), r.PathValue("kind"), in.To,
		notify.Message{Subject: s.Catalog.T(lang, "test.subject"), Text: s.Catalog.T(lang, "test.text")})
	if err != nil {
		return err
	}
	res := map[string]any{"ok": sendErr == nil, "error": ""}
	if sendErr != nil {
		res["error"] = sendErr.Error()
	}
	writeJSON(w, 200, res)
	return nil
}
```

O que for salvo em Geral prevalece sobre o ambiente. Primeiro o teste, em `settings_test.go` da API:

```go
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
```

Acrescentar em `internal/api/settings.go` (importa `context`):

```go
// defaults are the saved language and time zone, falling back to the environment.
func (s *server) defaults(ctx context.Context) (lang, zone string, err error) {
	g, err := s.Settings.General(ctx)
	if err != nil {
		return "", "", err
	}
	return cmp.Or(g.Language, s.DefaultLanguage), g.Timezone, nil
}
```

(importa também `cmp`). Em `internal/api/account.go`, `newUser` passa a receber o contexto (atualizar as chamadas para `s.newUser(r.Context(), in)`):

```go
func (s *server) newUser(ctx context.Context, in userInput) (directory.NewUser, error) {
	lang, zone, err := s.defaults(ctx)
	if err != nil {
		return directory.NewUser{}, err
	}
	in.Language = cmp.Or(in.Language, lang)
	in.Timezone = cmp.Or(in.Timezone, zone)
	if err := s.validProfile(&in.Name, &in.Language, &in.Timezone); err != nil {
```

(o restante da função não muda), e `status` passa a ser:

```go
func (s *server) status(w http.ResponseWriter, r *http.Request) error {
	n, err := s.Store.CountUsers(r.Context())
	if err != nil {
		return err
	}
	lang, _, err := s.defaults(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"needsSetup": n == 0, "defaultLanguage": lang})
	return nil
}
```

Em `testProvider`, o bloco que lê `General` e escolhe `lang` vira:

```go
	lang, _, err := s.defaults(r.Context())
	if err != nil {
		return err
	}
```

`server.go`: campo `Settings *settings.Store` em `Deps` e as rotas:

```go
	signedIn("GET /api/settings", adminOnly(s.getSettings))
	signedIn("PUT /api/settings", adminOnly(s.saveSettings))
	signedIn("GET /api/providers", adminOnly(s.listProviders))
	signedIn("PUT /api/providers/{kind}", adminOnly(s.saveProvider))
	signedIn("POST /api/providers/{kind}/test", adminOnly(s.testProvider))
```

`respond.go`: acrescentar `errNoSecretKey = apiError{409, "no_secret_key"}`, `errSecretRequired = apiError{400, "secret_required"}` e, no `switch`:

```go
	case errors.Is(err, settings.ErrInvalid):
		e = errInvalid
	case errors.Is(err, settings.ErrNoSecretKey):
		e = errNoSecretKey
	case errors.Is(err, settings.ErrSecretRequired):
		e = errSecretRequired
```

`main.go`, antes de `api.New`:

```go
	cfgStore, err := settings.NewStore(pool, cfg.SecretKey)
	if err != nil {
		return err
	}
```

e `Settings: cfgStore` nas `Deps`. Em `docker-compose.yml`, no `environment` do serviço: `SERIEMA_SECRET_KEY: ${SERIEMA_SECRET_KEY:-}`.

Mensagens do servidor (acrescentar em cada arquivo):

| chave | en | pt-BR | es |
|---|---|---|---|
| `test.subject` | Seriema test | Teste do Seriema | Prueba de Seriema |
| `test.text` | If you can read this, the provider works. | Se você está lendo isto, o provider funciona. | Si puedes leer esto, el proveedor funciona. |

- [ ] **Step 4:** `go vet ./... && go test -count=1 ./...` → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: configure and test providers"`

---

### Task 4: Serviços e chaves de API

**Files:**
- Create: `internal/catalog/catalog.go`, `internal/api/services.go`, `internal/api/services_test.go`
- Modify: `internal/api/server.go`, `internal/api/respond.go`, `internal/api/api_test.go`, `internal/directory/teams.go`, `cmd/seriema/main.go`

**Interfaces:**
- Produces: `catalog.NewStore(pool)`; `catalog.Service{ID, TeamID, TeamName, Name, Description string; Keys []Key}`; `catalog.Key{ID, Name, Kind, Last4 string; CreatedAt time.Time; LastUsedAt *time.Time}`; `Services(ctx)`, `CreateService(ctx, actor, teamID, name, desc) (string, error)`, `UpdateService(ctx, actor, id, name, desc)`, `DeleteService(ctx, actor, id)`, `CreateKey(ctx, actor, serviceID, name, kind) (string, error)`, `RevokeKey(ctx, actor, id)`, `Authenticate(ctx, key) (serviceID, kind string, err error)`; `directory.ErrHasOpenAlerts`. Rotas admin: `GET/POST /api/services`, `PATCH/DELETE /api/services/{id}`, `POST /api/services/{id}/keys`, `DELETE /api/keys/{id}`.

- [ ] **Step 1: Teste que falha** — `internal/api/services_test.go`:

```go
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
```

Em `newClient`: `Services: catalog.NewStore(pool),`.

- [ ] **Step 2:** `go test ./internal/api/` → FAIL.

- [ ] **Step 3: Implementar** `internal/catalog/catalog.go`:

```go
// Package catalog stores the services that raise alerts and their API keys.
package catalog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
)

var ErrInvalid = errors.New("invalid service or key")

var kinds = []string{"alertmanager", "grafana", "generic"}

type Key struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Last4      string     `json:"last4"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

type Service struct {
	ID          string `json:"id"`
	TeamID      string `json:"teamId"`
	TeamName    string `json:"teamName"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Keys        []Key  `json:"keys"`
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) write(ctx context.Context, fn func(pgx.Tx) error) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, fn))
}

func (s *Store) Services(ctx context.Context) ([]Service, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id, s.team_id, t.name, s.name, s.description
		FROM services s JOIN teams t ON t.id = s.team_id ORDER BY lower(s.name), lower(t.name)`)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Service, error) {
		v := Service{Keys: []Key{}}
		return v, row.Scan(&v.ID, &v.TeamID, &v.TeamName, &v.Name, &v.Description)
	})
	if err != nil {
		return nil, err
	}
	rows, err = s.pool.Query(ctx, `SELECT service_id, id, name, kind, last4, created_at, last_used_at
		FROM api_keys WHERE revoked_at IS NULL ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var serviceID string
		var k Key
		if err := rows.Scan(&serviceID, &k.ID, &k.Name, &k.Kind, &k.Last4, &k.CreatedAt, &k.LastUsedAt); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(list, func(v Service) bool { return v.ID == serviceID }); i >= 0 {
			list[i].Keys = append(list[i].Keys, k)
		}
	}
	return list, rows.Err()
}

func (s *Store) CreateService(ctx context.Context, actorID, teamID, name, description string) (string, error) {
	if name = strings.TrimSpace(name); name == "" {
		return "", ErrInvalid
	}
	var id string
	err := s.write(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "INSERT INTO services (team_id, name, description) VALUES ($1,$2,$3) RETURNING id",
			teamID, name, description).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "service", id)
	})
	return id, err
}

// change runs a statement that must touch the row id, then audits it.
func (s *Store) change(ctx context.Context, actorID, action, target, id, sql string, args ...any) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrNotFound
		}
		return directory.Audit(ctx, tx, actorID, action, target, id)
	})
}

func (s *Store) UpdateService(ctx context.Context, actorID, id, name, description string) error {
	if name = strings.TrimSpace(name); name == "" {
		return ErrInvalid
	}
	return s.change(ctx, actorID, "update", "service", id,
		"UPDATE services SET name = $2, description = $3 WHERE id = $1", id, name, description)
}

func (s *Store) DeleteService(ctx context.Context, actorID, id string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		// The row lock makes a concurrent alert insert wait, then fail.
		if err := tx.QueryRow(ctx, "SELECT id FROM services WHERE id = $1 FOR UPDATE", id).Scan(&id); err != nil {
			return err
		}
		var open bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM alerts WHERE service_id = $1 AND status <> 'closed')",
			id).Scan(&open); err != nil {
			return err
		}
		if open {
			return directory.ErrHasOpenAlerts
		}
		if _, err := tx.Exec(ctx, "DELETE FROM services WHERE id = $1", id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "delete", "service", id)
	})
}

func hash(key string) []byte { sum := sha256.Sum256([]byte(key)); return sum[:] }

// CreateKey returns the key itself, which is never readable again.
func (s *Store) CreateKey(ctx context.Context, actorID, serviceID, name, kind string) (string, error) {
	if name = strings.TrimSpace(name); name == "" || !slices.Contains(kinds, kind) {
		return "", ErrInvalid
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	key := "srm_" + base64.RawURLEncoding.EncodeToString(raw)
	err := s.write(ctx, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO api_keys (service_id, name, kind, hash, last4)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, serviceID, name, kind, hash(key), key[len(key)-4:]).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "api_key", id)
	})
	return key, err
}

func (s *Store) RevokeKey(ctx context.Context, actorID, id string) error {
	return s.change(ctx, actorID, "revoke", "api_key", id,
		"UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL", id)
}

// Authenticate finds the service of a live key and notes that it was used.
func (s *Store) Authenticate(ctx context.Context, key string) (serviceID, kind string, err error) {
	err = s.pool.QueryRow(ctx, `UPDATE api_keys SET last_used_at = now()
		WHERE hash = $1 AND revoked_at IS NULL RETURNING service_id, kind`, hash(key)).Scan(&serviceID, &kind)
	return serviceID, kind, directory.Translate(err)
}
```

Em `directory/store.go`: `ErrHasOpenAlerts = errors.New("has open alerts")`. Em `directory/teams.go`, `DeleteTeam` passa a ser:

```go
func (s *Store) DeleteTeam(ctx context.Context, actorID, id string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		var open bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM alerts a JOIN services s ON s.id = a.service_id
			WHERE s.team_id = $1 AND a.status <> 'closed')`, id).Scan(&open); err != nil {
			return err
		}
		if open {
			return ErrHasOpenAlerts
		}
		tag, err := tx.Exec(ctx, "DELETE FROM teams WHERE id = $1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "delete", "team", id)
	})
}
```

`internal/api/services.go`:

```go
package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
)

type serviceInput struct{ TeamID, Name, Description, Kind string }

func (s *server) listServices(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Services.Services(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) createService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !uuidPattern.MatchString(in.TeamID) {
		return errInvalid
	}
	id, err := s.Services.CreateService(r.Context(), me.ID, in.TeamID, in.Name, in.Description)
	if err != nil {
		return err
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

func (s *server) updateService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Services.UpdateService(r.Context(), me.ID, id, in.Name, in.Description); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) deleteService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Services.DeleteService(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	key, err := s.Services.CreateKey(r.Context(), me.ID, id, in.Name, in.Kind)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 201, map[string]string{"key": key})
	return nil
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Services.RevokeKey(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
```

`server.go`: campo `Services *catalog.Store` e rotas:

```go
	signedIn("GET /api/services", adminOnly(s.listServices))
	signedIn("POST /api/services", adminOnly(s.createService))
	signedIn("PATCH /api/services/{id}", adminOnly(s.updateService))
	signedIn("DELETE /api/services/{id}", adminOnly(s.deleteService))
	signedIn("POST /api/services/{id}/keys", adminOnly(s.createKey))
	signedIn("DELETE /api/keys/{id}", adminOnly(s.revokeKey))
```

`respond.go`: `errHasOpenAlerts = apiError{409, "has_open_alerts"}` e casos `catalog.ErrInvalid → errInvalid`, `directory.ErrHasOpenAlerts → errHasOpenAlerts`. `main.go`: `Services: catalog.NewStore(pool)`.

- [ ] **Step 4:** `go vet ./... && go test -count=1 ./...` → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: add services and API keys"`

---

### Task 5: Leitura dos payloads

**Files:**
- Create: `internal/ingest/ingest.go`, `internal/ingest/ingest_test.go`

**Interfaces:**
- Produces: `ingest.Alert{DedupKey, Title, Details, SourceURL string; Priority int; Resolved bool; Labels, Annotations map[string]string}`; `ingest.Parse(kind string, body []byte) ([]Alert, error)`; `ingest.ErrInvalid`.

- [ ] **Step 1: Teste que falha**

```go
package ingest

import (
	"errors"
	"testing"
)

func TestAlertmanagerAndGrafana(t *testing.T) {
	body := []byte(`{"version":"4","status":"firing","alerts":[
		{"status":"firing","labels":{"alertname":"DiskFull","severity":"critical"},
		 "annotations":{"summary":"Disk full on db01","description":"95% used"},
		 "generatorURL":"http://prom/graph","fingerprint":"abc"},
		{"status":"resolved","labels":{"alertname":"HighCPU"},"annotations":{},"fingerprint":"def"}]}`)
	for _, kind := range []string{"alertmanager", "grafana"} {
		got, err := Parse(kind, body)
		if err != nil || len(got) != 2 {
			t.Fatalf("%s: %v %v", kind, got, err)
		}
		a, b := got[0], got[1]
		if a.DedupKey != "abc" || a.Title != "Disk full on db01" || a.Details != "95% used" || a.Priority != 1 ||
			a.SourceURL != "http://prom/graph" || a.Resolved {
			t.Fatalf("first = %+v", a)
		}
		if b.Title != "HighCPU" || b.Priority != 3 || !b.Resolved {
			t.Fatalf("second = %+v", b)
		}
	}
}

func TestGeneric(t *testing.T) {
	got, err := Parse("generic", []byte(`{"status":"firing","dedupKey":"d1","title":"Disk","priority":2}`))
	if err != nil || got[0].DedupKey != "d1" || got[0].Priority != 2 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestSourceURLMustBeHTTP(t *testing.T) {
	got, _ := Parse("alertmanager", []byte(`{"alerts":[{"status":"firing","labels":{"alertname":"x"},
		"fingerprint":"f","generatorURL":"javascript:alert(1)"}]}`))
	if got[0].SourceURL != "" {
		t.Fatal("unsafe URL kept")
	}
}

func TestInvalid(t *testing.T) {
	for kind, body := range map[string]string{
		"alertmanager": `{"alerts":[]}`,
		"grafana":      `{"alerts":[{"status":"firing"}]}`,
		"generic":      `{"status":"firing","title":"no key"}`,
		"other":        `{}`,
	} {
		if _, err := Parse(kind, []byte(body)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", kind, err)
		}
	}
}
```

- [ ] **Step 2:** `go test ./internal/ingest/` → FAIL.

- [ ] **Step 3: Implementar**

```go
// Package ingest turns what monitoring tools send into alerts.
package ingest

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

var ErrInvalid = errors.New("invalid payload")

type Alert struct {
	DedupKey, Title, Details, SourceURL string
	Priority                            int
	Resolved                            bool
	Labels, Annotations                 map[string]string
}

var severities = map[string]int{"critical": 1, "error": 2, "warning": 3, "info": 4}

const maxBatch = 500

func Parse(kind string, body []byte) ([]Alert, error) {
	switch kind {
	case "alertmanager", "grafana":
		return prometheus(body)
	case "generic":
		return generic(body)
	}
	return nil, ErrInvalid
}

// Grafana's webhook follows the Alertmanager shape.
func prometheus(body []byte) ([]Alert, error) {
	var in struct {
		Alerts []struct {
			Status, Fingerprint, GeneratorURL string
			Labels, Annotations               map[string]string
		}
	}
	if json.Unmarshal(body, &in) != nil || len(in.Alerts) == 0 || len(in.Alerts) > maxBatch {
		return nil, ErrInvalid
	}
	out := make([]Alert, len(in.Alerts))
	for i, a := range in.Alerts {
		title := cmp.Or(a.Annotations["summary"], a.Labels["alertname"])
		if a.Fingerprint == "" || title == "" || (a.Status != "firing" && a.Status != "resolved") {
			return nil, ErrInvalid
		}
		out[i] = Alert{DedupKey: a.Fingerprint, Title: title, Details: a.Annotations["description"],
			SourceURL: safeURL(a.GeneratorURL), Priority: cmp.Or(severities[strings.ToLower(a.Labels["severity"])], 3),
			Resolved: a.Status == "resolved", Labels: a.Labels, Annotations: a.Annotations}
	}
	return out, nil
}

func generic(body []byte) ([]Alert, error) {
	var in struct {
		Status, DedupKey, Title, Details, URL string
		Priority                              int
		Labels                                map[string]string
	}
	if json.Unmarshal(body, &in) != nil || in.DedupKey == "" || in.Priority < 0 || in.Priority > 5 ||
		!slices.Contains([]string{"firing", "resolved"}, in.Status) ||
		(in.Title == "" && in.Status == "firing") {
		return nil, ErrInvalid
	}
	return []Alert{{DedupKey: in.DedupKey, Title: in.Title, Details: in.Details, SourceURL: safeURL(in.URL),
		Priority: cmp.Or(in.Priority, 3), Resolved: in.Status == "resolved", Labels: in.Labels}}, nil
}

// The URL becomes a link in the page, so only web addresses are kept.
func safeURL(u string) string {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	return ""
}
```

- [ ] **Step 4:** `go test -count=1 ./internal/ingest/` → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: parse Alertmanager, Grafana and generic alerts"`

---

### Task 6: Ciclo do alerta e API de entrada e leitura

**Files:**
- Create: `internal/alert/store.go`, `internal/api/ingest.go`, `internal/api/alerts.go`, `internal/api/alerts_test.go`
- Modify: `internal/api/server.go`, `internal/api/respond.go`, `internal/api/api_test.go`, `internal/directory/teams.go`, `cmd/seriema/main.go`

**Interfaces:**
- Consumes: `catalog.Authenticate`, `ingest.Parse`.
- Produces: `alert.NewStore(pool)`; `alert.Alert` (JSON `id, serviceId, serviceName, teamId, teamName, title, details, sourceUrl, status, priority, count, labels, annotations, createdAt, updatedAt`); `alert.Event{Kind, ActorName string; At time.Time}`; `Receive(ctx, serviceID, []ingest.Alert) error`; `List(ctx, status, serviceID string) ([]Alert, error)`; `Get(ctx, id) (Alert, []Event, error)`; `Move(ctx, actorID, id, to string) error` (`to` = `acked`|`closed`); `directory.IsMember(ctx, teamID, userID) (bool, error)`. Rotas: `POST /api/ingest/{kind}`, `GET /api/alerts?status=&service=`, `GET /api/alerts/{id}` → `{alert, events, canAct}`, `POST /api/alerts/{id}/ack`, `POST /api/alerts/{id}/close`.

- [ ] **Step 1: Teste que falha** — `internal/api/alerts_test.go`:

```go
package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func (c *client) ingest(kind, key, body string) int {
	c.t.Helper()
	// No cookie and no CSRF header, like a monitoring tool.
	req, _ := http.NewRequest("POST", c.url+"/api/ingest/"+kind, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Error(err)
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

func (c *client) alerts(query string) []map[string]any {
	c.t.Helper()
	var list []map[string]any
	if err := json.Unmarshal([]byte(c.raw("/api/alerts"+query)), &list); err != nil {
		c.t.Fatal(err)
	}
	return list
}

const firing = `{"status":"firing","dedupKey":"d1","title":"Disk full","priority":2}`
const resolved = `{"status":"resolved","dedupKey":"d1"}`

func TestAlertLifecycle(t *testing.T) {
	a, teamID, serviceID, key := withService(t)
	for _, c := range []struct {
		kind, key, body string
		want            int
	}{
		{"generic", "srm_wrong", firing, 401},
		{"grafana", key, firing, 401}, // the key is for another format
		{"generic", key, `{`, 400},
		{"generic", key, strings.Repeat("x", 2<<20), 413},
		{"generic", key, resolved, 202}, // nothing open: ignored
	} {
		if got := a.ingest(c.kind, c.key, c.body); got != c.want {
			t.Errorf("%s %.20s: %d, want %d", c.kind, c.body, got, c.want)
		}
	}

	// Concurrent repeats become one alert.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if got := a.ingest("generic", key, firing); got != 202 {
				t.Errorf("status %d", got)
			}
		})
	}
	wg.Wait()
	list := a.alerts("")
	if len(list) != 1 || list[0]["count"] != float64(4) || list[0]["status"] != "open" {
		t.Fatalf("list = %v", list)
	}
	url := "/api/alerts/" + list[0]["id"].(string)

	// Open alerts protect the service and the team.
	a.expect(409, "DELETE", "/api/services/"+serviceID, nil)
	a.expect(409, "DELETE", "/api/teams/"+teamID, nil)

	a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	if b.expect(200, "GET", url, nil)["canAct"] != false {
		t.Fatal("outsider can act")
	}
	b.expect(403, "POST", url+"/ack", nil)

	a.expect(204, "POST", url+"/ack", nil)
	a.expect(409, "POST", url+"/ack", nil)
	if a.ingest("generic", key, resolved) != 202 {
		t.Fatal("resolve")
	}
	detail := a.expect(200, "GET", url, nil)
	if detail["alert"].(map[string]any)["status"] != "closed" || len(detail["events"].([]any)) != 3 {
		t.Fatalf("detail = %v", detail)
	}
	a.expect(409, "POST", url+"/close", nil)
	if len(a.alerts("")) != 0 || len(a.alerts("?status=closed")) != 1 {
		t.Fatal("filters")
	}
	// The same key may open a new alert after closing.
	a.ingest("generic", key, firing)
	if len(a.alerts("")) != 1 {
		t.Fatal("not reopened")
	}
}
```

Em `newClient`: `Alerts: alert.NewStore(pool), IngestLimiter: auth.NewLimiter(1000, time.Minute),`.

- [ ] **Step 2:** `go test ./internal/api/` → FAIL.

- [ ] **Step 3: Implementar** `internal/alert/store.go`:

```go
// Package alert keeps the lifecycle of alerts and their timeline.
package alert

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ingest"
)

type Alert struct {
	ID          string            `json:"id"`
	ServiceID   string            `json:"serviceId"`
	ServiceName string            `json:"serviceName"`
	TeamID      string            `json:"teamId"`
	TeamName    string            `json:"teamName"`
	Title       string            `json:"title"`
	Details     string            `json:"details"`
	SourceURL   string            `json:"sourceUrl"`
	Status      string            `json:"status"`
	Priority    int               `json:"priority"`
	Count       int               `json:"count"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}

type Event struct {
	Kind      string    `json:"kind"`
	ActorName string    `json:"actorName"`
	At        time.Time `json:"at"`
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func event(ctx context.Context, tx pgx.Tx, alertID, kind string, actorID any) error {
	_, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind, actor_id) VALUES ($1,$2,$3)", alertID, kind, actorID)
	return err
}

// Receive applies one request from a monitoring tool, all or nothing.
func (s *Store) Receive(ctx context.Context, serviceID string, batch []ingest.Alert) error {
	// A fixed lock order keeps two batches from deadlocking.
	batch = slices.Clone(batch)
	slices.SortStableFunc(batch, func(a, b ingest.Alert) int { return strings.Compare(a.DedupKey, b.DedupKey) })
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, a := range batch {
			if err := receive(ctx, tx, serviceID, a); err != nil {
				return err
			}
		}
		return nil
	}))
}

func receive(ctx context.Context, tx pgx.Tx, serviceID string, a ingest.Alert) error {
	var id string
	if a.Resolved {
		err := tx.QueryRow(ctx, `UPDATE alerts SET status = 'closed', updated_at = now()
			WHERE service_id = $1 AND dedup_key = $2 AND status <> 'closed' RETURNING id`,
			serviceID, a.DedupKey).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return event(ctx, tx, id, "resolved", nil)
	}
	if a.Labels == nil {
		a.Labels = map[string]string{}
	}
	if a.Annotations == nil {
		a.Annotations = map[string]string{}
	}
	var created bool
	// xmax is zero only on a row this statement inserted.
	err := tx.QueryRow(ctx, `INSERT INTO alerts
		(service_id, dedup_key, title, details, labels, annotations, source_url, priority)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (service_id, dedup_key) WHERE status <> 'closed' DO UPDATE SET
			title = excluded.title, details = excluded.details, labels = excluded.labels,
			annotations = excluded.annotations, source_url = excluded.source_url,
			priority = excluded.priority, count = alerts.count + 1, updated_at = now()
		RETURNING id, (xmax = 0)`,
		serviceID, a.DedupKey, a.Title, a.Details, a.Labels, a.Annotations, a.SourceURL, a.Priority).Scan(&id, &created)
	if err != nil || !created {
		return err
	}
	return event(ctx, tx, id, "opened", nil)
}

const selectAlerts = `SELECT a.id, a.service_id, s.name, s.team_id, t.name, a.title, a.details, a.source_url,
	a.status, a.priority, a.count, a.labels, a.annotations, a.created_at, a.updated_at
	FROM alerts a JOIN services s ON s.id = a.service_id JOIN teams t ON t.id = s.team_id`

func scan(row pgx.CollectableRow) (Alert, error) {
	var a Alert
	return a, row.Scan(&a.ID, &a.ServiceID, &a.ServiceName, &a.TeamID, &a.TeamName, &a.Title, &a.Details,
		&a.SourceURL, &a.Status, &a.Priority, &a.Count, &a.Labels, &a.Annotations, &a.CreatedAt, &a.UpdatedAt)
}

// List returns the newest 200. An empty status means not closed.
func (s *Store) List(ctx context.Context, status, serviceID string) ([]Alert, error) {
	rows, err := s.pool.Query(ctx, selectAlerts+`
		WHERE (($1 = '' AND a.status <> 'closed') OR a.status = $1)
		AND ($2 = '' OR a.service_id::text = $2)
		ORDER BY a.created_at DESC LIMIT 200`, status, serviceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *Store) Get(ctx context.Context, id string) (Alert, []Event, error) {
	rows, err := s.pool.Query(ctx, selectAlerts+" WHERE a.id = $1", id)
	if err != nil {
		return Alert{}, nil, err
	}
	a, err := pgx.CollectExactlyOneRow(rows, scan)
	if err != nil {
		return Alert{}, nil, directory.Translate(err)
	}
	rows, err = s.pool.Query(ctx, `SELECT e.kind, coalesce(u.name, ''), e.created_at
		FROM alert_events e LEFT JOIN users u ON u.id = e.actor_id WHERE e.alert_id = $1 ORDER BY e.id`, id)
	if err != nil {
		return Alert{}, nil, err
	}
	events, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) {
		var e Event
		return e, row.Scan(&e.Kind, &e.ActorName, &e.At)
	})
	return a, events, err
}

// Move acknowledges an open alert or closes one that is not closed.
func (s *Store) Move(ctx context.Context, actorID, id, to string) error {
	from := []string{"open"}
	if to == "closed" {
		from = []string{"open", "acked"}
	}
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE alerts SET status = $2, updated_at = now() WHERE id = $1 AND status = ANY($3)",
			id, to, from)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrConflict
		}
		if err := event(ctx, tx, id, to, actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, to, "alert", id)
	}))
}
```

`directory/teams.go`:

```go
func (s *Store) IsMember(ctx context.Context, teamID, userID string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2)",
		teamID, userID).Scan(&ok)
	return ok, err
}
```

`internal/api/ingest.go`:

```go
package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ingest"
)

func (s *server) receive(w http.ResponseWriter, r *http.Request) error {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return errUnauthorized
	}
	serviceID, kind, err := s.Services.Authenticate(r.Context(), key)
	if errors.Is(err, directory.ErrNotFound) || (err == nil && kind != r.PathValue("kind")) {
		return errUnauthorized
	}
	if err != nil {
		return err
	}
	if !s.IngestLimiter.Allow(key) {
		return errTooMany
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errTooLarge
	}
	if err != nil {
		return errInvalid
	}
	alerts, err := ingest.Parse(kind, body)
	if err != nil {
		return errInvalid
	}
	if err := s.Alerts.Receive(r.Context(), serviceID, alerts); err != nil {
		return err
	}
	w.WriteHeader(202)
	return nil
}
```

`internal/api/alerts.go`:

```go
package api

import (
	"net/http"
	"slices"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) listAlerts(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	status, service := r.URL.Query().Get("status"), r.URL.Query().Get("service")
	if !slices.Contains([]string{"", "open", "acked", "closed"}, status) ||
		(service != "" && !uuidPattern.MatchString(service)) {
		return errInvalid
	}
	list, err := s.Alerts.List(r.Context(), status, service)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) alertInPath(r *http.Request, me directory.User) (a alert.Alert, events []alert.Event, canAct bool, err error) {
	id, err := pathID(r, "id")
	if err != nil {
		return
	}
	if a, events, err = s.Alerts.Get(r.Context(), id); err != nil {
		return
	}
	if canAct = me.Role == "admin"; !canAct {
		canAct, err = s.Store.IsMember(r.Context(), a.TeamID, me.ID)
	}
	return
}

func (s *server) getAlert(w http.ResponseWriter, r *http.Request, me directory.User) error {
	a, events, canAct, err := s.alertInPath(r, me)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"alert": a, "events": events, "canAct": canAct})
	return nil
}

func (s *server) moveAlert(to string) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		a, _, canAct, err := s.alertInPath(r, me)
		if err != nil {
			return err
		}
		if !canAct {
			return errForbidden
		}
		if err := s.Alerts.Move(r.Context(), me.ID, a.ID, to); err != nil {
			return err
		}
		w.WriteHeader(204)
		return nil
	}
}
```

`server.go`: campos `Alerts *alert.Store`, `IngestLimiter *auth.Limiter`; rotas:

```go
	public("POST /api/ingest/{kind}", s.receive)
	signedIn("GET /api/alerts", s.listAlerts)
	signedIn("GET /api/alerts/{id}", s.getAlert)
	signedIn("POST /api/alerts/{id}/ack", s.moveAlert("acked"))
	signedIn("POST /api/alerts/{id}/close", s.moveAlert("closed"))
```

e, em `csrf`, a entrada de alertas é isenta (autentica por token, não por cookie):

```go
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead ||
			strings.HasPrefix(r.URL.Path, "/api/ingest/")
```

`respond.go`: `errTooLarge = apiError{413, "too_large"}`. `main.go`: `Alerts: alert.NewStore(pool), IngestLimiter: auth.NewLimiter(600, time.Minute)`.

- [ ] **Step 4:** `go vet ./... && go test -count=1 -race ./...` → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: receive, deduplicate and acknowledge alerts"`

---

### Task 7: Tela de Configurações (Geral e Providers)

**Files:**
- Create: `web/src/pages/Settings.tsx`, `web/src/components/GeneralSettings.tsx`, `web/src/components/Providers.tsx`
- Modify: `web/src/api.ts`, `web/src/App.tsx`, `web/src/components/Layout.tsx`, `web/src/styles.css`, `web/src/locales/{en,pt-BR,es}.json`, `web/e2e/basics.spec.ts`

**Interfaces:**
- Consumes: rotas da Task 3.
- Produces: rota `/settings/:tab?` (`general` é o índice; `providers`; `integrations` na Task 8); tipos `General`, `Provider`, `ProviderKind` em `api.ts`.

- [ ] **Step 1: Teste de navegador que falha** — em `basics.spec.ts`, antes do trecho do Perfil no final:

```ts
  await page.getByRole('link', { name: 'Configurações', exact: true }).click()
  await page.getByLabel('Nome da organização').fill('Acme')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByRole('status')).toHaveText('Salvo')

  await page.getByRole('link', { name: 'Providers' }).click()
  const webhook = page.getByRole('article', { name: 'Webhook' })
  await webhook.getByRole('button', { name: 'Configurar' }).click()
  await dialog.getByLabel('URL').fill('http://127.0.0.1:9/hook')
  await dialog.getByLabel('Chave de assinatura').fill('k1')
  await dialog.getByRole('button', { name: 'Salvar' }).click()
  await expect(webhook).toContainText('Ligado')
  await webhook.getByRole('button', { name: 'Enviar teste' }).click()
  await dialog.getByRole('button', { name: 'Enviar', exact: true }).click()
  await expect(dialog.getByRole('alert')).toContainText('connect')
  await dialog.getByRole('button', { name: 'Fechar' }).click()
```

(a porta 9 não escuta: o teste confere que a falha aparece). A cópia de teste precisa de `SERIEMA_SECRET_KEY` (Task 10).

- [ ] **Step 2:** rodar o e2e na cópia descartável → FAIL (link "Configurações" não existe).

- [ ] **Step 3: Implementar**

`api.ts`:

```ts
export type General = { organization: string; publicUrl: string; language: string; timezone: string }
export type ProviderKind = 'slack' | 'telegram' | 'smtp' | 'webhook'
export type ProviderConfig = { host?: string; port?: number; tls?: string; user?: string; from?: string; url?: string }
export type Provider = { kind: ProviderKind; enabled: boolean; config: ProviderConfig; hasSecret: boolean; testedAt: string | null; lastError: string }
```

`pages/Settings.tsx`:

```tsx
import { useTranslation } from 'react-i18next'
import { Navigate, NavLink, useParams } from 'react-router-dom'
import type { User } from '../api'
import { GeneralSettings } from '../components/GeneralSettings'
import { Providers } from '../components/Providers'

export function Settings({ me }: { me: User }) {
  const { t } = useTranslation()
  const { tab } = useParams()
  if (me.role !== 'admin') return <Navigate to="/on-call" replace />
  if (tab && tab !== 'providers') return <Navigate to="/settings" replace />
  return (
    <>
      <header className="team-head">
        <h1>{t('nav.settings')}</h1>
        <nav className="tabs" aria-label={t('nav.settings')}>
          <NavLink to="/settings" end>{t('settings.general')}</NavLink>
          <NavLink to="/settings/providers">{t('settings.providers')}</NavLink>
        </nav>
      </header>
      {tab === 'providers' ? <Providers /> : <GeneralSettings />}
    </>
  )
}
```

`components/GeneralSettings.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type General } from '../api'
import { languages } from '../i18n'
import { ErrorText, Field } from './Field'
import { Select } from './Select'

const zones = Intl.supportedValuesOf('timeZone')

export function GeneralSettings() {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [general, setGeneral] = useState<General>()
  const [saved, setSaved] = useState(false)
  useEffect(() => { void run(async () => setGeneral(await api<General>('GET', '/settings'))) }, [])
  if (!general) return <ErrorText code={error} />

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const body = Object.fromEntries(new FormData(e.currentTarget))
    setSaved(await run(() => api('PUT', '/settings', body)))
  }
  return (
    <section className="settings">
      <form onSubmit={(e) => void save(e)}>
        <Field label={t('settings.organization')} name="organization" defaultValue={general.organization} />
        <Field label={t('settings.publicUrl')} hint={t('settings.publicUrlHint')} name="publicUrl" type="url"
          required={false} defaultValue={general.publicUrl} />
        <Select label={t('field.language')} name="language" defaultValue={general.language}
          options={languages.map((l) => ({ value: l.code, label: l.name }))} />
        <Select label={t('field.timezone')} name="timezone" defaultValue={general.timezone}
          options={[...new Set(['UTC', general.timezone, ...zones])].map((z) => ({ value: z, label: z }))} />
        <ErrorText code={error} />
        {saved && <p role="status">{t('profile.saved')}</p>}
        <button>{t('action.save')}</button>
      </form>
    </section>
  )
}
```

`components/Providers.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type Provider, type ProviderKind } from '../api'
import { ErrorText, Field } from './Field'
import { Modal } from './Modal'
import { Select } from './Select'

const names: Record<ProviderKind, string> = { slack: 'Slack', telegram: 'Telegram', smtp: 'SMTP', webhook: 'Webhook' }
type List = { providers: Provider[]; canStoreSecrets: boolean }
type Open = { provider: Provider; mode: 'edit' | 'test' }

export function Providers() {
  const { t, i18n } = useTranslation()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<List>()
  const [open, setOpen] = useState<Open>()
  const [result, setResult] = useState<{ ok: boolean; error: string }>()
  const load = () => run(async () => setList(await api<List>('GET', '/providers')))
  useEffect(() => { void load() }, [])
  if (!list) return <ErrorText code={error} />

  function show(next?: Open) {
    clear()
    setResult(undefined)
    setOpen(next)
  }
  async function save(e: FormEvent<HTMLFormElement>, p: Provider) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    const text = (k: string) => String(form.get(k) ?? '')
    const config = p.kind === 'smtp'
      ? { host: text('host'), port: Number(text('port')), tls: text('tls'), user: text('user'), from: text('from') }
      : p.kind === 'webhook' ? { url: text('url') } : {}
    const body = { enabled: form.has('enabled'), config, secret: text('secret') }
    if (await run(() => api('PUT', `/providers/${p.kind}`, body))) {
      show()
      await load()
    }
  }
  async function test(e: FormEvent<HTMLFormElement>, p: Provider) {
    e.preventDefault()
    setResult(undefined)
    const to = String(new FormData(e.currentTarget).get('to') ?? '')
    await run(async () => setResult(await api<{ ok: boolean; error: string }>('POST', `/providers/${p.kind}/test`, { to })))
    await load()
  }
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const state = (p: Provider) => (!p.testedAt && !p.hasSecret && !Object.keys(p.config).length
    ? 'unconfigured' : p.enabled ? 'on' : 'off')

  return (
    <>
      {!list.canStoreSecrets && <p role="alert" className="error notice">{t('error.no_secret_key')}</p>}
      <div className="providers">
        {list.providers.map((p) => (
          <article key={p.kind} aria-label={names[p.kind]}>
            <header><h2>{names[p.kind]}</h2><span className="tag">{t(`provider.${state(p)}`)}</span></header>
            <p className="hint">{t(`provider.about_${p.kind}`)}</p>
            {p.testedAt && <p className={p.lastError ? 'error' : 'hint'}>
              {p.lastError || t('provider.testOk', { time: when.format(new Date(p.testedAt)) })}</p>}
            <div className="actions">
              <button className="quiet" onClick={() => show({ provider: p, mode: 'edit' })}>{t('provider.configure')}</button>
              {state(p) !== 'unconfigured' && (
                <button className="quiet" onClick={() => show({ provider: p, mode: 'test' })}>{t('provider.test')}</button>
              )}
            </div>
          </article>
        ))}
      </div>

      {open?.mode === 'edit' && (
        <Modal title={names[open.provider.kind]} onClose={() => show()}>
          <form onSubmit={(e) => void save(e, open.provider)}>
            {open.provider.kind === 'smtp' && (
              <>
                <Field label={t('provider.host')} name="host" defaultValue={open.provider.config.host} />
                <Field label={t('provider.port')} name="port" type="number" min={1} max={65535}
                  defaultValue={open.provider.config.port ?? 587} />
                <Select label={t('provider.tls')} name="tls" defaultValue={open.provider.config.tls ?? 'starttls'}
                  options={[{ value: 'starttls', label: 'STARTTLS' }, { value: 'tls', label: 'TLS' },
                    { value: 'none', label: t('provider.noTls') }]} />
                <Field label={t('provider.user')} name="user" required={false} autoComplete="off"
                  defaultValue={open.provider.config.user} />
                <Field label={t('provider.from')} name="from" type="email" defaultValue={open.provider.config.from} />
              </>
            )}
            {open.provider.kind === 'webhook' && (
              <Field label="URL" name="url" type="url" defaultValue={open.provider.config.url} />
            )}
            <Field label={t(`provider.secret_${open.provider.kind}`)} name="secret" type="password" required={false}
              autoComplete="new-password" hint={open.provider.hasSecret ? t('provider.keepSecret') : undefined} />
            <label className="pick">
              <input type="checkbox" name="enabled" defaultChecked={state(open.provider) === 'unconfigured' || open.provider.enabled} />
              {t('provider.enabled')}
            </label>
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => show()}>{t('action.cancel')}</button>
              <button>{t('action.save')}</button>
            </div>
          </form>
        </Modal>
      )}

      {open?.mode === 'test' && (
        <Modal title={t('provider.test')} subtitle={names[open.provider.kind]} onClose={() => show()}>
          <form onSubmit={(e) => void test(e, open.provider)}>
            {open.provider.kind !== 'webhook' && (
              <Field label={t(`provider.to_${open.provider.kind}`)} name="to"
                type={open.provider.kind === 'smtp' ? 'email' : 'text'} />
            )}
            <ErrorText code={error} />
            {result?.ok && <p role="status">{t('provider.sent')}</p>}
            {result && !result.ok && <p role="alert" className="error">{result.error}</p>}
            <div className="form-actions"><button>{t('provider.send')}</button></div>
          </form>
        </Modal>
      )}
    </>
  )
}
```

`App.tsx`: `import { Settings } from './pages/Settings'` e `<Route path="/settings/:tab?" element={<Settings me={state.user} />} />`.
`Layout.tsx`, depois de Pessoas: `{me.role === 'admin' && <NavLink to="/settings"><Icon name="settings" />{t('nav.settings')}</NavLink>}`.

`styles.css`:

```css
.providers { display: grid; grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr)); gap: .9rem; padding: 1.2rem 1.7rem; }
.providers article { display: grid; align-content: start; gap: .6rem; min-width: 0; padding: 1rem; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; }
.providers header { display: flex; justify-content: space-between; align-items: center; gap: .5rem; }
.providers h2 { margin: 0; font-size: 1.05rem; }
.providers p { margin: 0; overflow-wrap: anywhere; }
.actions { display: flex; flex-wrap: wrap; gap: .5rem; }
.notice { margin: 1.2rem 1.7rem 0; }
label.pick { display: flex; align-items: center; gap: .7rem; cursor: pointer; }
label.pick input[type="checkbox"] { width: 1.1rem; height: 1.1rem; min-height: 0; margin: 0; padding: 0; accent-color: var(--accent); }
@media (max-width: 760px) { .providers { padding-inline: 1rem; } }
```

Traduções (os três arquivos):

| chave | en | pt-BR | es |
|---|---|---|---|
| `nav.settings` | Settings | Configurações | Configuración |
| `settings.general` | General | Geral | General |
| `settings.providers` | Providers | Providers | Proveedores |
| `settings.organization` | Organization name | Nome da organização | Nombre de la organización |
| `settings.publicUrl` | Public URL | URL pública | URL pública |
| `settings.publicUrlHint` | Address people use to open Seriema. | Endereço que as pessoas usam para abrir o Seriema. | Dirección que las personas usan para abrir Seriema. |
| `provider.on` | On | Ligado | Activado |
| `provider.off` | Off | Desligado | Desactivado |
| `provider.unconfigured` | Not configured | Não configurado | Sin configurar |
| `provider.about_slack` | Messages to Slack channels. | Mensagens em canais do Slack. | Mensajes en canales de Slack. |
| `provider.about_telegram` | Messages from a Telegram bot. | Mensagens por um bot do Telegram. | Mensajes de un bot de Telegram. |
| `provider.about_smtp` | E-mail through your own server. | E-mail pelo seu servidor. | Correo por su propio servidor. |
| `provider.about_webhook` | Signed HTTP calls to your system. | Chamadas HTTP assinadas para o seu sistema. | Llamadas HTTP firmadas a su sistema. |
| `provider.configure` | Configure | Configurar | Configurar |
| `provider.enabled` | Provider on | Provider ligado | Proveedor activado |
| `provider.test` | Send test | Enviar teste | Enviar prueba |
| `provider.send` | Send | Enviar | Enviar |
| `provider.sent` | Message sent. | Mensagem enviada. | Mensaje enviado. |
| `provider.testOk` | Tested successfully on {{time}} | Testado com sucesso em {{time}} | Probado con éxito el {{time}} |
| `provider.host` | Server | Servidor | Servidor |
| `provider.port` | Port | Porta | Puerto |
| `provider.tls` | Encryption | Criptografia | Cifrado |
| `provider.noTls` | None | Nenhuma | Ninguno |
| `provider.user` | User | Usuário | Usuario |
| `provider.from` | Sender | Remetente | Remitente |
| `provider.secret_slack` | Bot token | Token do bot | Token del bot |
| `provider.secret_telegram` | Bot token | Token do bot | Token del bot |
| `provider.secret_smtp` | Password | Senha | Contraseña |
| `provider.secret_webhook` | Signing key | Chave de assinatura | Clave de firma |
| `provider.keepSecret` | Already set. Leave empty to keep it. | Já configurado. Deixe vazio para manter. | Ya configurado. Déjelo vacío para conservarlo. |
| `provider.to_slack` | Channel | Canal | Canal |
| `provider.to_telegram` | Chat ID | ID do chat | ID del chat |
| `provider.to_smtp` | Recipient e-mail | E-mail de destino | Correo de destino |
| `error.no_secret_key` | Set SERIEMA_SECRET_KEY on the server to save secrets. | Defina SERIEMA_SECRET_KEY no servidor para salvar segredos. | Defina SERIEMA_SECRET_KEY en el servidor para guardar secretos. |
| `error.secret_required` | Enter the secret again. | Digite o segredo novamente. | Ingrese el secreto de nuevo. |

- [ ] **Step 4:** `cd web && yarn test && yarn build`; e2e na cópia descartável → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: add settings page with general and provider tabs"`

---

### Task 8: Aba Integrações e API Keys

**Files:**
- Create: `web/src/components/Integrations.tsx`, `web/src/snippet.ts`, `web/src/snippet.test.ts`
- Modify: `web/src/api.ts`, `web/src/pages/Settings.tsx`, `web/src/styles.css`, locales, `web/e2e/basics.spec.ts`

**Interfaces:**
- Consumes: rotas da Task 4; `/api/teams`.
- Produces: `snippet(kind, base, key): string`.

- [ ] **Step 1: Testes que falham**

`web/src/snippet.test.ts`:

```ts
import { describe, expect, it } from 'vitest'
import { snippet } from './snippet'

describe('snippet', () => {
  it.each(['alertmanager', 'grafana', 'generic'] as const)('%s points at its endpoint with the key', (kind) => {
    const text = snippet(kind, 'https://oncall.example.com/', 'srm_abc')
    expect(text).toContain(`https://oncall.example.com/api/ingest/${kind}`)
    expect(text).toContain('srm_abc')
  })
})
```

Em `basics.spec.ts`, depois do bloco de providers:

```ts
  await page.getByRole('link', { name: 'Integrações' }).click()
  await page.getByRole('button', { name: 'Novo serviço' }).click()
  await dialog.getByLabel('Nome').fill('pagamentos')
  await dialog.getByRole('combobox', { name: 'Time' }).click()
  await page.getByRole('option', { name: 'Plataforma' }).click()
  await dialog.getByRole('button', { name: 'Salvar' }).click()
  const service = page.getByRole('article', { name: 'pagamentos' })
  await service.getByRole('button', { name: 'Nova chave' }).click()
  await dialog.getByLabel('Nome').fill('prometheus')
  await dialog.getByRole('button', { name: 'Criar chave' }).click()
  const key = (await dialog.getByTestId('new-key').textContent())!
  await dialog.getByRole('button', { name: 'Fechar' }).click()
  const sent = await page.request.post('/api/ingest/alertmanager', {
    headers: { Authorization: `Bearer ${key}` },
    data: { alerts: [{ status: 'firing', fingerprint: 'e2e', labels: { alertname: 'DiscoCheio', severity: 'critical' } }] },
  })
  expect(sent.status()).toBe(202)
```

- [ ] **Step 2:** `cd web && yarn test` → FAIL (`Cannot find module './snippet'`).

- [ ] **Step 3: Implementar**

`web/src/snippet.ts`:

```ts
export type KeyKind = 'alertmanager' | 'grafana' | 'generic'

/** What to paste into the tool that will send alerts. */
export function snippet(kind: KeyKind, base: string, key: string): string {
  const url = `${base.replace(/\/+$/, '')}/api/ingest/${kind}`
  if (kind === 'alertmanager') {
    return `receivers:
  - name: seriema
    webhook_configs:
      - url: ${url}
        send_resolved: true
        http_config:
          authorization:
            credentials: ${key}`
  }
  if (kind === 'grafana') {
    return `Contact point: Webhook
URL: ${url}
Authorization Header - Scheme: Bearer
Authorization Header - Credentials: ${key}`
  }
  return `curl -X POST ${url} \\
  -H 'Authorization: Bearer ${key}' \\
  -d '{"status":"firing","dedupKey":"test","title":"Test alert","priority":3}'`
}
```

`api.ts`:

```ts
export type ApiKey = { id: string; name: string; kind: 'alertmanager' | 'grafana' | 'generic'; last4: string; createdAt: string; lastUsedAt: string | null }
export type Service = { id: string; teamId: string; teamName: string; name: string; description: string; keys: ApiKey[] }
```

`components/Integrations.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type ApiKey, type General, type Service, type Team } from '../api'
import { snippet, type KeyKind } from '../snippet'
import { ErrorText, Field } from './Field'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { Select } from './Select'

const kinds: Record<KeyKind, string> = { alertmanager: 'Alertmanager', grafana: 'Grafana', generic: 'Webhook' }
type Open = { kind: 'service'; service?: Service } | { kind: 'key'; service: Service }

export function Integrations() {
  const { t, i18n } = useTranslation()
  const { error, run, clear } = useAsync()
  const [services, setServices] = useState<Service[]>()
  const [teams, setTeams] = useState<Team[]>([])
  const [base, setBase] = useState(location.origin)
  const [open, setOpen] = useState<Open>()
  const [created, setCreated] = useState<{ key: string; kind: KeyKind }>()
  const load = () => run(async () => {
    setServices(await api<Service[]>('GET', '/services'))
    setTeams(await api<Team[]>('GET', '/teams'))
    setBase((await api<General>('GET', '/settings')).publicUrl || location.origin)
  })
  useEffect(() => { void load() }, [])
  if (!services) return <ErrorText code={error} />

  function show(next?: Open) {
    clear()
    setCreated(undefined)
    setOpen(next)
  }
  async function change(action: () => Promise<unknown>) {
    const ok = await run(action)
    if (ok) await load()
    return ok
  }
  async function saveService(e: FormEvent<HTMLFormElement>, service?: Service) {
    e.preventDefault()
    const body = Object.fromEntries(new FormData(e.currentTarget))
    if (await change(() => service ? api('PATCH', `/services/${service.id}`, body) : api('POST', '/services', body))) show()
  }
  async function createKey(e: FormEvent<HTMLFormElement>, service: Service) {
    e.preventDefault()
    const body = Object.fromEntries(new FormData(e.currentTarget)) as { name: string; kind: KeyKind }
    await change(async () => {
      const res = await api<{ key: string }>('POST', `/services/${service.id}/keys`, body)
      setCreated({ key: res.key, kind: body.kind })
    })
  }
  function revoke(k: ApiKey) {
    if (window.confirm(t('keys.confirmRevoke', { name: k.name }))) void change(() => api('DELETE', `/keys/${k.id}`))
  }
  function remove(s: Service) {
    if (window.confirm(t('services.confirmDelete', { name: s.name }))) void change(() => api('DELETE', `/services/${s.id}`))
  }
  const day = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })

  return (
    <>
      <div className="tools">
        <button disabled={teams.length === 0} onClick={() => show({ kind: 'service' })}>
          <Icon name="plus" />{t('services.new')}
        </button>
      </div>
      {!open && <ErrorText code={error} />}
      {services.length === 0 && <p className="empty">{t('services.empty')}</p>}
      <div className="services">
        {services.map((s) => (
          <article key={s.id} aria-label={s.name}>
            <header>
              <div><h2>{s.name}</h2><p className="hint">{s.teamName}</p></div>
              <div className="actions">
                <button className="quiet" onClick={() => show({ kind: 'key', service: s })}>{t('keys.new')}</button>
                <button className="quiet" onClick={() => show({ kind: 'service', service: s })}>{t('services.edit')}</button>
                <button className="quiet" onClick={() => remove(s)}>{t('services.delete')}</button>
              </div>
            </header>
            <ul>
              {s.keys.map((k) => (
                <li key={k.id}>
                  <strong>{k.name}</strong>
                  <span className="tag">{kinds[k.kind]}</span>
                  <code>srm_…{k.last4}</code>
                  <small>{k.lastUsedAt ? t('keys.lastUsed', { time: day.format(new Date(k.lastUsedAt)) }) : t('keys.neverUsed')}</small>
                  <button className="quiet" onClick={() => revoke(k)}>{t('keys.revoke')}</button>
                </li>
              ))}
            </ul>
          </article>
        ))}
      </div>

      {open?.kind === 'service' && (
        <Modal title={open.service ? t('services.edit') : t('services.new')} onClose={() => show()}>
          <form onSubmit={(e) => void saveService(e, open.service)}>
            <Field label={t('field.name')} name="name" defaultValue={open.service?.name} />
            <Field label={t('field.description')} name="description" required={false} defaultValue={open.service?.description} />
            {!open.service && (
              <Select label={t('oncall.team')} name="teamId" defaultValue={teams[0]?.id}
                options={teams.map((team) => ({ value: team.id, label: team.name }))} />
            )}
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => show()}>{t('action.cancel')}</button>
              <button>{t('action.save')}</button>
            </div>
          </form>
        </Modal>
      )}

      {open?.kind === 'key' && (
        <Modal title={t('keys.new')} subtitle={open.service.name} onClose={() => show()}>
          {created ? (
            <>
              <p>{t('keys.copyNow')}</p>
              <code className="secret" data-testid="new-key">{created.key}</code>
              <pre className="snippet">{snippet(created.kind, base, created.key)}</pre>
              <div className="form-actions">
                <button type="button" className="quiet"
                  onClick={() => void navigator.clipboard.writeText(snippet(created.kind, base, created.key))}>
                  {t('keys.copy')}
                </button>
              </div>
            </>
          ) : (
            <form onSubmit={(e) => void createKey(e, open.service)}>
              <Field label={t('field.name')} name="name" />
              <Select label={t('keys.kind')} name="kind" defaultValue="alertmanager"
                options={Object.entries(kinds).map(([value, label]) => ({ value, label }))} />
              <ErrorText code={error} />
              <div className="form-actions"><button>{t('keys.create')}</button></div>
            </form>
          )}
        </Modal>
      )}
    </>
  )
}
```

`Settings.tsx`: aceitar `tab === 'integrations'` no guard (`if (tab && tab !== 'providers' && tab !== 'integrations')`), acrescentar `<NavLink to="/settings/integrations">{t('settings.integrations')}</NavLink>` e renderizar `tab === 'integrations' ? <Integrations /> : tab === 'providers' ? <Providers /> : <GeneralSettings />`.

`styles.css`:

```css
.services { display: grid; gap: .9rem; padding: 1.2rem 1.7rem; }
.services article { min-width: 0; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; }
.services header { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: .6rem; padding: .8rem 1rem; }
.services h2 { margin: 0; font-size: 1.05rem; }
.services header p { margin: 0; }
.services ul { list-style: none; margin: 0; padding: 0; }
.services li { display: flex; flex-wrap: wrap; align-items: center; gap: .4rem .9rem; padding: .6rem 1rem; border-top: 1px solid var(--line); }
.services li button { margin-left: auto; }
.secret, .snippet { display: block; padding: .7rem; border: 1px solid var(--line); border-radius: 8px; overflow: auto; user-select: all; }
.secret { overflow-wrap: anywhere; }
@media (max-width: 760px) { .services { padding-inline: 1rem; } }
```

Traduções:

| chave | en | pt-BR | es |
|---|---|---|---|
| `settings.integrations` | Integrations | Integrações | Integraciones |
| `services.new` | New service | Novo serviço | Nuevo servicio |
| `services.edit` | Edit | Editar | Editar |
| `services.delete` | Delete | Excluir | Eliminar |
| `services.empty` | No services yet. Create a team, then a service. | Nenhum serviço ainda. Crie um time e depois um serviço. | Aún no hay servicios. Cree un equipo y luego un servicio. |
| `services.confirmDelete` | Delete {{name}}, its keys and its closed alerts? | Excluir {{name}}, suas chaves e alertas fechados? | ¿Eliminar {{name}}, sus claves y alertas cerradas? |
| `keys.new` | New key | Nova chave | Nueva clave |
| `keys.create` | Create key | Criar chave | Crear clave |
| `keys.kind` | Source | Origem | Origen |
| `keys.copy` | Copy configuration | Copiar configuração | Copiar configuración |
| `keys.copyNow` | Copy it now. The key will not be shown again. | Copie agora. A chave não será mostrada de novo. | Cópiela ahora. La clave no se mostrará de nuevo. |
| `keys.revoke` | Revoke | Revogar | Revocar |
| `keys.confirmRevoke` | Revoke {{name}}? Whatever uses it stops sending alerts. | Revogar {{name}}? Quem usa essa chave deixa de enviar alertas. | ¿Revocar {{name}}? Quien la use dejará de enviar alertas. |
| `keys.lastUsed` | Last used {{time}} | Último uso {{time}} | Último uso {{time}} |
| `keys.neverUsed` | Never used | Nunca usada | Nunca usada |
| `error.has_open_alerts` | Close the open alerts first. | Feche os alertas abertos primeiro. | Cierre primero las alertas abiertas. |

- [ ] **Step 4:** `yarn test && yarn build`; e2e → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: manage services and API keys in settings"`

---

### Task 9: Telas de Alertas

**Files:**
- Create: `web/src/pages/Alerts.tsx`, `web/src/pages/AlertDetail.tsx`
- Modify: `web/src/api.ts`, `web/src/App.tsx`, `web/src/components/Layout.tsx`, `web/src/components/Icon.tsx`, `web/src/styles.css`, locales, `web/e2e/basics.spec.ts`

**Interfaces:**
- Consumes: rotas da Task 6.

- [ ] **Step 1: Teste que falha** — em `basics.spec.ts`, logo depois do envio do alerta:

```ts
  await page.getByRole('link', { name: 'Alertas' }).click()
  await page.getByRole('link', { name: 'DiscoCheio' }).click()
  await page.getByRole('button', { name: 'Reconhecer' }).click()
  await expect(page.getByRole('main')).toContainText('Reconhecido')
  await page.getByRole('button', { name: 'Fechar alerta' }).click()
  await expect(page.getByRole('button', { name: 'Fechar alerta' })).toBeHidden()
```

- [ ] **Step 2:** e2e → FAIL (link "Alertas" não existe).

- [ ] **Step 3: Implementar**

`api.ts`:

```ts
export type AlertStatus = 'open' | 'acked' | 'closed'
export type Alert = { id: string; serviceId: string; serviceName: string; teamId: string; teamName: string; title: string; details: string; sourceUrl: string; status: AlertStatus; priority: number; count: number; labels: Record<string, string>; annotations: Record<string, string>; createdAt: string; updatedAt: string }
export type AlertEvent = { kind: 'opened' | 'acked' | 'closed' | 'resolved'; actorName: string; at: string }
```

`pages/Alerts.tsx`:

```tsx
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Alert } from '../api'
import { ErrorText } from '../components/Field'
import { Select } from '../components/Select'

export function Alerts() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [status, setStatus] = useState('')
  const [service, setService] = useState('')
  const [alerts, setAlerts] = useState<Alert[]>()

  useEffect(() => {
    let current = true
    const load = () => void run(async () => {
      const list = await api<Alert[]>('GET', `/alerts?status=${status}`)
      if (current) setAlerts(list)
    })
    load()
    const timer = setInterval(load, 10_000)
    return () => { current = false; clearInterval(timer) }
  }, [status])

  // The filter offers the services that appear in the list.
  const services = [...new Map((alerts ?? []).map((a) => [a.serviceId, a.serviceName]))]
  const shown = (alerts ?? []).filter((a) => !service || a.serviceId === service)
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })

  return (
    <>
      <header className="page-head"><h1>{t('nav.alerts')}</h1></header>
      <div className="tools">
        <Select label={t('alerts.status')} hideLabel value={status} onChange={setStatus}
          options={[{ value: '', label: t('alerts.active') },
            ...(['open', 'acked', 'closed'] as const).map((value) => ({ value, label: t(`alerts.${value}`) }))]} />
        <Select label={t('alerts.service')} hideLabel value={service} onChange={setService}
          options={[{ value: '', label: t('alerts.allServices') }, ...services.map(([value, label]) => ({ value, label }))]} />
      </div>
      <ErrorText code={error} />
      {alerts && shown.length === 0 && <p className="empty">{t('alerts.empty')}</p>}
      <ul className="alerts">
        {shown.map((a) => (
          <li key={a.id}>
            <span className={`priority p${a.priority}`}>P{a.priority}</span>
            <div>
              <Link to={`/alerts/${a.id}`}>{a.title}</Link>
              <small>{a.serviceName} · {a.teamName} · {when.format(new Date(a.createdAt))}</small>
            </div>
            {a.count > 1 && <span className="badge" title={t('alerts.times')}>×{a.count}</span>}
            <span className={`tag ${a.status}`}>{t(`alerts.${a.status}`)}</span>
          </li>
        ))}
      </ul>
    </>
  )
}
```

`pages/AlertDetail.tsx`:

```tsx
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { api, useAsync, type Alert, type AlertEvent } from '../api'
import { ErrorText } from '../components/Field'

type Detail = { alert: Alert; events: AlertEvent[]; canAct: boolean }

export function AlertDetail() {
  const { t, i18n } = useTranslation()
  const { id } = useParams()
  const { error, run } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const load = () => run(async () => setDetail(await api<Detail>('GET', `/alerts/${id}`)))
  useEffect(() => { void load() }, [id])
  if (!detail) return <ErrorText code={error} />

  const { alert, events, canAct } = detail
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'medium' })
  async function act(action: 'ack' | 'close') {
    // Reload either way: a conflict means someone else got there first.
    const ok = await run(() => api('POST', `/alerts/${id}/${action}`))
    if (ok) await load()
  }
  const pairs = Object.entries({ ...alert.labels, ...alert.annotations })

  return (
    <>
      <header className="team-head">
        <Link className="back" to="/alerts">{t('nav.alerts')} /</Link>
        <h1>{alert.title}</h1>
        <p>
          <span className={`priority p${alert.priority}`}>P{alert.priority}</span>{' '}
          <span className={`tag ${alert.status}`}>{t(`alerts.${alert.status}`)}</span>{' '}
          {alert.serviceName} · <Link to={`/teams/${alert.teamId}`}>{alert.teamName}</Link>
        </p>
        <div className="actions">
          {canAct && alert.status === 'open' && <button onClick={() => void act('ack')}>{t('alerts.ack')}</button>}
          {canAct && alert.status !== 'closed' && (
            <button className="quiet" onClick={() => void act('close')}>{t('alerts.close')}</button>
          )}
          {alert.sourceUrl && (
            <a href={alert.sourceUrl} target="_blank" rel="noreferrer noopener">{t('alerts.source')}</a>
          )}
        </div>
      </header>
      <section className="settings">
        <ErrorText code={error} />
        {alert.details && <p className="details">{alert.details}</p>}
        {pairs.length > 0 && (
          <dl className="labels">{pairs.map(([k, v]) => <div key={k}><dt>{k}</dt><dd>{v}</dd></div>)}</dl>
        )}
        <h2>{t('alerts.timeline')}</h2>
        <ol className="events">
          {events.map((e, i) => (
            <li key={i}>
              <time dateTime={e.at}>{when.format(new Date(e.at))}</time>
              {t(`alerts.event_${e.kind}`, { name: e.actorName })}
            </li>
          ))}
        </ol>
      </section>
    </>
  )
}
```

`App.tsx`: rotas `/alerts` e `/alerts/:id`. `Layout.tsx`, depois de Plantão: `<NavLink to="/alerts"><Icon name="alert" />{t('nav.alerts')}</NavLink>`. `Icon.tsx`: `alert: 'M12 4 3 20h18zM12 10v4M12 17h.01',`.

`styles.css`:

```css
.alerts { list-style: none; margin: 0; padding: 0; }
.alerts li { display: flex; align-items: center; gap: .9rem; padding: .7rem 1.7rem; border-bottom: 1px solid var(--line); }
.alerts li > div { display: grid; min-width: 0; margin-right: auto; }
.alerts a { font-weight: 600; color: var(--fg); overflow-wrap: anywhere; }
.alerts small { color: var(--muted); }
.priority { flex: none; padding: .1rem .45rem; border-radius: 6px; font-size: .82rem; font-weight: 600; border: 1px solid var(--field-line); }
.priority.p1, .priority.p2 { color: var(--danger); border-color: currentColor; }
.tag.open { color: var(--danger); border-color: currentColor; }
.details { white-space: pre-wrap; overflow-wrap: anywhere; }
.labels div { display: flex; gap: .8rem; padding: .25rem 0; border-bottom: 1px solid var(--line); }
.labels dt { min-width: 9rem; color: var(--muted); }
.labels dd { margin: 0; overflow-wrap: anywhere; min-width: 0; }
.events { list-style: none; padding: 0; }
.events li { display: flex; flex-wrap: wrap; gap: .9rem; padding: .3rem 0; }
.events time { color: var(--muted); font-variant-numeric: tabular-nums; }
@media (max-width: 760px) { .alerts li { padding-inline: 1rem; flex-wrap: wrap; } }
```

Traduções:

| chave | en | pt-BR | es |
|---|---|---|---|
| `nav.alerts` | Alerts | Alertas | Alertas |
| `alerts.status` | Status | Estado | Estado |
| `alerts.active` | Not closed | Não fechados | No cerradas |
| `alerts.open` | Open | Aberto | Abierta |
| `alerts.acked` | Acknowledged | Reconhecido | Reconocida |
| `alerts.closed` | Closed | Fechado | Cerrada |
| `alerts.service` | Service | Serviço | Servicio |
| `alerts.allServices` | Service: all | Serviço: todos | Servicio: todos |
| `alerts.empty` | No alerts here. | Nenhum alerta aqui. | No hay alertas aquí. |
| `alerts.times` | Times received | Vezes recebido | Veces recibida |
| `alerts.ack` | Acknowledge | Reconhecer | Reconocer |
| `alerts.close` | Close alert | Fechar alerta | Cerrar alerta |
| `alerts.source` | Open at source | Abrir na origem | Abrir en el origen |
| `alerts.timeline` | Timeline | Linha do tempo | Cronología |
| `alerts.event_opened` | Alert opened | Alerta aberto | Alerta abierta |
| `alerts.event_acked` | Acknowledged by {{name}} | Reconhecido por {{name}} | Reconocida por {{name}} |
| `alerts.event_closed` | Closed by {{name}} | Fechado por {{name}} | Cerrada por {{name}} |
| `alerts.event_resolved` | Resolved by the source | Resolvido pela origem | Resuelta por el origen |

- [ ] **Step 4:** `yarn test && yarn build`; e2e → PASS
- [ ] **Step 5: Commit** — `git commit -m "feat: list, acknowledge and close alerts"`

---

### Task 10: Documentação, verificação e publicação

**Files:**
- Create: `website/docs/integrations.md` e as versões em `website/i18n/{pt-BR,es}/docusaurus-plugin-content-docs/current/`
- Modify: `website/sidebars.ts` (se a barra lateral for listada à mão), os três READMEs

- [ ] **Step 1: Documentação** nos três idiomas, com: como gerar a chave de cifragem (`openssl rand -base64 32` → `SERIEMA_SECRET_KEY`); configurar cada um dos quatro providers; criar serviço e chave; o trecho do Alertmanager, do Grafana e do `curl` genérico (os mesmos de `web/src/snippet.ts`); a regra de severidade → prioridade; e o aviso de que **esta versão não notifica ninguém automaticamente**.

- [ ] **Step 2: Cópia descartável** (porta livre; conferir antes com `lsof -nP -iTCP:8082 -sTCP:LISTEN`). O arquivo de override, fora do repositório:

```yaml
services:
  seriema:
    ports: !override ["127.0.0.1:8082:8080"]
    environment:
      SERIEMA_SECRET_KEY: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
```

```bash
docker compose -p seriema-uitest -f docker-compose.yml -f "$OVERRIDE" up -d --build --wait
```

```bash
cd web && SERIEMA_E2E_URL=http://localhost:8082 yarn playwright test
```

Depois: capturas de Configurações, Integrações e Alertas em 1440 px e 390 px (claro e escuro), conferindo que não há rolagem horizontal nem erro no console; `down -v` **somente** no projeto `seriema-uitest`.

- [ ] **Step 3: Verificação completa** — `go vet ./... && go test -count=1 -race ./...`, `cd web && yarn test && yarn build && yarn lint`, `cd website && yarn build`.

- [ ] **Step 4: Publicar no app local** — criar a chave do usuário sem sobrescrever a existente, em `.env` (conferir que `.env` está no `.gitignore`; acrescentar se não estiver):

```bash
grep -q '^SERIEMA_SECRET_KEY=' .env 2>/dev/null || echo "SERIEMA_SECRET_KEY=$(openssl rand -base64 32)" >> .env
```

```bash
docker compose up -d --build --wait
```

Avisar o usuário para guardar o `.env`: sem a chave, os segredos dos providers precisam ser digitados de novo.

- [ ] **Step 5: Commit** — `git commit -m "docs: explain providers, API keys and alert ingestion"`
