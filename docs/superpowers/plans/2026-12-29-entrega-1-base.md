# Seriema Delivery 1 (Foundation) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A runnable Seriema with first-admin setup, local login, people, teams and a UI and docs in pt-BR, English and Spanish.

**Architecture:** Modular monolith. One Go binary serves the REST API and the embedded React build; Postgres is the only dependency. Permissions are enforced in the API layer; SQL lives in the `directory` and `auth` packages.

**Tech Stack:** Go 1.26, `net/http` ServeMux, pgx v5, argon2id, React + TypeScript + Vite, i18next, Vitest, Playwright, Docusaurus, yarn.

**Spec:** `docs/superpowers/specs/2026-12-29-seriema-design.md`

## Global Constraints

- Go toolchain: `go 1.26.0`, `toolchain go1.26.12` in `go.mod`; run Go with `GOTOOLCHAIN=go1.26.12`.
- JavaScript: always `yarn`, never `npm`.
- Module path: `github.com/seriemahq/seriema`.
- Languages: `en` (source and fallback), `pt-BR`, `es`. No user-visible string is hard-coded.
- API errors are `{"error":{"code":"..."}}`; the UI translates the code.
- Code, comments and commit messages in English. License Apache-2.0.
- Every commit message ends with `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Contacts and notification rules are not in this delivery; they arrive with the channels (deliveries 3 and 4).

## File Structure

```
cmd/seriema/main.go          wiring and server start
internal/config              environment configuration
internal/db                  pool, migrations
internal/dbtest              isolated schema per test
internal/i18n                server message catalogs
internal/auth                passwords, sessions, login rate limit
internal/directory           users, teams, membership, audit log
internal/api                 HTTP routes, middleware, handlers
web/                         React app and embed.go
website/                     Docusaurus documentation
```

---

### Task 1: Scaffold, configuration and health check

**Files:**
- Create: `go.mod`, `.gitignore`, `LICENSE`, `internal/config/config.go`, `cmd/seriema/main.go`, `docker-compose.dev.yml`
- Test: `internal/config/config_test.go`

**Interfaces:**
- Produces: `config.Config{Addr, DatabaseURL, DefaultLanguage string; SecureCookies bool}`, `config.Load(getenv func(string) string) (Config, error)`

- [ ] **Step 1: Create the base files**

`go.mod`:

```
module github.com/seriemahq/seriema

go 1.26.0

toolchain go1.26.12
```

`.gitignore`:

```
/seriema
.env
node_modules/
web/dist/*
!web/dist/.gitkeep
website/build/
website/.docusaurus/
test-results/
playwright-report/
```

`docker-compose.dev.yml`:

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: seriema
      POSTGRES_PASSWORD: seriema
      POSTGRES_DB: seriema
    ports: ["127.0.0.1:5433:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U seriema"]
      interval: 2s
      retries: 20
```

`LICENSE`: the unmodified Apache-2.0 text from `https://www.apache.org/licenses/LICENSE-2.0.txt` (approval to download it is required; otherwise ask the user to add it).

- [ ] **Step 2: Write the failing test** (`internal/config/config_test.go`)

```go
package config

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"SERIEMA_DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Addr: ":8080", DatabaseURL: "postgres://x", DefaultLanguage: "en", SecureCookies: true}
	if c != want {
		t.Fatalf("got %+v, want %+v", c, want)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected error")
	}
}
```

- [ ] **Step 3: Run it and see it fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/config/`
Expected: FAIL, `undefined: Load`

- [ ] **Step 4: Implement**

`internal/config/config.go`:

```go
// Package config reads Seriema settings from the environment.
package config

import "errors"

type Config struct {
	Addr            string
	DatabaseURL     string
	DefaultLanguage string
	SecureCookies   bool
}

func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:            or(getenv("SERIEMA_ADDR"), ":8080"),
		DatabaseURL:     getenv("SERIEMA_DATABASE_URL"),
		DefaultLanguage: or(getenv("SERIEMA_DEFAULT_LANGUAGE"), "en"),
		SecureCookies:   getenv("SERIEMA_SECURE_COOKIES") != "false",
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("SERIEMA_DATABASE_URL is required")
	}
	return c, nil
}

func or(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
```

`cmd/seriema/main.go`:

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/seriemahq/seriema/internal/config"
)

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	srv := &http.Server{Addr: cfg.Addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("seriema listening on %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
```

- [ ] **Step 5: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./...`
Expected: PASS

```bash
git add -A && git commit -m "chore: scaffold Go project with config and health check"
```

---

### Task 2: Database pool and migrations

**Files:**
- Create: `internal/db/db.go`, `internal/db/migrations/0001_base.sql`, `internal/dbtest/dbtest.go`
- Test: `internal/db/db_test.go`

**Interfaces:**
- Produces: `db.Open(ctx, url string) (*pgxpool.Pool, error)`, `db.Migrate(ctx, pool) error`, `dbtest.New(t *testing.T) *pgxpool.Pool`

- [ ] **Step 1: Start Postgres and add the driver**

```bash
docker compose -f docker-compose.dev.yml up -d --wait
GOTOOLCHAIN=go1.26.12 go get github.com/jackc/pgx/v5
```

- [ ] **Step 2: Write the test helper and failing test**

`internal/dbtest/dbtest.go`:

```go
// Package dbtest gives each test its own migrated Postgres schema.
package dbtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/db"
)

const defaultURL = "postgres://seriema:seriema@localhost:5433/seriema?sslmode=disable"

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	url := os.Getenv("SERIEMA_TEST_DATABASE_URL")
	if url == "" {
		url = defaultURL
	}
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("test_%d", rand.Uint64())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("postgres unavailable (docker compose -f docker-compose.dev.yml up -d): %v", err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}
```

`internal/db/db_test.go`:

```go
package db_test

import (
	"context"
	"testing"

	"github.com/seriemahq/seriema/internal/db"
	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestMigrateIsIdempotent(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("applied %d migrations, want 1", n)
	}
}
```

- [ ] **Step 3: Run it and see it fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/db/`
Expected: FAIL, `undefined: db.Migrate`

- [ ] **Step 4: Implement**

`internal/db/migrations/0001_base.sql`:

```sql
CREATE TABLE users (
    id            bigserial PRIMARY KEY,
    name          text NOT NULL,
    email         text NOT NULL,
    password_hash text NOT NULL,
    role          text NOT NULL CHECK (role IN ('admin', 'member')),
    language      text NOT NULL,
    timezone      text NOT NULL,
    active        boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE teams (
    id          bigserial PRIMARY KEY,
    name        text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX teams_name_key ON teams (lower(name));

CREATE TABLE team_members (
    team_id bigint NOT NULL REFERENCES teams ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    role    text NOT NULL CHECK (role IN ('manager', 'member')),
    PRIMARY KEY (team_id, user_id)
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE TABLE audit_log (
    id          bigserial PRIMARY KEY,
    actor_id    bigint REFERENCES users ON DELETE SET NULL,
    action      text NOT NULL,
    target_type text NOT NULL,
    target_id   bigint NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
```

`internal/db/db.go`:

```go
// Package db opens the Postgres pool and applies embedded migrations.
package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Migrate applies pending files in name order. The advisory lock keeps
// replicas that start together from applying the same file twice.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('seriema:migrate:' || current_schema()))"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)"); err != nil {
			return err
		}
		names, err := fs.Glob(migrations, "migrations/*.sql")
		if err != nil {
			return err
		}
		for _, name := range names {
			tag, err := tx.Exec(ctx, "INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING", name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			sql, err := migrations.ReadFile(name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}
```

- [ ] **Step 5: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./...`
Expected: PASS

```bash
git add -A && git commit -m "feat: add Postgres pool and migrations"
```

---

### Task 3: Server message catalogs

**Files:**
- Create: `internal/i18n/i18n.go`, `internal/i18n/locales/{en,pt-BR,es}.json`
- Test: `internal/i18n/i18n_test.go`

**Interfaces:**
- Produces: `i18n.New() (*Catalog, error)`, `(*Catalog).T(lang, key string) string`, `(*Catalog).Languages() []string`, `(*Catalog).Supports(lang string) bool`

- [ ] **Step 1: Write the failing test**

```go
package i18n

import "testing"

func TestEveryLanguageHasEveryKey(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range c.Languages() {
		for key := range c.messages["en"] {
			if c.messages[lang][key] == "" {
				t.Errorf("%s: missing %q", lang, key)
			}
		}
		if len(c.messages[lang]) != len(c.messages["en"]) {
			t.Errorf("%s: has keys that en lacks", lang)
		}
	}
}

func TestFallback(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if got := c.T("fr", "app.name"); got != "Seriema" {
		t.Errorf("got %q", got)
	}
	if got := c.T("en", "no.such.key"); got != "no.such.key" {
		t.Errorf("got %q", got)
	}
	if !c.Supports("pt-BR") || c.Supports("fr") {
		t.Error("unexpected language support")
	}
}
```

- [ ] **Step 2: Run it and see it fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/i18n/`
Expected: FAIL, `undefined: New`

- [ ] **Step 3: Implement**

Each of the three JSON files:

```json
{ "app.name": "Seriema" }
```

`internal/i18n/i18n.go`:

```go
// Package i18n holds the messages the server sends to people.
// Adding a language means adding one file to locales/.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

const Fallback = "en"

//go:embed locales/*.json
var files embed.FS

type Catalog struct {
	messages map[string]map[string]string
}

func New() (*Catalog, error) {
	entries, err := files.ReadDir("locales")
	if err != nil {
		return nil, err
	}
	c := &Catalog{messages: map[string]map[string]string{}}
	for _, e := range entries {
		data, err := files.ReadFile(path.Join("locales", e.Name()))
		if err != nil {
			return nil, err
		}
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		c.messages[strings.TrimSuffix(e.Name(), ".json")] = m
	}
	return c, nil
}

func (c *Catalog) T(lang, key string) string {
	for _, l := range []string{lang, Fallback} {
		if s, ok := c.messages[l][key]; ok {
			return s
		}
	}
	return key
}

func (c *Catalog) Languages() []string { return slices.Sorted(maps.Keys(c.messages)) }

func (c *Catalog) Supports(lang string) bool {
	_, ok := c.messages[lang]
	return ok
}
```

- [ ] **Step 4: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/i18n/`
Expected: PASS

```bash
git add -A && git commit -m "feat: add server message catalogs for en, pt-BR and es"
```

---

### Task 4: Passwords, sessions and login rate limit

**Files:**
- Create: `internal/auth/password.go`, `internal/auth/session.go`, `internal/auth/limiter.go`
- Test: `internal/auth/auth_test.go`

**Interfaces:**
- Consumes: `dbtest.New`
- Produces: `auth.HashPassword(pw string) (string, error)`, `auth.VerifyPassword(encoded, pw string) bool`, `auth.NewSessions(pool, ttl) *Sessions` with `Create(ctx, userID int64) (string, error)`, `UserID(ctx, token string) (int64, error)`, `Delete(ctx, token) error`, `DeleteByUser(ctx, userID int64) error`; `auth.ErrNoSession`; `auth.NewLimiter(max int, window time.Duration) *Limiter` with `Allow(key string) bool`

- [ ] **Step 1: Add the dependency**

```bash
GOTOOLCHAIN=go1.26.12 go get golang.org/x/crypto/argon2
```

- [ ] **Step 2: Write the failing tests**

```go
package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestPassword(t *testing.T) {
	a, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := HashPassword("correct horse battery")
	if a == b {
		t.Error("salt must differ")
	}
	if !VerifyPassword(a, "correct horse battery") {
		t.Error("right password rejected")
	}
	if VerifyPassword(a, "wrong") || VerifyPassword("garbage", "wrong") {
		t.Error("wrong password accepted")
	}
}

func TestSessions(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	var uid int64
	err := pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role,language,timezone)
		VALUES ('a','a@x.test','h','admin','en','UTC') RETURNING id`).Scan(&uid)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSessions(pool, time.Hour)
	token, err := s.Create(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.UserID(ctx, token); err != nil || got != uid {
		t.Fatalf("got %d, %v", got, err)
	}
	if err := s.Delete(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserID(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("got %v", err)
	}
	expired := NewSessions(pool, -time.Minute)
	old, _ := expired.Create(ctx, uid)
	if _, err := expired.UserID(ctx, old); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired session accepted: %v", err)
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.Allow("k") || !l.Allow("k") || l.Allow("k") {
		t.Fatal("expected two allowed, third refused")
	}
	now = now.Add(time.Minute)
	if !l.Allow("k") {
		t.Fatal("window should have reset")
	}
}
```

- [ ] **Step 3: Run and see them fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/auth/`
Expected: FAIL, `undefined: HashPassword`

- [ ] **Step 4: Implement**

`password.go`:

```go
// Package auth handles passwords, sessions and login throttling.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// OWASP recommended minimum for argon2id.
const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	argonKeyLen  = 32
)

var b64 = base64.RawStdEncoding

func HashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func VerifyPassword(encoded, pw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || t == 0 || p == 0 {
		return false
	}
	salt, err1 := b64.DecodeString(parts[4])
	want, err2 := b64.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}
```

`session.go`:

```go
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoSession = errors.New("no valid session")

type Sessions struct {
	pool *pgxpool.Pool
	TTL  time.Duration
}

func NewSessions(pool *pgxpool.Pool, ttl time.Duration) *Sessions {
	return &Sessions{pool: pool, TTL: ttl}
}

// Only the hash is stored, so a database leak does not expose live sessions.
func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func (s *Sessions) Create(ctx context.Context, userID int64) (string, error) {
	token := rand.Text()
	_, err := s.pool.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1,$2,$3)",
		hashToken(token), userID, time.Now().Add(s.TTL))
	return token, err
}

func (s *Sessions) UserID(ctx context.Context, token string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT s.user_id FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active`, hashToken(token)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoSession
	}
	return id, err
}

func (s *Sessions) Delete(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", hashToken(token))
	return err
}

func (s *Sessions) DeleteByUser(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID)
	return err
}
```

`limiter.go`:

```go
package auth

import (
	"sync"
	"time"
)

// Limiter is a fixed-window counter kept in memory, so each replica
// limits on its own.
type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	now    func() time.Time
	hits   map[string]hit
}

type hit struct {
	count int
	until time.Time
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now, hits: map[string]hit{}}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, h := range l.hits {
		if !now.Before(h.until) {
			delete(l.hits, k)
		}
	}
	h, ok := l.hits[key]
	if !ok {
		h = hit{until: now.Add(l.window)}
	}
	h.count++
	l.hits[key] = h
	return h.count <= l.max
}
```

- [ ] **Step 5: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/auth/`
Expected: PASS

```bash
git add -A && git commit -m "feat: add password hashing, sessions and login rate limit"
```

---

### Task 5: Directory store (users, teams, audit)

**Files:**
- Create: `internal/directory/store.go`, `internal/directory/users.go`, `internal/directory/teams.go`
- Test: `internal/directory/store_test.go`

**Interfaces:**
- Consumes: `dbtest.New`
- Produces (all methods on `*Store`, `ctx` first):
  - `NewStore(pool) *Store`
  - `CountUsers(ctx) (int, error)`
  - `CreateFirstAdmin(ctx, NewUser) (User, error)`; `CreateUser(ctx, actorID int64, NewUser) (User, error)`
  - `User(ctx, id) (User, error)`; `Users(ctx) ([]User, error)`
  - `Credentials(ctx, email) (id int64, hash string, active bool, err error)`; `PasswordHash(ctx, id) (string, error)`; `SetPassword(ctx, actorID, id int64, hash string) error`
  - `UpdateUser(ctx, actorID, id int64, UserPatch) (User, error)`
  - `CreateTeam(ctx, actorID int64, name, description string) (Team, error)`; `Teams(ctx) ([]Team, error)`; `Team(ctx, id) (Team, error)`; `UpdateTeam(ctx, actorID, id int64, name, description string) (Team, error)`; `DeleteTeam(ctx, actorID, id int64) error`
  - `Members(ctx, teamID) ([]Member, error)`; `SetMember(ctx, actorID, teamID, userID int64, role string) error`; `RemoveMember(ctx, actorID, teamID, userID int64) error`; `IsManager(ctx, teamID, userID) (bool, error)`
  - Errors `ErrNotFound`, `ErrConflict`, `ErrLastAdmin`

- [ ] **Step 1: Write the failing tests**

```go
package directory

import (
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func newUser(email, role string) NewUser {
	return NewUser{Name: email, Email: email, PasswordHash: "h", Role: role, Language: "en", Timezone: "UTC"}
}

func TestFirstAdminOnlyOnce(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	u, err := s.CreateFirstAdmin(ctx, newUser("a@x.test", "member"))
	if err != nil || u.Role != "admin" {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := s.CreateFirstAdmin(ctx, newUser("b@x.test", "admin")); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

func TestEmailIsUniqueIgnoringCase(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	if _, err := s.CreateUser(ctx, a.ID, newUser("A@X.test", "member")); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

func TestLastAdminIsProtected(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	member, inactive := "member", false
	for _, p := range []UserPatch{{Role: &member}, {Active: &inactive}} {
		if _, err := s.UpdateUser(ctx, a.ID, a.ID, p); !errors.Is(err, ErrLastAdmin) {
			t.Fatalf("got %v", err)
		}
	}
	name := "Ana"
	got, err := s.UpdateUser(ctx, a.ID, a.ID, UserPatch{Name: &name})
	if err != nil || got.Name != "Ana" || got.Role != "admin" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestTeamsAndMembers(t *testing.T) {
	pool := dbtest.New(t)
	s, ctx := NewStore(pool), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	team, err := s.CreateTeam(ctx, a.ID, "Platform", "infra")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetMember(ctx, a.ID, team.ID, a.ID, "member"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.IsManager(ctx, team.ID, a.ID); ok {
		t.Fatal("member is not manager")
	}
	if err := s.SetMember(ctx, a.ID, team.ID, a.ID, "manager"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.IsManager(ctx, team.ID, a.ID); !ok {
		t.Fatal("expected manager")
	}
	members, _ := s.Members(ctx, team.ID)
	if len(members) != 1 || members[0].Role != "manager" {
		t.Fatalf("%+v", members)
	}
	if err := s.SetMember(ctx, a.ID, team.ID, 9999, "member"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := s.DeleteTeam(ctx, a.ID, team.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Team(ctx, team.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM audit_log WHERE target_type = 'team'").Scan(&n)
	if n != 4 {
		t.Fatalf("audit rows = %d, want 4", n)
	}
}
```

- [ ] **Step 2: Run and see them fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/directory/`
Expected: FAIL, `undefined: NewStore`

- [ ] **Step 3: Implement**

`store.go`:

```go
// Package directory stores people, teams and membership.
package directory

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrLastAdmin = errors.New("last active admin")
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func translate(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505":
		return ErrConflict
	case errors.As(err, &pg) && pg.Code == "23503":
		return ErrNotFound
	}
	return err
}

// write runs a change and its audit entry in one transaction.
func (s *Store) write(ctx context.Context, fn func(pgx.Tx) error) error {
	return translate(pgx.BeginFunc(ctx, s.pool, fn))
}

func audit(ctx context.Context, tx pgx.Tx, actorID int64, action, targetType string, targetID int64) error {
	_, err := tx.Exec(ctx, "INSERT INTO audit_log (actor_id, action, target_type, target_id) VALUES ($1,$2,$3,$4)",
		actorID, action, targetType, targetID)
	return err
}
```

`users.go`:

```go
package directory

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
	Active   bool   `json:"active"`
}

type NewUser struct {
	Name, Email, PasswordHash, Role, Language, Timezone string
}

type UserPatch struct {
	Name, Role, Language, Timezone *string
	Active                         *bool
}

const userColumns = "id, name, email, role, language, timezone, active"

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Language, &u.Timezone, &u.Active)
	return u, translate(err)
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n)
	return n, err
}

func insertUser(ctx context.Context, tx pgx.Tx, n NewUser) (User, error) {
	return scanUser(tx.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+userColumns,
		n.Name, n.Email, n.PasswordHash, n.Role, n.Language, n.Timezone))
}

func (s *Store) CreateFirstAdmin(ctx context.Context, n NewUser) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE users IN EXCLUSIVE MODE"); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return ErrConflict
		}
		n.Role = "admin"
		var err error
		if u, err = insertUser(ctx, tx, n); err != nil {
			return err
		}
		return audit(ctx, tx, u.ID, "create", "user", u.ID)
	})
	return u, err
}

func (s *Store) CreateUser(ctx context.Context, actorID int64, n NewUser) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		if u, err = insertUser(ctx, tx, n); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "user", u.ID)
	})
	return u, err
}

func (s *Store) User(ctx context.Context, id int64) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id))
}

func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+userColumns+" FROM users ORDER BY lower(name), id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (User, error) { return scanUser(r) })
}

func (s *Store) Credentials(ctx context.Context, email string) (id int64, hash string, active bool, err error) {
	err = s.pool.QueryRow(ctx, "SELECT id, password_hash, active FROM users WHERE lower(email) = lower($1)", email).
		Scan(&id, &hash, &active)
	return id, hash, active, translate(err)
}

func (s *Store) PasswordHash(ctx context.Context, id int64) (string, error) {
	var hash string
	err := s.pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = $1", id).Scan(&hash)
	return hash, translate(err)
}

func (s *Store) SetPassword(ctx context.Context, actorID, id int64, hash string) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1", id, hash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "set_password", "user", id)
	})
}

func (s *Store) UpdateUser(ctx context.Context, actorID, id int64, p UserPatch) (User, error) {
	var u User
	err := s.write(ctx, func(tx pgx.Tx) error {
		// Locking every active admin serializes concurrent demotions.
		rows, err := tx.Query(ctx, "SELECT id FROM users WHERE role = 'admin' AND active FOR UPDATE")
		if err != nil {
			return err
		}
		admins, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return err
		}
		u, err = scanUser(tx.QueryRow(ctx, `UPDATE users SET
			name = coalesce($2, name), role = coalesce($3, role), language = coalesce($4, language),
			timezone = coalesce($5, timezone), active = coalesce($6, active)
			WHERE id = $1 RETURNING `+userColumns, id, p.Name, p.Role, p.Language, p.Timezone, p.Active))
		if err != nil {
			return err
		}
		if len(admins) == 1 && admins[0] == id && (u.Role != "admin" || !u.Active) {
			return ErrLastAdmin
		}
		return audit(ctx, tx, actorID, "update", "user", id)
	})
	if err != nil {
		return User{}, err
	}
	return u, nil
}
```

`teams.go`:

```go
package directory

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Team struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Member struct {
	UserID int64  `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

func scanTeam(row pgx.Row) (Team, error) {
	var t Team
	err := row.Scan(&t.ID, &t.Name, &t.Description)
	return t, translate(err)
}

func (s *Store) CreateTeam(ctx context.Context, actorID int64, name, description string) (Team, error) {
	var t Team
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		t, err = scanTeam(tx.QueryRow(ctx,
			"INSERT INTO teams (name, description) VALUES ($1,$2) RETURNING id, name, description", name, description))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "team", t.ID)
	})
	return t, err
}

func (s *Store) Teams(ctx context.Context) ([]Team, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, description FROM teams ORDER BY lower(name)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Team, error) { return scanTeam(r) })
}

func (s *Store) Team(ctx context.Context, id int64) (Team, error) {
	return scanTeam(s.pool.QueryRow(ctx, "SELECT id, name, description FROM teams WHERE id = $1", id))
}

func (s *Store) UpdateTeam(ctx context.Context, actorID, id int64, name, description string) (Team, error) {
	var t Team
	err := s.write(ctx, func(tx pgx.Tx) error {
		var err error
		t, err = scanTeam(tx.QueryRow(ctx,
			"UPDATE teams SET name = $2, description = $3 WHERE id = $1 RETURNING id, name, description",
			id, name, description))
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "update", "team", id)
	})
	return t, err
}

// exec runs one team statement and records it; no affected row means not found.
func (s *Store) exec(ctx context.Context, actorID, teamID int64, action, sql string, args ...any) error {
	return s.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, action, "team", teamID)
	})
}

func (s *Store) DeleteTeam(ctx context.Context, actorID, id int64) error {
	return s.exec(ctx, actorID, id, "delete", "DELETE FROM teams WHERE id = $1", id)
}

func (s *Store) Members(ctx context.Context, teamID int64) ([]Member, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id, u.name, u.email, m.role FROM team_members m
		JOIN users u ON u.id = m.user_id WHERE m.team_id = $1 ORDER BY lower(u.name), u.id`, teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
}

func (s *Store) SetMember(ctx context.Context, actorID, teamID, userID int64, role string) error {
	return s.exec(ctx, actorID, teamID, "set_member", `INSERT INTO team_members (team_id, user_id, role)
		VALUES ($1,$2,$3) ON CONFLICT (team_id, user_id) DO UPDATE SET role = excluded.role`, teamID, userID, role)
}

func (s *Store) RemoveMember(ctx context.Context, actorID, teamID, userID int64) error {
	return s.exec(ctx, actorID, teamID, "remove_member",
		"DELETE FROM team_members WHERE team_id = $1 AND user_id = $2", teamID, userID)
}

func (s *Store) IsManager(ctx context.Context, teamID, userID int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM team_members
		WHERE team_id = $1 AND user_id = $2 AND role = 'manager')`, teamID, userID).Scan(&ok)
	return ok, err
}
```

- [ ] **Step 4: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/directory/`
Expected: PASS

```bash
git add -A && git commit -m "feat: add users, teams and audit log store"
```

---

### Task 6: HTTP API: setup, login and profile

**Files:**
- Create: `internal/api/server.go`, `internal/api/respond.go`, `internal/api/account.go`
- Test: `internal/api/api_test.go`
- Modify: `cmd/seriema/main.go`

**Interfaces:**
- Consumes: Tasks 3 to 5
- Produces: `api.New(api.Deps{Store, Sessions, Limiter, Catalog, DefaultLanguage, SecureCookies}) http.Handler`; test helpers `newClient(t) *client`, `(*client).do(method, path string, body any) (int, map[string]any)`, `(*client).setup()`
- Routes: `GET /healthz`, `GET /api/status`, `POST /api/setup`, `POST /api/login`, `POST /api/logout`, `GET|PATCH /api/me`, `PUT /api/me/password`
- Mutating requests require the header `X-Requested-With: seriema`.

- [ ] **Step 1: Write the failing tests**

```go
package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/dbtest"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
)

type client struct {
	t    *testing.T
	http *http.Client
	url  string
}

func newClient(t *testing.T) *client {
	t.Helper()
	pool := dbtest.New(t)
	cat, err := i18n.New()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(Deps{
		Store: directory.NewStore(pool), Sessions: auth.NewSessions(pool, time.Hour),
		Limiter: auth.NewLimiter(5, time.Minute), Catalog: cat, DefaultLanguage: "en",
	}))
	t.Cleanup(srv.Close)
	return (&client{t: t, url: srv.URL}).fresh()
}

// fresh returns a client of the same server with no cookies.
func (c *client) fresh() *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: c.t, url: c.url, http: &http.Client{Jar: jar}}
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
```

- [ ] **Step 2: Run and see them fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/api/`
Expected: FAIL, `undefined: New`

- [ ] **Step 3: Implement**

`respond.go`:

```go
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
)

type apiError struct {
	status int
	code   string
}

func (e apiError) Error() string { return e.code }

var (
	errInvalid      = apiError{400, "invalid_request"}
	errWeakPassword = apiError{400, "weak_password"}
	errCredentials  = apiError{401, "invalid_credentials"}
	errUnauthorized = apiError{401, "unauthorized"}
	errForbidden    = apiError{403, "forbidden"}
	errNotFound     = apiError{404, "not_found"}
	errConflict     = apiError{409, "conflict"}
	errLastAdmin    = apiError{409, "last_admin"}
	errTooMany      = apiError{429, "too_many_requests"}
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var e apiError
	switch {
	case errors.As(err, &e):
	case errors.Is(err, directory.ErrNotFound):
		e = errNotFound
	case errors.Is(err, directory.ErrConflict):
		e = errConflict
	case errors.Is(err, directory.ErrLastAdmin):
		e = errLastAdmin
	default:
		log.Printf("internal error: %v", err)
		e = apiError{500, "internal"}
	}
	writeJSON(w, e.status, map[string]any{"error": map[string]string{"code": e.code}})
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		return errInvalid
	}
	return nil
}
```

`server.go`:

```go
// Package api exposes the REST API and enforces permissions.
package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
)

const cookieName = "seriema_session"

type Deps struct {
	Store           *directory.Store
	Sessions        *auth.Sessions
	Limiter         *auth.Limiter
	Catalog         *i18n.Catalog
	DefaultLanguage string
	SecureCookies   bool
}

type server struct{ Deps }

type handler func(w http.ResponseWriter, r *http.Request) error

type userHandler func(w http.ResponseWriter, r *http.Request, me directory.User) error

func New(d Deps) http.Handler {
	s := &server{d}
	mux := http.NewServeMux()
	public := func(pattern string, h handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := h(w, r); err != nil {
				writeError(w, err)
			}
		})
	}
	signedIn := func(pattern string, h userHandler) {
		public(pattern, func(w http.ResponseWriter, r *http.Request) error {
			me, err := s.currentUser(r)
			if err != nil {
				return err
			}
			return h(w, r, me)
		})
	}

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	public("GET /api/status", s.status)
	public("POST /api/setup", s.setup)
	public("POST /api/login", s.login)
	public("POST /api/logout", s.logout)
	signedIn("GET /api/me", s.me)
	signedIn("PATCH /api/me", s.updateMe)
	signedIn("PUT /api/me/password", s.changePassword)
	public("/api/", func(http.ResponseWriter, *http.Request) error { return errNotFound })

	return csrf(mux)
}

// csrf rejects mutations without a custom header, which a cross-site page
// cannot send without a CORS preflight that this server never approves.
func csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !safe && r.Header.Get("X-Requested-With") != "seriema" {
			writeError(w, errForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) currentUser(r *http.Request) (directory.User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return directory.User{}, errUnauthorized
	}
	id, err := s.Sessions.UserID(r.Context(), c.Value)
	if err == auth.ErrNoSession {
		return directory.User{}, errUnauthorized
	}
	if err != nil {
		return directory.User{}, err
	}
	return s.Store.User(r.Context(), id)
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, err := s.Sessions.Create(r.Context(), userID)
	if err != nil {
		return err
	}
	s.setCookie(w, token, int(s.Sessions.TTL.Seconds()))
	return nil
}

func (s *server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
}
```

`account.go`:

```go
package api

import (
	"net"
	"net/http"
	"net/mail"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/directory"
)

const minPassword = 10

type userInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
}

func (s *server) validProfile(name, language, timezone *string) error {
	if name != nil && strings.TrimSpace(*name) == "" {
		return errInvalid
	}
	if language != nil && !s.Catalog.Supports(*language) {
		return errInvalid
	}
	if timezone != nil {
		if _, err := time.LoadLocation(*timezone); err != nil || *timezone == "" || *timezone == "Local" {
			return errInvalid
		}
	}
	return nil
}

func hashNew(password string) (string, error) {
	if len(password) < minPassword {
		return "", errWeakPassword
	}
	return auth.HashPassword(password)
}

func (s *server) newUser(in userInput) (directory.NewUser, error) {
	if in.Language == "" {
		in.Language = s.DefaultLanguage
	}
	if in.Timezone == "" {
		in.Timezone = "UTC"
	}
	if err := s.validProfile(&in.Name, &in.Language, &in.Timezone); err != nil {
		return directory.NewUser{}, err
	}
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email {
		return directory.NewUser{}, errInvalid
	}
	hash, err := hashNew(in.Password)
	return directory.NewUser{Name: strings.TrimSpace(in.Name), Email: in.Email, PasswordHash: hash,
		Role: in.Role, Language: in.Language, Timezone: in.Timezone}, err
}

func (s *server) status(w http.ResponseWriter, r *http.Request) error {
	n, err := s.Store.CountUsers(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"needsSetup": n == 0, "defaultLanguage": s.DefaultLanguage})
	return nil
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	n, err := s.newUser(in)
	if err != nil {
		return err
	}
	u, err := s.Store.CreateFirstAdmin(r.Context(), n)
	if err != nil {
		return err
	}
	if err := s.signIn(w, r, u.ID); err != nil {
		return err
	}
	writeJSON(w, 201, u)
	return nil
}

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if !s.Limiter.Allow(ip + "|" + strings.ToLower(in.Email)) {
		return errTooMany
	}
	id, hash, active, err := s.Store.Credentials(r.Context(), in.Email)
	if err != nil && err != directory.ErrNotFound {
		return err
	}
	if err != nil || !active || !auth.VerifyPassword(hash, in.Password) {
		return errCredentials
	}
	if err := s.signIn(w, r, id); err != nil {
		return err
	}
	u, err := s.Store.User(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, u)
	return nil
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.Sessions.Delete(r.Context(), c.Value); err != nil {
			return err
		}
	}
	s.setCookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (s *server) me(w http.ResponseWriter, _ *http.Request, me directory.User) error {
	writeJSON(w, 200, me)
	return nil
}

func (s *server) updateMe(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		Name, Language, Timezone *string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.validProfile(in.Name, in.Language, in.Timezone); err != nil {
		return err
	}
	u, err := s.Store.UpdateUser(r.Context(), me.ID, me.ID,
		directory.UserPatch{Name: in.Name, Language: in.Language, Timezone: in.Timezone})
	if err != nil {
		return err
	}
	writeJSON(w, 200, u)
	return nil
}

func (s *server) changePassword(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct{ Current, New string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	old, err := s.Store.PasswordHash(r.Context(), me.ID)
	if err != nil {
		return err
	}
	if !auth.VerifyPassword(old, in.Current) {
		return errCredentials
	}
	hash, err := hashNew(in.New)
	if err != nil {
		return err
	}
	if err := s.Store.SetPassword(r.Context(), me.ID, me.ID, hash); err != nil {
		return err
	}
	// Sign out every other session, then keep this one alive.
	if err := s.Sessions.DeleteByUser(r.Context(), me.ID); err != nil {
		return err
	}
	if err := s.signIn(w, r, me.ID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
```

- [ ] **Step 4: Wire `main.go`**

Replace `cmd/seriema/main.go`:

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/seriemahq/seriema/internal/api"
	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/config"
	"github.com/seriemahq/seriema/internal/db"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	cat, err := i18n.New()
	if err != nil {
		return err
	}
	handler := api.New(api.Deps{
		Store: directory.NewStore(pool), Sessions: auth.NewSessions(pool, 7*24*time.Hour),
		Limiter: auth.NewLimiter(10, time.Minute), Catalog: cat,
		DefaultLanguage: cfg.DefaultLanguage, SecureCookies: cfg.SecureCookies,
	})
	srv := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("seriema listening on %s", cfg.Addr)
	return srv.ListenAndServe()
}
```

- [ ] **Step 5: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./...`
Expected: PASS

```bash
git add -A && git commit -m "feat: add setup, login and profile API"
```

---

### Task 7: HTTP API: people and teams

**Files:**
- Create: `internal/api/users.go`, `internal/api/teams.go`
- Test: `internal/api/directory_test.go`
- Modify: `internal/api/server.go` (route list)

**Interfaces:**
- Consumes: `signedIn`, `userInput`, `newUser`, `hashNew`, test helpers from Task 6
- Produces: `GET|POST /api/users`, `PATCH /api/users/{id}`, `GET|POST /api/teams`, `GET|PATCH|DELETE /api/teams/{id}`, `PUT|DELETE /api/teams/{id}/members/{userId}`. `GET /api/teams/{id}` returns `{"team":Team,"members":[Member],"canManage":bool}`. Lists return JSON arrays.

- [ ] **Step 1: Write the failing test**

```go
package api

import (
	"fmt"
	"testing"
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
	teamURL := fmt.Sprintf("/api/teams/%.0f", team["id"])
	memberURL := fmt.Sprintf("%s/members/%.0f", teamURL, bob["id"])
	bobURL := fmt.Sprintf("/api/users/%.0f", bob["id"])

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
```

- [ ] **Step 2: Run and see it fail**

Run: `GOTOOLCHAIN=go1.26.12 go test ./internal/api/ -run TestPermissions`
Expected: FAIL, status 404 on `POST /api/users`

- [ ] **Step 3: Implement**

Add to `New` in `server.go`, before the `/api/` catch-all:

```go
	signedIn("GET /api/users", s.listUsers)
	signedIn("POST /api/users", adminOnly(s.createUser))
	signedIn("PATCH /api/users/{id}", adminOnly(s.updateUser))
	signedIn("GET /api/teams", s.listTeams)
	signedIn("POST /api/teams", adminOnly(s.createTeam))
	signedIn("GET /api/teams/{id}", s.getTeam)
	signedIn("PATCH /api/teams/{id}", s.managing(s.updateTeam))
	signedIn("DELETE /api/teams/{id}", adminOnly(s.deleteTeam))
	signedIn("PUT /api/teams/{id}/members/{userId}", s.managing(s.setMember))
	signedIn("DELETE /api/teams/{id}/members/{userId}", s.managing(s.removeMember))
```

`users.go`:

```go
package api

import (
	"net/http"
	"strconv"

	"github.com/seriemahq/seriema/internal/directory"
)

func adminOnly(h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		if me.Role != "admin" {
			return errForbidden
		}
		return h(w, r, me)
	}
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

func validRole(role string) bool { return role == "admin" || role == "member" }

func (s *server) listUsers(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	users, err := s.Store.Users(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, users)
	return nil
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validRole(in.Role) {
		return errInvalid
	}
	n, err := s.newUser(in)
	if err != nil {
		return err
	}
	u, err := s.Store.CreateUser(r.Context(), me.ID, n)
	if err != nil {
		return err
	}
	writeJSON(w, 201, u)
	return nil
}

func (s *server) updateUser(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Name, Role, Language, Timezone, Password *string
		Active                                   *bool
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.validProfile(in.Name, in.Language, in.Timezone); err != nil {
		return err
	}
	if in.Role != nil && !validRole(*in.Role) {
		return errInvalid
	}
	var hash string
	if in.Password != nil {
		if hash, err = hashNew(*in.Password); err != nil {
			return err
		}
	}
	u, err := s.Store.UpdateUser(r.Context(), me.ID, id, directory.UserPatch{Name: in.Name, Role: in.Role,
		Language: in.Language, Timezone: in.Timezone, Active: in.Active})
	if err != nil {
		return err
	}
	if hash != "" {
		if err := s.Store.SetPassword(r.Context(), me.ID, id, hash); err != nil {
			return err
		}
	}
	if hash != "" || !u.Active {
		if err := s.Sessions.DeleteByUser(r.Context(), id); err != nil {
			return err
		}
	}
	writeJSON(w, 200, u)
	return nil
}
```

`teams.go`:

```go
package api

import (
	"net/http"
	"strings"

	"github.com/seriemahq/seriema/internal/directory"
)

type teamInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func readTeam(w http.ResponseWriter, r *http.Request) (teamInput, error) {
	var in teamInput
	if err := decode(w, r, &in); err != nil {
		return in, err
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" {
		return in, errInvalid
	}
	return in, nil
}

func (s *server) canManage(r *http.Request, me directory.User, teamID int64) (bool, error) {
	if me.Role == "admin" {
		return true, nil
	}
	return s.Store.IsManager(r.Context(), teamID, me.ID)
}

// managing allows admins and the managers of the team in the path.
func (s *server) managing(h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		ok, err := s.canManage(r, me, id)
		if err != nil {
			return err
		}
		if !ok {
			return errForbidden
		}
		return h(w, r, me)
	}
}

func (s *server) listTeams(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	teams, err := s.Store.Teams(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, teams)
	return nil
}

func (s *server) createTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	in, err := readTeam(w, r)
	if err != nil {
		return err
	}
	t, err := s.Store.CreateTeam(r.Context(), me.ID, in.Name, in.Description)
	if err != nil {
		return err
	}
	writeJSON(w, 201, t)
	return nil
}

func (s *server) getTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	team, err := s.Store.Team(r.Context(), id)
	if err != nil {
		return err
	}
	members, err := s.Store.Members(r.Context(), id)
	if err != nil {
		return err
	}
	manage, err := s.canManage(r, me, id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"team": team, "members": members, "canManage": manage})
	return nil
}

func (s *server) updateTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	in, err := readTeam(w, r)
	if err != nil {
		return err
	}
	t, err := s.Store.UpdateTeam(r.Context(), me.ID, id, in.Name, in.Description)
	if err != nil {
		return err
	}
	writeJSON(w, 200, t)
	return nil
}

func (s *server) deleteTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Store.DeleteTeam(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) memberPath(r *http.Request) (team, user int64, err error) {
	if team, err = pathID(r, "id"); err != nil {
		return
	}
	user, err = pathID(r, "userId")
	return
}

func (s *server) setMember(w http.ResponseWriter, r *http.Request, me directory.User) error {
	team, user, err := s.memberPath(r)
	if err != nil {
		return err
	}
	var in struct{ Role string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.Role != "manager" && in.Role != "member" {
		return errInvalid
	}
	if err := s.Store.SetMember(r.Context(), me.ID, team, user, in.Role); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) removeMember(w http.ResponseWriter, r *http.Request, me directory.User) error {
	team, user, err := s.memberPath(r)
	if err != nil {
		return err
	}
	if err := s.Store.RemoveMember(r.Context(), me.ID, team, user); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
```

- [ ] **Step 4: Run tests and commit**

Run: `GOTOOLCHAIN=go1.26.12 go test ./...`
Expected: PASS

```bash
git add -A && git commit -m "feat: add people and teams API with permissions"
```

---

### Task 8: Web shell, languages, setup and login

**Files:**
- Create: `web/` (Vite), `web/src/{main.tsx,App.tsx,api.ts,i18n.ts,styles.css}`, `web/src/locales/{en,pt-BR,es}.json`, `web/src/components/{Layout.tsx,Field.tsx}`, `web/src/pages/{Setup,Login}.tsx`, `web/public/.gitkeep`, `web/dist/.gitkeep`
- Test: `web/src/locales.test.ts`

**Interfaces:**
- Consumes: routes from Tasks 6 and 7
- Produces: `api<T>(method, path, body?) : Promise<T>` throwing `ApiError{code}`; types `User`, `Team`, `Member`; `languages: {code,name}[]`; `<Field label .../>`; `useAsync()` returning `{error, run}`

- [ ] **Step 1: Create the app**

```bash
yarn create vite web --template react-ts
cd web && yarn && yarn add react-router-dom i18next react-i18next && yarn add -D vitest
rm -rf src/assets src/App.css src/index.css public/*
mkdir -p dist public && touch public/.gitkeep dist/.gitkeep
cd .. && GOTOOLCHAIN=go1.26.12 go mod edit -ignore=./web/node_modules -ignore=./website/node_modules
```

Add `"test": "vitest run"` to `scripts` in `web/package.json`. In `web/vite.config.ts` add `server: { proxy: { '/api': 'http://localhost:8080' } }`.

- [ ] **Step 2: Write the failing locale test** (`web/src/locales.test.ts`)

```ts
import { describe, expect, it } from 'vitest'

const files = import.meta.glob<Record<string, string>>('./locales/*.json', { eager: true, import: 'default' })
const en = files['./locales/en.json']

describe('locales', () => {
  it('includes the three official languages', () => {
    expect(Object.keys(files).sort()).toEqual(expect.arrayContaining(
      ['./locales/en.json', './locales/es.json', './locales/pt-BR.json']))
  })
  it.each(Object.entries(files))('%s has exactly the English keys, all filled', (_, messages) => {
    expect(Object.keys(messages).sort()).toEqual(Object.keys(en).sort())
    expect(Object.values(messages).filter((v) => !v.trim())).toEqual([])
  })
})
```

Run: `cd web && yarn test`
Expected: FAIL, no locale files

- [ ] **Step 3: Add the locales**

`web/src/locales/en.json`:

```json
{
  "language.name": "English",
  "nav.people": "People", "nav.teams": "Teams", "nav.profile": "Profile", "nav.logout": "Sign out",
  "setup.title": "Create the first administrator", "setup.submit": "Create account",
  "login.title": "Sign in", "login.submit": "Sign in",
  "field.name": "Name", "field.email": "Email", "field.password": "Password", "field.language": "Language",
  "field.timezone": "Time zone", "field.role": "Role", "field.description": "Description",
  "field.currentPassword": "Current password", "field.newPassword": "New password",
  "role.admin": "Administrator", "role.member": "Member", "role.manager": "Manager",
  "action.add": "Add", "action.edit": "Edit", "action.cancel": "Cancel", "action.save": "Save", "action.remove": "Remove", "action.delete": "Delete",
  "action.activate": "Activate", "action.deactivate": "Deactivate",
  "people.new": "New person", "people.inactive": "Inactive",
  "teams.new": "New team", "teams.members": "Members", "teams.addMember": "Add member",
  "teams.confirmDelete": "Delete the team {{name}}? This cannot be undone.",
  "profile.saved": "Saved",
  "error.invalid_request": "Check the fields and try again.",
  "error.weak_password": "The password needs at least 10 characters.",
  "error.invalid_credentials": "Wrong email or password.",
  "error.unauthorized": "Your session ended. Sign in again.",
  "error.forbidden": "You do not have permission to do that.",
  "error.not_found": "Not found.",
  "error.conflict": "Something with this name or email already exists.",
  "error.last_admin": "There must be at least one active administrator.",
  "error.too_many_requests": "Too many attempts. Wait a minute.",
  "error.internal": "Something went wrong."
}
```

`web/src/locales/pt-BR.json`:

```json
{
  "language.name": "Português (Brasil)",
  "nav.people": "Pessoas", "nav.teams": "Times", "nav.profile": "Perfil", "nav.logout": "Sair",
  "setup.title": "Crie o primeiro administrador", "setup.submit": "Criar conta",
  "login.title": "Entrar", "login.submit": "Entrar",
  "field.name": "Nome", "field.email": "E-mail", "field.password": "Senha", "field.language": "Idioma",
  "field.timezone": "Fuso horário", "field.role": "Papel", "field.description": "Descrição",
  "field.currentPassword": "Senha atual", "field.newPassword": "Nova senha",
  "role.admin": "Administrador", "role.member": "Membro", "role.manager": "Gestor",
  "action.add": "Adicionar", "action.edit": "Editar", "action.cancel": "Cancelar", "action.save": "Salvar", "action.remove": "Remover", "action.delete": "Excluir",
  "action.activate": "Ativar", "action.deactivate": "Desativar",
  "people.new": "Nova pessoa", "people.inactive": "Inativo",
  "teams.new": "Novo time", "teams.members": "Membros", "teams.addMember": "Adicionar membro",
  "teams.confirmDelete": "Excluir o time {{name}}? Isso não pode ser desfeito.",
  "profile.saved": "Salvo",
  "error.invalid_request": "Confira os campos e tente de novo.",
  "error.weak_password": "A senha precisa de pelo menos 10 caracteres.",
  "error.invalid_credentials": "E-mail ou senha incorretos.",
  "error.unauthorized": "Sua sessão terminou. Entre novamente.",
  "error.forbidden": "Você não tem permissão para isso.",
  "error.not_found": "Não encontrado.",
  "error.conflict": "Já existe algo com esse nome ou e-mail.",
  "error.last_admin": "É preciso ter ao menos um administrador ativo.",
  "error.too_many_requests": "Muitas tentativas. Aguarde um minuto.",
  "error.internal": "Algo deu errado."
}
```

`web/src/locales/es.json`:

```json
{
  "language.name": "Español",
  "nav.people": "Personas", "nav.teams": "Equipos", "nav.profile": "Perfil", "nav.logout": "Salir",
  "setup.title": "Crea el primer administrador", "setup.submit": "Crear cuenta",
  "login.title": "Iniciar sesión", "login.submit": "Entrar",
  "field.name": "Nombre", "field.email": "Correo", "field.password": "Contraseña", "field.language": "Idioma",
  "field.timezone": "Zona horaria", "field.role": "Rol", "field.description": "Descripción",
  "field.currentPassword": "Contraseña actual", "field.newPassword": "Nueva contraseña",
  "role.admin": "Administrador", "role.member": "Miembro", "role.manager": "Responsable",
  "action.add": "Añadir", "action.edit": "Editar", "action.cancel": "Cancelar", "action.save": "Guardar", "action.remove": "Quitar", "action.delete": "Eliminar",
  "action.activate": "Activar", "action.deactivate": "Desactivar",
  "people.new": "Nueva persona", "people.inactive": "Inactivo",
  "teams.new": "Nuevo equipo", "teams.members": "Miembros", "teams.addMember": "Añadir miembro",
  "teams.confirmDelete": "¿Eliminar el equipo {{name}}? No se puede deshacer.",
  "profile.saved": "Guardado",
  "error.invalid_request": "Revisa los campos e inténtalo de nuevo.",
  "error.weak_password": "La contraseña necesita al menos 10 caracteres.",
  "error.invalid_credentials": "Correo o contraseña incorrectos.",
  "error.unauthorized": "Tu sesión terminó. Inicia sesión de nuevo.",
  "error.forbidden": "No tienes permiso para hacer eso.",
  "error.not_found": "No encontrado.",
  "error.conflict": "Ya existe algo con ese nombre o correo.",
  "error.last_admin": "Debe haber al menos un administrador activo.",
  "error.too_many_requests": "Demasiados intentos. Espera un minuto.",
  "error.internal": "Algo salió mal."
}
```

Run: `yarn test`. Expected: PASS

- [ ] **Step 4: Shared code**

`i18n.ts`:

```ts
import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

const files = import.meta.glob<Record<string, string>>('./locales/*.json', { eager: true, import: 'default' })
const resources = Object.fromEntries(Object.entries(files).map(([path, translation]) =>
  [path.slice('./locales/'.length, -'.json'.length), { translation }]))

export const languages = Object.entries(resources).map(([code, r]) => ({ code, name: r.translation['language.name'] }))

export function detect(preferred: readonly string[]): string {
  for (const tag of preferred) {
    const base = tag.split('-')[0]
    const hit = languages.find((l) => l.code === tag) ?? languages.find((l) => l.code.split('-')[0] === base)
    if (hit) return hit.code
  }
  return 'en'
}

i18n.on('languageChanged', (lng) => { document.documentElement.lang = lng })
void i18n.use(initReactI18next).init({
  resources, lng: detect(navigator.languages), fallbackLng: 'en',
  keySeparator: false, interpolation: { escapeValue: false },
})

export default i18n
```

`api.ts`:

```ts
import { useState } from 'react'

export type User = { id: number; name: string; email: string; role: 'admin' | 'member'; language: string; timezone: string; active: boolean }
export type Team = { id: number; name: string; description: string }
export type Member = { userId: number; name: string; email: string; role: 'manager' | 'member' }

export class ApiError extends Error {
  code: string
  constructor(code: string) {
    super(code)
    this.code = code
  }
}

export async function api<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: { 'X-Requested-With': 'seriema', 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => null)
  if (!res.ok) throw new ApiError(data?.error?.code ?? 'internal')
  return data as T
}

/** Runs an action and keeps the error code to show it translated. */
export function useAsync() {
  const [error, setError] = useState('')
  async function run(action: () => Promise<unknown>) {
    setError('')
    try {
      await action()
      return true
    } catch (e) {
      setError(e instanceof ApiError ? e.code : 'internal')
      return false
    }
  }
  return { error, run }
}
```

`components/Field.tsx`:

```tsx
import type { InputHTMLAttributes } from 'react'
import { useTranslation } from 'react-i18next'

export function Field({ label, ...input }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return <label>{label}<input required {...input} /></label>
}

export function ErrorText({ code }: { code: string }) {
  const { t } = useTranslation()
  return code ? <p role="alert" className="error">{t(`error.${code}`)}</p> : null
}
```

- [ ] **Step 5: Setup, login, layout and app**

`pages/Setup.tsx`:

```tsx
import type { FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function Setup({ onUser }: { onUser: (u: User) => void }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    void run(async () => onUser(await api<User>('POST', '/setup', {
      ...form, language: i18n.language, timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    })))
  }
  return (
    <main className="card">
      <h1>{t('setup.title')}</h1>
      <form onSubmit={submit}>
        <Field label={t('field.name')} name="name" />
        <Field label={t('field.email')} name="email" type="email" />
        <Field label={t('field.password')} name="password" type="password" minLength={10} />
        <button>{t('setup.submit')}</button>
      </form>
      <ErrorText code={error} />
    </main>
  )
}
```

`pages/Login.tsx`:

```tsx
import type { FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function Login({ onUser }: { onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    void run(async () => onUser(await api<User>('POST', '/login', form)))
  }
  return (
    <main className="card">
      <h1>{t('login.title')}</h1>
      <form onSubmit={submit}>
        <Field label={t('field.email')} name="email" type="email" />
        <Field label={t('field.password')} name="password" type="password" />
        <button>{t('login.submit')}</button>
      </form>
      <ErrorText code={error} />
    </main>
  )
}
```

`components/Layout.tsx`:

```tsx
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink } from 'react-router-dom'

export function Layout({ children, onLogout }: { children: ReactNode; onLogout: () => void }) {
  const { t } = useTranslation()
  return (
    <>
      <header>
        <strong>Seriema</strong>
        <nav>
          <NavLink to="/teams">{t('nav.teams')}</NavLink>
          <NavLink to="/people">{t('nav.people')}</NavLink>
          <NavLink to="/profile">{t('nav.profile')}</NavLink>
        </nav>
        <button onClick={onLogout}>{t('nav.logout')}</button>
      </header>
      <main>{children}</main>
    </>
  )
}
```

`App.tsx` (it imports the pages written in Task 9, so the build is only verified there):

```tsx
import { useEffect, useState } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { api, type User } from './api'
import { Layout } from './components/Layout'
import i18n from './i18n'
import { Login } from './pages/Login'
import { People } from './pages/People'
import { Profile } from './pages/Profile'
import { Setup } from './pages/Setup'
import { TeamDetail } from './pages/TeamDetail'
import { Teams } from './pages/Teams'

type State = { kind: 'loading' } | { kind: 'setup' } | { kind: 'login' } | { kind: 'in'; user: User }

export function App() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  function enter(user: User) {
    void i18n.changeLanguage(user.language)
    setState({ kind: 'in', user })
  }

  useEffect(() => {
    api<User>('GET', '/me').then(enter).catch(async () => {
      const s = await api<{ needsSetup: boolean }>('GET', '/status')
      setState({ kind: s.needsSetup ? 'setup' : 'login' })
    })
  }, [])

  if (state.kind === 'loading') return null
  if (state.kind === 'setup') return <Setup onUser={enter} />
  if (state.kind === 'login') return <Login onUser={enter} />

  const logout = () => void api('POST', '/logout').then(() => setState({ kind: 'login' }))
  return (
    <BrowserRouter>
      <Layout onLogout={logout}>
        <Routes>
          <Route path="/teams" element={<Teams me={state.user} />} />
          <Route path="/teams/:id" element={<TeamDetail me={state.user} />} />
          <Route path="/people" element={<People me={state.user} />} />
          <Route path="/profile" element={<Profile me={state.user} onUser={enter} />} />
          <Route path="*" element={<Navigate to="/teams" replace />} />
        </Routes>
      </Layout>
    </BrowserRouter>
  )
}
```

`main.tsx`:

```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import './i18n'
import './styles.css'

createRoot(document.getElementById('root')!).render(<StrictMode><App /></StrictMode>)
```

`styles.css`:

```css
:root { color-scheme: light dark; font-family: system-ui, sans-serif; --line: #8884; }
body { margin: 0; }
header { display: flex; gap: 1.5rem; align-items: center; padding: .75rem 1.5rem; border-bottom: 1px solid var(--line); }
nav { display: flex; gap: 1rem; flex: 1; }
nav a { color: inherit; text-decoration: none; }
nav a.active { font-weight: 700; }
main { max-width: 56rem; margin: 0 auto; padding: 1.5rem; }
.card { max-width: 22rem; margin-top: 10vh; }
form { display: grid; gap: .75rem; margin-bottom: 1rem; }
label { display: grid; gap: .25rem; font-size: .875rem; }
input, select, button { font: inherit; padding: .45rem .6rem; }
table { width: 100%; border-collapse: collapse; margin-bottom: 1.5rem; }
td, th { text-align: left; padding: .5rem; border-bottom: 1px solid var(--line); }
.error { color: #d33; }
```

Set `<title>Seriema</title>` in `web/index.html` and remove the favicon link.

- [ ] **Step 6: Commit** (the build is verified in Task 9)

```bash
git add -A && git commit -m "feat: add web shell with three languages, setup and login"
```

---

### Task 9: People, teams and profile pages

**Files:**
- Create: `web/src/pages/{People,Teams,TeamDetail,Profile}.tsx`

**Interfaces:**
- Consumes: `api`, `useAsync`, `Field`, `ErrorText`, `languages`, types from Task 8
- Produces: `People({me})`, `Teams({me})`, `TeamDetail({me})`, `Profile({me, onUser})`

- [ ] **Step 1: Write the pages**

`People.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function People({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [users, setUsers] = useState<User[]>([])
  const [editing, setEditing] = useState<User>()
  const load = () => run(async () => setUsers(await api<User[]>('GET', '/users')))
  useEffect(() => { void load() }, [])
  const isAdmin = me.role === 'admin'

  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const body = { ...Object.fromEntries(new FormData(form)), timezone: me.timezone, language: me.language }
    if (await run(() => api('POST', '/users', body))) {
      form.reset()
      await load()
    }
  }
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const { password, ...body } = Object.fromEntries(new FormData(e.currentTarget))
    if (await run(() => api('PATCH', `/users/${editing!.id}`, password ? { ...body, password } : body))) {
      setEditing(undefined)
      await load()
    }
  }
  async function toggle(u: User) {
    if (await run(() => api('PATCH', `/users/${u.id}`, { active: !u.active }))) await load()
  }

  return (
    <>
      <h1>{t('nav.people')}</h1>
      <ErrorText code={error} />
      <table>
        <thead><tr><th>{t('field.name')}</th><th>{t('field.email')}</th><th>{t('field.role')}</th><th /></tr></thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>{u.name}{!u.active && ` (${t('people.inactive')})`}</td>
              <td>{u.email}</td>
              <td>{t(`role.${u.role}`)}</td>
              <td>{isAdmin && u.id !== me.id && (
                <>
                  <button onClick={() => setEditing(u)}>{t('action.edit')}</button>{' '}
                  <button onClick={() => void toggle(u)}>{t(u.active ? 'action.deactivate' : 'action.activate')}</button>
                </>
              )}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {editing && (
        <form key={editing.id} onSubmit={(e) => void save(e)}>
          <h2>{editing.email}</h2>
          <Field label={t('field.name')} name="name" defaultValue={editing.name} />
          <label>{t('field.role')}
            <select name="role" defaultValue={editing.role}>
              <option value="member">{t('role.member')}</option>
              <option value="admin">{t('role.admin')}</option>
            </select>
          </label>
          <Field label={t('field.newPassword')} name="password" type="password" minLength={10} required={false} autoComplete="new-password" />
          <button>{t('action.save')}</button>
          <button type="button" onClick={() => setEditing(undefined)}>{t('action.cancel')}</button>
        </form>
      )}
      {isAdmin && !editing && (
        <form onSubmit={(e) => void create(e)}>
          <h2>{t('people.new')}</h2>
          <Field label={t('field.name')} name="name" />
          <Field label={t('field.email')} name="email" type="email" />
          <Field label={t('field.password')} name="password" type="password" minLength={10} autoComplete="new-password" />
          <label>{t('field.role')}
            <select name="role" defaultValue="member">
              <option value="member">{t('role.member')}</option>
              <option value="admin">{t('role.admin')}</option>
            </select>
          </label>
          <button>{t('action.add')}</button>
        </form>
      )}
    </>
  )
}
```

`Teams.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function Teams({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [teams, setTeams] = useState<Team[]>([])
  const load = () => run(async () => setTeams(await api<Team[]>('GET', '/teams')))
  useEffect(() => { void load() }, [])

  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    if (await run(() => api('POST', '/teams', Object.fromEntries(new FormData(form))))) {
      form.reset()
      await load()
    }
  }

  return (
    <>
      <h1>{t('nav.teams')}</h1>
      <ErrorText code={error} />
      <table><tbody>
        {teams.map((team) => (
          <tr key={team.id}><td><Link to={`/teams/${team.id}`}>{team.name}</Link></td><td>{team.description}</td></tr>
        ))}
      </tbody></table>
      {me.role === 'admin' && (
        <form onSubmit={(e) => void create(e)}>
          <h2>{t('teams.new')}</h2>
          <Field label={t('field.name')} name="name" />
          <Field label={t('field.description')} name="description" required={false} />
          <button>{t('action.add')}</button>
        </form>
      )}
    </>
  )
}
```

`TeamDetail.tsx`:

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Member, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

type Detail = { team: Team; members: Member[]; canManage: boolean }

export function TeamDetail({ me }: { me: User }) {
  const { t } = useTranslation()
  const { id } = useParams()
  const navigate = useNavigate()
  const { error, run } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [users, setUsers] = useState<User[]>([])
  const load = () => run(async () => {
    setDetail(await api<Detail>('GET', `/teams/${id}`))
    setUsers(await api<User[]>('GET', '/users'))
  })
  useEffect(() => { void load() }, [id])

  if (!detail) return <ErrorText code={error} />
  const { team, members, canManage } = detail

  async function change(action: () => Promise<unknown>) {
    if (await run(action)) await load()
  }
  function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    void change(() => api('PUT', `/teams/${id}/members/${data.get('userId')}`, { role: data.get('role') }))
  }
  function rename(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const body = Object.fromEntries(new FormData(e.currentTarget))
    void change(() => api('PATCH', `/teams/${id}`, body))
  }
  async function remove() {
    if (!window.confirm(t('teams.confirmDelete', { name: team.name }))) return
    if (await run(() => api('DELETE', `/teams/${id}`))) navigate('/teams')
  }

  return (
    <>
      <h1>{team.name}</h1>
      <p>{team.description}</p>
      <ErrorText code={error} />
      {canManage && (
        <form key={team.id} onSubmit={rename}>
          <Field label={t('field.name')} name="name" defaultValue={team.name} />
          <Field label={t('field.description')} name="description" defaultValue={team.description} required={false} />
          <button>{t('action.save')}</button>
        </form>
      )}
      <h2>{t('teams.members')}</h2>
      <table><tbody>
        {members.map((m) => (
          <tr key={m.userId}>
            <td>{m.name}</td><td>{m.email}</td><td>{t(`role.${m.role}`)}</td>
            <td>{canManage && (
              <button onClick={() => void change(() => api('DELETE', `/teams/${id}/members/${m.userId}`))}>
                {t('action.remove')}
              </button>
            )}</td>
          </tr>
        ))}
      </tbody></table>
      {canManage && (
        <form onSubmit={add}>
          <label>{t('teams.addMember')}
            <select name="userId" required>
              {users.filter((u) => u.active).map((u) => <option key={u.id} value={u.id}>{u.name}</option>)}
            </select>
          </label>
          <label>{t('field.role')}
            <select name="role" defaultValue="member">
              <option value="member">{t('role.member')}</option>
              <option value="manager">{t('role.manager')}</option>
            </select>
          </label>
          <button>{t('action.add')}</button>
        </form>
      )}
      {me.role === 'admin' && <button onClick={() => void remove()}>{t('action.delete')}</button>}
    </>
  )
}
```

`Profile.tsx`:

```tsx
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { languages } from '../i18n'

export function Profile({ me, onUser }: { me: User; onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [saved, setSaved] = useState(false)

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const body = Object.fromEntries(new FormData(e.currentTarget))
    setSaved(await run(async () => onUser(await api<User>('PATCH', '/me', body))))
  }
  async function password(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const form = e.currentTarget
    const ok = await run(() => api('PUT', '/me/password', Object.fromEntries(new FormData(form))))
    if (ok) form.reset()
    setSaved(ok)
  }

  return (
    <>
      <h1>{t('nav.profile')}</h1>
      <ErrorText code={error} />
      {saved && <p role="status">{t('profile.saved')}</p>}
      <form onSubmit={(e) => void save(e)}>
        <Field label={t('field.name')} name="name" defaultValue={me.name} />
        <label>{t('field.language')}
          <select name="language" defaultValue={me.language}>
            {languages.map((l) => <option key={l.code} value={l.code}>{l.name}</option>)}
          </select>
        </label>
        <label>{t('field.timezone')}
          <select name="timezone" defaultValue={me.timezone}>
            {[...new Set(['UTC', me.timezone, ...Intl.supportedValuesOf('timeZone')])].map((z) =>
              <option key={z}>{z}</option>)}
          </select>
        </label>
        <button>{t('action.save')}</button>
      </form>
      <form onSubmit={(e) => void password(e)}>
        <Field label={t('field.currentPassword')} name="current" type="password" />
        <Field label={t('field.newPassword')} name="new" type="password" minLength={10} />
        <button>{t('action.save')}</button>
      </form>
    </>
  )
}
```

- [ ] **Step 2: Verify and commit**

Run: `cd web && yarn test && yarn build`
Expected: tests PASS, build writes `web/dist/index.html`

```bash
git add -A && git commit -m "feat: add people, teams and profile pages"
```

---

### Task 10: Embed the UI, Docker and end-to-end test

**Files:**
- Create: `web/embed.go`, `Dockerfile`, `.dockerignore`, `docker-compose.yml`, `web/playwright.config.ts`, `web/e2e/basics.spec.ts`
- Modify: `cmd/seriema/main.go`
- Test: `web/embed_test.go`

**Interfaces:**
- Produces: `web.Handler(files fs.FS) http.Handler`, `web.Dist() fs.FS`

- [ ] **Step 1: Write the failing test** (`web/embed_test.go`)

```go
package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandlerServesFilesAndFallsBackToIndex(t *testing.T) {
	h := Handler(fstest.MapFS{
		"index.html":    {Data: []byte("INDEX")},
		"assets/app.js": {Data: []byte("APP")},
	})
	for path, want := range map[string]string{"/": "INDEX", "/teams/1": "INDEX", "/assets/app.js": "APP"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
}
```

Run: `GOTOOLCHAIN=go1.26.12 go test ./web/`
Expected: FAIL, `undefined: Handler`

- [ ] **Step 2: Implement** (`web/embed.go`)

```go
// Package web embeds the built UI into the server binary.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var dist embed.FS

func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the directory is part of the build
	}
	return sub
}

// Handler serves static files and answers any other path with the app, so
// that client-side routes survive a reload.
func Handler(files fs.FS) http.Handler {
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(files, name); err != nil || info.IsDir() {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		static.ServeHTTP(w, r)
	})
}
```

In `cmd/seriema/main.go`, import `"github.com/seriemahq/seriema/web"` and replace the server line with:

```go
	root := http.NewServeMux()
	root.Handle("/api/", handler)
	root.Handle("/healthz", handler)
	root.Handle("/", web.Handler(web.Dist()))
	srv := &http.Server{Addr: cfg.Addr, Handler: root, ReadHeaderTimeout: 10 * time.Second}
```

- [ ] **Step 3: Docker**

`Dockerfile`:

```dockerfile
FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/yarn.lock ./
RUN yarn install --frozen-lockfile
COPY web/ ./
RUN yarn build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -o /seriema ./cmd/seriema

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /seriema /seriema
ENTRYPOINT ["/seriema"]
```

`.dockerignore`:

```
.git
**/node_modules
web/dist/*
website
```

`docker-compose.yml`:

```yaml
services:
  seriema:
    build: .
    ports: ["127.0.0.1:8080:8080"]
    environment:
      SERIEMA_DATABASE_URL: postgres://seriema:${POSTGRES_PASSWORD:-seriema}@postgres:5432/seriema?sslmode=disable
      SERIEMA_SECURE_COOKIES: ${SERIEMA_SECURE_COOKIES:-false}
    depends_on:
      postgres: { condition: service_healthy }
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: seriema
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-seriema}
      POSTGRES_DB: seriema
    volumes: ["pgdata:/var/lib/postgresql/data"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U seriema"]
      interval: 2s
      retries: 20
volumes:
  pgdata:
```

- [ ] **Step 4: End-to-end test**

```bash
cd web && yarn add -D @playwright/test && yarn playwright install chromium
```

(The browser download needs the user's approval.)

`web/playwright.config.ts`:

```ts
import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  use: { baseURL: 'http://localhost:8080', locale: 'pt-BR' },
})
```

`web/e2e/basics.spec.ts`:

```ts
import { expect, test } from '@playwright/test'

// Needs an empty database: docker compose down -v && docker compose up -d --build
test('setup, add a person, create a team, switch language', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Crie o primeiro administrador' })).toBeVisible()
  await page.getByLabel('Nome').fill('Ana')
  await page.getByLabel('E-mail').fill('ana@seriema.test')
  await page.getByLabel('Senha').fill('test-password-1')
  await page.getByRole('button', { name: 'Criar conta' }).click()

  await page.getByRole('link', { name: 'Pessoas' }).click()
  await page.getByLabel('Nome').fill('Bob')
  await page.getByLabel('E-mail').fill('bob@seriema.test')
  await page.getByLabel('Senha').fill('test-password-1')
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await expect(page.getByRole('cell', { name: 'bob@seriema.test' })).toBeVisible()

  await page.getByRole('link', { name: 'Times' }).click()
  await page.getByLabel('Nome').fill('Plataforma')
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await page.getByRole('link', { name: 'Plataforma' }).click()
  await page.getByLabel('Adicionar membro').selectOption({ label: 'Bob' })
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await expect(page.getByRole('cell', { name: 'Bob', exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Perfil' }).click()
  await page.getByLabel('Idioma').selectOption('es')
  await page.getByRole('button', { name: 'Salvar' }).first().click()
  await expect(page.getByRole('link', { name: 'Equipos' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: 'Equipos' })).toBeVisible()
})
```

Add to `web/vite.config.ts`: `test: { include: ['src/**/*.test.ts'] }` with the `/// <reference types="vitest/config" />` line, so Vitest skips the Playwright spec.

- [ ] **Step 5: Verify and commit**

Run:

```bash
GOTOOLCHAIN=go1.26.12 go test ./...
docker compose up -d --build --wait
cd web && yarn test && yarn playwright test
```

Expected: all PASS

```bash
git add -A && git commit -m "feat: embed web UI, add Docker setup and end-to-end test"
```

---

### Task 11: Documentation in three languages, contributing guide and CI

**Files:**
- Create: `website/` (Docusaurus), docs pages in three languages, `website/check-i18n.mjs`, `README.md`, `README.pt-BR.md`, `README.es.md`, `CONTRIBUTING.md`, `.github/workflows/ci.yml`

- [ ] **Step 1: Create the site**

```bash
yarn create docusaurus website classic --typescript
rm -rf website/docs website/blog website/src/pages
```

In `website/docusaurus.config.ts` set: `title: 'Seriema'`, `url: 'https://seriemahq.github.io'`, `baseUrl: '/seriema/'`, `i18n: { defaultLocale: 'en', locales: ['en', 'pt-BR', 'es'] }`, in the classic preset `docs: { routeBasePath: '/', sidebarPath: './sidebars.ts' }` and `blog: false`, and in `themeConfig.navbar` `{ title: 'Seriema', items: [{ type: 'localeDropdown', position: 'right' }] }`. Remove the generated footer links.

- [ ] **Step 2: Write three pages in each language**

English in `website/docs/`, Portuguese in `website/i18n/pt-BR/docusaurus-plugin-content-docs/current/`, Spanish in `website/i18n/es/docusaurus-plugin-content-docs/current/`, with the same file names:

- `getting-started.md` (front matter `slug: /`): what Seriema is; `docker compose up -d --build`; open `http://localhost:8080`; create the first administrator; the variables `SERIEMA_DATABASE_URL`, `SERIEMA_ADDR`, `SERIEMA_DEFAULT_LANGUAGE`, `SERIEMA_SECURE_COOKIES` (set `true` behind HTTPS) and `POSTGRES_PASSWORD` (change it in production); a warning that alerting arrives in later releases and that there will be no phone, SMS or push at first, so a night alert may not wake anyone.
- `people-and-teams.md`: the roles (administrator does everything; a team manager edits the team and its members; a member reads), adding and deactivating people, creating teams, adding members.
- `translating.md`: copy `web/src/locales/en.json`, `internal/i18n/locales/en.json` and `website/docs/`; translate, keeping the keys; add the locale to `docusaurus.config.ts`; run `yarn test` in `web`, `go test ./internal/i18n/` and `node check-i18n.mjs` in `website`.

- [ ] **Step 3: Missing-translation warning** (`website/check-i18n.mjs`)

```js
import { existsSync, readdirSync } from 'node:fs'

const pages = readdirSync('docs', { recursive: true }).filter((f) => /\.mdx?$/.test(f))
for (const lang of readdirSync('i18n')) {
  for (const page of pages) {
    if (!existsSync(`i18n/${lang}/docusaurus-plugin-content-docs/current/${page}`)) {
      console.log(`::warning::docs not translated to ${lang}: ${page}`)
    }
  }
}
```

- [ ] **Step 4: READMEs and contributing**

Each README: one paragraph on what Seriema is, links to the other two languages, the quick start (`docker compose up -d --build`, then `http://localhost:8080`), current status (delivery 1: people and teams), the alerting limitation above, and the Apache-2.0 license. `CONTRIBUTING.md` (English): requirements (Go 1.26, Node, yarn, Docker), how to run Postgres, the server and `yarn dev`, how to run tests, the i18n rule and English commits.

- [ ] **Step 5: CI** (`.github/workflows/ci.yml`)

```yaml
name: ci
on: [push, pull_request]
jobs:
  go:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:17-alpine
        env: { POSTGRES_USER: seriema, POSTGRES_PASSWORD: seriema, POSTGRES_DB: seriema }
        ports: ["5433:5432"]
        options: --health-cmd "pg_isready -U seriema" --health-interval 2s --health-retries 20
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version-file: go.mod }
      - run: go vet ./...
      - run: go test ./...
  web:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: 24 }
      - run: yarn install --frozen-lockfile && yarn test && yarn build
        working-directory: web
      - run: yarn install --frozen-lockfile && yarn build && node check-i18n.mjs
        working-directory: website
  e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: 24 }
      - run: docker compose up -d --build --wait
      - run: yarn install --frozen-lockfile && yarn playwright install --with-deps chromium && yarn playwright test
        working-directory: web
```

- [ ] **Step 6: Verify and commit**

Run: `cd website && yarn build && node check-i18n.mjs`
Expected: build succeeds for the three locales, no warnings

```bash
git add -A && git commit -m "docs: add documentation in three languages and CI"
```
