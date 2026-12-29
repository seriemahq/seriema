# Entrega 2a: escalonamento e notificações — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** um alerta avisa quem está de plantão e sobe de nível até alguém reconhecer.

**Architecture:** `escalation` decide o próximo passo e grava envios na tabela `notifications`; `outbox` é a fila com tentativas; `dispatch` monta a mensagem e usa os providers já existentes. Um laço no próprio binário roda os dois a cada 5 s; várias réplicas convivem via `FOR UPDATE SKIP LOCKED`.

**Tech Stack:** Go 1.26, pgx v5, Postgres 18, React 19 + TypeScript. Nenhuma dependência nova.

**Spec:** `docs/superpowers/specs/2026-12-29-seriema-escalonamento-design.md`

## Global Constraints

- Go 1.26 (`GOTOOLCHAIN=go1.26.12`); Node sempre com `yarn`.
- Mensagens de commit em inglês, terminando com `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Todo texto visível existe em `en`, `pt-BR` e `es` (`web/src/locales`, `internal/i18n/locales`).
- IDs `uuid DEFAULT uuidv7()`.
- Passo: espera padrão 15 min, mínimo 1; repetição de 0 a 9.
- Código de verificação: 6 dígitos, 10 minutos, 5 tentativas.
- Falha de envio: nova tentativa em 30 s, 2 min, 10 min e 30 min; depois, falha definitiva.
- Mais de 5 mensagens pendentes para o mesmo destino viram uma.
- A mensagem não leva detalhes nem rótulos do alerta.
- Link de ação: assinado, 24 h, um por destinatário; abrir não muda nada.
- Testes Go: `docker compose -f docker-compose.dev.yml up -d --wait` (porta 5433); parar ao terminar.
- Testes de navegador: só na cópia `seriema-uitest` (porta 8082). Nunca contra a 8080, que tem dados reais.

## Arquivos

| Arquivo | Responsabilidade |
|---|---|
| `internal/db/migrations/0006_escalation.sql` | Tabelas e colunas novas |
| `internal/contact/contact.go` | Contatos, verificação, regras, plano de envio de uma pessoa |
| `internal/escalation/policy.go` | Tipos, validação e a regra pura de avanço |
| `internal/escalation/store.go` | CRUD de políticas |
| `internal/escalation/run.go` | Executar um passo, "escalar agora" |
| `internal/directory/oncall.go` | Quem está de plantão numa escala |
| `internal/outbox/outbox.go` | Fila: enfileirar, reservar, concluir, cancelar |
| `internal/ack/ack.go` | Assinar e ler links de ação |
| `internal/dispatch/dispatch.go` | Montar a mensagem e enviar |
| `internal/api/{policies,contacts,acklink}.go` | Rotas novas |

---

### Task 1: esquema e contatos

**Files:**
- Create: `internal/db/migrations/0006_escalation.sql`, `internal/contact/contact.go`
- Test: `internal/contact/contact_test.go`

**Interfaces:**
- Produces: `contact.NewStore(pool)`; `Add(ctx, userID, kind, address string) (id, code string, err error)`; `NewCode(ctx, userID, id string) (Method, string, error)`; `Verify(ctx, userID, id, code string, now time.Time) error`; `Delete(ctx, userID, id string) error`; `Get(ctx, userID string) (Settings, error)`; `SaveRules(ctx, userID string, rules []Rule, notifyChanges bool) error`; `Plan(ctx, q Querier, userID string) (lang string, out []Delivery, err error)`; `WithoutRules(ctx, ids []string) ([]string, error)`; `ErrInvalid`, `ErrBadCode`.

- [ ] **Step 1: migração**

```sql
CREATE TABLE escalation_policies (
    id      uuid PRIMARY KEY DEFAULT uuidv7(),
    team_id uuid NOT NULL REFERENCES teams ON DELETE CASCADE,
    name    text NOT NULL,
    repeat  smallint NOT NULL DEFAULT 0 CHECK (repeat BETWEEN 0 AND 9),
    steps   jsonb NOT NULL
);
CREATE UNIQUE INDEX escalation_policies_name_key ON escalation_policies (team_id, lower(name));

-- NO ACTION (not RESTRICT): deleting a team removes services and policies in one statement.
ALTER TABLE services ADD COLUMN policy_id uuid REFERENCES escalation_policies;

CREATE TABLE contact_methods (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('email', 'telegram', 'slack')),
    address         text NOT NULL,
    verified_at     timestamptz,
    code_hash       bytea,
    code_expires_at timestamptz,
    attempts        smallint NOT NULL DEFAULT 0,
    UNIQUE (user_id, kind, address)
);

CREATE TABLE notification_rules (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id       uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    contact_id    uuid NOT NULL REFERENCES contact_methods ON DELETE CASCADE,
    delay_minutes integer NOT NULL CHECK (delay_minutes BETWEEN 0 AND 1440),
    UNIQUE (contact_id, delay_minutes)
);

ALTER TABLE users ADD COLUMN notify_changes boolean NOT NULL DEFAULT false;
ALTER TABLE settings ADD COLUMN email_provider text NOT NULL DEFAULT ''
    CHECK (email_provider IN ('', 'smtp', 'resend'));

ALTER TABLE alerts ADD COLUMN steps_run integer NOT NULL DEFAULT 0;
ALTER TABLE alerts ADD COLUMN next_step_at timestamptz;
ALTER TABLE alerts ADD COLUMN exhausted boolean NOT NULL DEFAULT false;
CREATE INDEX alerts_next_step_idx ON alerts (next_step_at) WHERE status = 'open';

ALTER TABLE alert_events DROP CONSTRAINT alert_events_kind_check;
ALTER TABLE alert_events ADD CONSTRAINT alert_events_kind_check
    CHECK (kind IN ('opened', 'acked', 'closed', 'resolved', 'escalated', 'skipped', 'exhausted'));

CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    alert_id   uuid REFERENCES alerts ON DELETE CASCADE,
    user_id    uuid REFERENCES users ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('alert', 'change')),
    provider   text NOT NULL,
    address    text NOT NULL DEFAULT '',
    lang       text NOT NULL,
    run_at     timestamptz NOT NULL,
    attempts   smallint NOT NULL DEFAULT 0,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'canceled')),
    last_error text NOT NULL DEFAULT '',
    sent_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_due_idx ON notifications (run_at) WHERE status = 'pending';
CREATE INDEX notifications_alert_idx ON notifications (alert_id, id);
```

- [ ] **Step 2: teste que falha** (`internal/contact/contact_test.go`)

```go
package contact

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestVerifyRulesAndPlan(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	var ana string
	if err := pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'pt-BR', 'UTC') RETURNING id`).Scan(&ana); err != nil {
		t.Fatal(err)
	}
	// Without rules the account e-mail is the safety net.
	lang, plan, err := s.Plan(ctx, pool, ana)
	if err != nil || lang != "pt-BR" || len(plan) != 1 || plan[0] != (Delivery{Provider: "email", Address: "ana@x.test"}) {
		t.Fatalf("plan = %v %q %v", plan, lang, err)
	}
	id, code, err := s.Add(ctx, ana, "telegram", "42")
	if err != nil || len(code) != 6 {
		t.Fatalf("code = %q, %v", code, err)
	}
	if err := s.SaveRules(ctx, ana, []Rule{{ContactID: id, DelayMinutes: 0}}, false); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unverified contact accepted: %v", err)
	}
	now := time.Now()
	if err := s.Verify(ctx, ana, id, "000000x", now); !errors.Is(err, ErrBadCode) {
		t.Fatal(err)
	}
	if err := s.Verify(ctx, ana, id, code, now.Add(11*time.Minute)); !errors.Is(err, ErrBadCode) {
		t.Fatalf("expired code accepted: %v", err)
	}
	if err := s.Verify(ctx, ana, id, code, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRules(ctx, ana, []Rule{{ContactID: id, DelayMinutes: 5}}, true); err != nil {
		t.Fatal(err)
	}
	if _, plan, _ = s.Plan(ctx, pool, ana); len(plan) != 1 || plan[0] != (Delivery{"telegram", "42", 5}) {
		t.Fatalf("plan = %v", plan)
	}
	// Five wrong guesses burn the code.
	id2, code2, _ := s.Add(ctx, ana, "slack", "U1")
	for range 5 {
		_ = s.Verify(ctx, ana, id2, "nope00", now)
	}
	if err := s.Verify(ctx, ana, id2, code2, now); !errors.Is(err, ErrBadCode) {
		t.Fatalf("code survived 5 attempts: %v", err)
	}
}
```

- [ ] **Step 3: rodar e ver falhar** — `GOTOOLCHAIN=go1.26.12 rtk proxy go test ./internal/contact/` → FAIL, `undefined: NewStore`.

- [ ] **Step 4: implementar** (`internal/contact/contact.go`)

```go
// Package contact keeps how each person wants to be reached.
package contact

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
)

var (
	ErrInvalid = errors.New("invalid contact or rule")
	ErrBadCode = errors.New("wrong or expired code")
)

var kinds = []string{"email", "telegram", "slack"}

type Method struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Address  string `json:"address"`
	Verified bool   `json:"verified"`
}

type Rule struct {
	ContactID    string `json:"contactId"`
	DelayMinutes int    `json:"delayMinutes"`
}

type Settings struct {
	Methods       []Method `json:"methods"`
	Rules         []Rule   `json:"rules"`
	NotifyChanges bool     `json:"notifyChanges"`
}

type Delivery struct {
	Provider, Address string
	DelayMinutes      int
}

// Querier is satisfied by both the pool and a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n), nil
}

func digest(id, code string) []byte { sum := sha256.Sum256([]byte(id + ":" + code)); return sum[:] }

func (s *Store) Add(ctx context.Context, userID, kind, address string) (string, string, error) {
	address = strings.TrimSpace(address)
	if !slices.Contains(kinds, kind) || address == "" || len(address) > 254 {
		return "", "", ErrInvalid
	}
	if kind == "email" {
		if a, err := mail.ParseAddress(address); err != nil || a.Address != address {
			return "", "", ErrInvalid
		}
	}
	var id string
	err := s.pool.QueryRow(ctx, "INSERT INTO contact_methods (user_id, kind, address) VALUES ($1,$2,$3) RETURNING id",
		userID, kind, address).Scan(&id)
	if err != nil {
		return "", "", directory.Translate(err)
	}
	_, code, err := s.NewCode(ctx, userID, id)
	return id, code, err
}

// NewCode replaces the verification code and resets the attempts.
func (s *Store) NewCode(ctx context.Context, userID, id string) (Method, string, error) {
	code, err := newCode()
	if err != nil {
		return Method{}, "", err
	}
	m := Method{ID: id}
	err = s.pool.QueryRow(ctx, `UPDATE contact_methods SET code_hash = $3, attempts = 0,
		code_expires_at = now() + interval '10 minutes' WHERE id = $1 AND user_id = $2
		RETURNING kind, address, verified_at IS NOT NULL`, id, userID, digest(id, code)).
		Scan(&m.Kind, &m.Address, &m.Verified)
	return m, code, directory.Translate(err)
}

func (s *Store) Verify(ctx context.Context, userID, id, code string, now time.Time) error {
	// The attempt is counted by the same statement that reads the hash.
	var want []byte
	err := s.pool.QueryRow(ctx, `UPDATE contact_methods SET attempts = attempts + 1
		WHERE id = $1 AND user_id = $2 AND attempts < 5 AND code_expires_at > $3 RETURNING code_hash`,
		id, userID, now).Scan(&want)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBadCode
	}
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(want, digest(id, code)) != 1 {
		return ErrBadCode
	}
	_, err = s.pool.Exec(ctx, "UPDATE contact_methods SET verified_at = now(), code_hash = NULL, code_expires_at = NULL WHERE id = $1", id)
	return err
}

func (s *Store) Delete(ctx context.Context, userID, id string) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM contact_methods WHERE id = $1 AND user_id = $2", id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return directory.ErrNotFound
	}
	return err
}

func (s *Store) Get(ctx context.Context, userID string) (Settings, error) {
	var out Settings
	if err := s.pool.QueryRow(ctx, "SELECT notify_changes FROM users WHERE id = $1", userID).Scan(&out.NotifyChanges); err != nil {
		return out, directory.Translate(err)
	}
	rows, err := s.pool.Query(ctx, `SELECT id, kind, address, verified_at IS NOT NULL FROM contact_methods
		WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return out, err
	}
	if out.Methods, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Method]); err != nil {
		return out, err
	}
	rows, err = s.pool.Query(ctx, `SELECT contact_id, delay_minutes FROM notification_rules
		WHERE user_id = $1 ORDER BY delay_minutes, id`, userID)
	if err != nil {
		return out, err
	}
	out.Rules, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Rule])
	return out, err
}

// SaveRules replaces the rules. Only the person's own verified contacts are accepted.
func (s *Store) SaveRules(ctx context.Context, userID string, rules []Rule, notifyChanges bool) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE users SET notify_changes = $2 WHERE id = $1", userID, notifyChanges); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM notification_rules WHERE user_id = $1", userID); err != nil {
			return err
		}
		for _, r := range rules {
			if r.DelayMinutes < 0 || r.DelayMinutes > 1440 {
				return ErrInvalid
			}
			tag, err := tx.Exec(ctx, `INSERT INTO notification_rules (user_id, contact_id, delay_minutes)
				SELECT $1, id, $3 FROM contact_methods
				WHERE id::text = $2 AND user_id = $1 AND verified_at IS NOT NULL`, userID, r.ContactID, r.DelayMinutes)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrInvalid
			}
		}
		return nil
	}))
}

// Plan says where and when to notify a person. An inactive person gets nothing.
func (s *Store) Plan(ctx context.Context, q Querier, userID string) (string, []Delivery, error) {
	var lang, email string
	err := q.QueryRow(ctx, "SELECT language, email FROM users WHERE id = $1 AND active", userID).Scan(&lang, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	rows, err := q.Query(ctx, `SELECT c.kind, c.address, r.delay_minutes FROM notification_rules r
		JOIN contact_methods c ON c.id = r.contact_id WHERE r.user_id = $1 ORDER BY r.delay_minutes, r.id`, userID)
	if err != nil {
		return "", nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Delivery])
	if err == nil && len(out) == 0 {
		out = []Delivery{{Provider: "email", Address: email}}
	}
	return lang, out, err
}

// WithoutRules returns which of these people depend on the safety net.
func (s *Store) WithoutRules(ctx context.Context, ids []string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id::text FROM users u WHERE u.id::text = ANY($1)
		AND NOT EXISTS (SELECT 1 FROM notification_rules r WHERE r.user_id = u.id)`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
```

- [ ] **Step 5: ver passar** — mesmo comando → `ok`.
- [ ] **Step 6: commit** — `feat: add contact methods and notification rules`.

---

### Task 2: políticas de escalonamento

**Files:**
- Create: `internal/escalation/policy.go`, `internal/escalation/store.go`
- Modify: `internal/catalog/catalog.go` (campo `PolicyID` e `SetPolicy`)
- Test: `internal/escalation/policy_test.go`, `internal/escalation/store_test.go`

**Interfaces:**
- Produces: `escalation.Policy{ID, TeamID, Name string; Repeat int; Steps []Step}`, `Step{Targets []Target; WaitMinutes int}`, `Target{Kind, ID, Provider, Address string}` (`Kind`: `schedule`, `user`, `channel`); `Validate(Policy) error`; `At(steps, repeat, run int) (index int, ok bool)`; `ErrInvalid`; `NewStore(pool, contacts *contact.Store, queue *outbox.Store, oncall OnCaller)` (os três últimos só são usados na Task 5); `Policies(ctx, teamID)`, `Policy(ctx, id)`, `Save(ctx, actorID, Policy) (string, error)`, `Delete(ctx, actorID, id)`; `catalog.Store.SetPolicy(ctx, actorID, serviceID, policyID string) error` (`""` remove).

- [ ] **Step 1: teste puro que falha**

```go
package escalation

import "testing"

func TestAt(t *testing.T) {
	for _, c := range []struct {
		steps, repeat, run, index int
		ok                        bool
	}{
		{2, 0, 0, 0, true}, {2, 0, 1, 1, true}, {2, 0, 2, 0, false},
		{2, 1, 2, 0, true}, {2, 1, 3, 1, true}, {2, 1, 4, 0, false},
		{0, 9, 0, 0, false},
	} {
		if i, ok := At(c.steps, c.repeat, c.run); i != c.index || ok != c.ok {
			t.Errorf("At(%d,%d,%d) = %d,%v", c.steps, c.repeat, c.run, i, ok)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Policy{Name: "p", Steps: []Step{{WaitMinutes: 15, Targets: []Target{{Kind: "user", ID: "u"}}}}}
	if err := Validate(ok); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]Policy{
		"no name":  {Steps: ok.Steps},
		"no steps": {Name: "p"},
		"repeat":   {Name: "p", Repeat: 10, Steps: ok.Steps},
		"wait":     {Name: "p", Steps: []Step{{WaitMinutes: 0, Targets: ok.Steps[0].Targets}}},
		"empty":    {Name: "p", Steps: []Step{{WaitMinutes: 1}}},
		"address":  {Name: "p", Steps: []Step{{WaitMinutes: 1, Targets: []Target{{Kind: "channel", Provider: "slack"}}}}},
		"extra":    {Name: "p", Steps: []Step{{WaitMinutes: 1, Targets: []Target{{Kind: "channel", Provider: "teams", Address: "x"}}}}},
	} {
		if Validate(p) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
```

- [ ] **Step 2: `policy.go`**

```go
// Package escalation decides who hears about an alert, and when.
package escalation

import (
	"errors"
	"slices"
	"strings"
)

var ErrInvalid = errors.New("invalid policy")

type Target struct {
	Kind     string `json:"kind"`               // schedule, user or channel
	ID       string `json:"id,omitempty"`       // schedule or user
	Provider string `json:"provider,omitempty"` // channel only
	Address  string `json:"address,omitempty"`  // channel only
}

type Step struct {
	Targets     []Target `json:"targets"`
	WaitMinutes int      `json:"waitMinutes"`
}

type Policy struct {
	ID     string `json:"id"`
	TeamID string `json:"teamId"`
	Name   string `json:"name"`
	Repeat int    `json:"repeat"`
	Steps  []Step `json:"steps"`
}

var (
	addressed = []string{"slack", "telegram", "email"}
	fixed     = []string{"discord", "rocketchat", "teams", "webhook"}
)

func Validate(p Policy) error {
	if strings.TrimSpace(p.Name) == "" || p.Repeat < 0 || p.Repeat > 9 || len(p.Steps) == 0 || len(p.Steps) > 10 {
		return ErrInvalid
	}
	for _, s := range p.Steps {
		if s.WaitMinutes < 1 || s.WaitMinutes > 1440 || len(s.Targets) == 0 || len(s.Targets) > 20 {
			return ErrInvalid
		}
		for _, t := range s.Targets {
			ok := false
			switch t.Kind {
			case "schedule", "user":
				ok = t.ID != ""
			case "channel":
				ok = slices.Contains(addressed, t.Provider) && t.Address != "" ||
					slices.Contains(fixed, t.Provider) && t.Address == ""
			}
			if !ok {
				return ErrInvalid
			}
		}
	}
	return nil
}

// At returns the step to run after run steps have already run.
func At(steps, repeat, run int) (int, bool) {
	if steps == 0 || run >= steps*(repeat+1) {
		return 0, false
	}
	return run % steps, true
}
```

- [ ] **Step 3: teste do store que falha** (`store_test.go`)

```go
func seed(t *testing.T, pool *pgxpool.Pool) (ana, team, service string) {
	t.Helper()
	ctx := context.Background()
	q := func(sql string, args ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return
	}
	ana = q(`INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'en', 'UTC')`)
	team = q("INSERT INTO teams (name) VALUES ('Platform')")
	service = q("INSERT INTO services (team_id, name) VALUES ($1, 'payments')", team)
	return
}

func TestPolicyCRUD(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	s := NewStore(pool, nil, nil, nil)
	services := catalog.NewStore(pool)
	p := Policy{TeamID: team, Name: "Default", Steps: []Step{{WaitMinutes: 5, Targets: []Target{{Kind: "user", ID: ana}}}}}
	id, err := s.Save(ctx, ana, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := services.SetPolicy(ctx, ana, service, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, ana, id); !errors.Is(err, directory.ErrConflict) {
		t.Fatalf("deleted a policy in use: %v", err)
	}
	// A schedule of another team is not a valid target.
	p.Name, p.Steps[0].Targets[0] = "Other", Target{Kind: "schedule", ID: "01900000-0000-7000-8000-000000000000"}
	if _, err := s.Save(ctx, ana, p); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := services.SetPolicy(ctx, ana, service, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, ana, id); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 4: `store.go`**

```go
type OnCaller interface {
	OnCall(ctx context.Context, scheduleID string, at time.Time) ([]string, error)
}

type Store struct {
	pool     *pgxpool.Pool
	contacts *contact.Store
	queue    *outbox.Store
	oncall   OnCaller
}

func NewStore(pool *pgxpool.Pool, contacts *contact.Store, queue *outbox.Store, oncall OnCaller) *Store {
	return &Store{pool, contacts, queue, oncall}
}

const selectPolicies = "SELECT id, team_id, name, repeat, steps FROM escalation_policies"

func (s *Store) Policies(ctx context.Context, teamID string) ([]Policy, error) {
	rows, err := s.pool.Query(ctx, selectPolicies+" WHERE team_id = $1 ORDER BY lower(name)", teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Policy])
}

func (s *Store) Policy(ctx context.Context, id string) (Policy, error) {
	rows, err := s.pool.Query(ctx, selectPolicies+" WHERE id = $1", id)
	if err != nil {
		return Policy{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Policy])
	return p, directory.Translate(err)
}

// Save creates p when it has no id and replaces it otherwise.
func (s *Store) Save(ctx context.Context, actorID string, p Policy) (string, error) {
	p.Name = strings.TrimSpace(p.Name)
	if err := Validate(p); err != nil {
		return "", err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, step := range p.Steps {
			for _, t := range step.Targets {
				var ok bool
				var err error
				switch t.Kind {
				case "schedule":
					err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schedules WHERE id::text = $1 AND team_id = $2)",
						t.ID, p.TeamID).Scan(&ok)
				case "user":
					err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE id::text = $1 AND active)", t.ID).Scan(&ok)
				default:
					ok = true
				}
				if err != nil {
					return err
				}
				if !ok {
					return ErrInvalid
				}
			}
		}
		action := "update"
		var err error
		if p.ID == "" {
			action = "create"
			err = tx.QueryRow(ctx, "INSERT INTO escalation_policies (team_id, name, repeat, steps) VALUES ($1,$2,$3,$4) RETURNING id",
				p.TeamID, p.Name, p.Repeat, p.Steps).Scan(&p.ID)
		} else {
			err = tx.QueryRow(ctx, "UPDATE escalation_policies SET name=$2, repeat=$3, steps=$4 WHERE id=$1 RETURNING id",
				p.ID, p.Name, p.Repeat, p.Steps).Scan(&p.ID)
		}
		if err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, action, "policy", p.ID)
	})
	return p.ID, directory.Translate(err)
}

func (s *Store) Delete(ctx context.Context, actorID, id string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM escalation_policies WHERE id = $1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return directory.Audit(ctx, tx, actorID, "delete", "policy", id)
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return directory.ErrConflict // a service still uses it
	}
	return directory.Translate(err)
}
```

`outbox.Store` é criado na Task 3; até lá declare `type Store struct{}` em `internal/outbox/outbox.go`.

- [ ] **Step 5: catalog** — em `Service` acrescentar `PolicyID *string \`json:"policyId"\``; no `SELECT` de `Services` incluir `s.policy_id` e no `Scan` `&v.PolicyID`; e:

```go
// SetPolicy links a service to a policy of its own team; "" unlinks it.
func (s *Store) SetPolicy(ctx context.Context, actorID, id, policyID string) error {
	return s.change(ctx, actorID, "update", "service", id, `UPDATE services s SET policy_id = nullif($2, '')::uuid
		WHERE s.id = $1 AND ($2 = '' OR EXISTS (SELECT 1 FROM escalation_policies p
		WHERE p.id::text = $2 AND p.team_id = s.team_id))`, id, policyID)
}
```

- [ ] **Step 6: testes** — `go test ./internal/escalation/ ./internal/catalog/` → `ok`.
- [ ] **Step 7: commit** — `feat: add escalation policies`.

---

### Task 3: fila de envio

**Files:**
- Create/replace: `internal/outbox/outbox.go`
- Test: `internal/outbox/outbox_test.go`

**Interfaces:**
- Produces: `NewStore(pool)`; `Item{ID, AlertID, UserID, Kind, Provider, Address, Lang string; RunAt time.Time; Attempts int}`; `Job{Item; Also []string}`; `Enqueue(ctx, tx pgx.Tx, Item) error`; `Claim(ctx, now) (Job, bool, error)`; `Finish(ctx, now, Job, sendErr error) error`; a função `outbox.Cancel(ctx, tx, alertID) error`; `ForAlert(ctx, alertID) ([]Sent, error)`; `Late(ctx, before time.Time) (bool, error)`; `ErrPermanent`.

- [ ] **Step 1: teste que falha**

```go
func TestRetryBundleAndCancel(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	now := time.Now().Truncate(time.Second)
	add := func(address string) {
		t.Helper()
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			return s.Enqueue(ctx, tx, Item{Kind: "alert", Provider: "telegram", Address: address, Lang: "en", RunAt: now})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	claim := func(at time.Time) (Job, bool) {
		t.Helper()
		j, ok, err := s.Claim(ctx, at)
		if err != nil {
			t.Fatal(err)
		}
		return j, ok
	}
	add("1")
	at := now
	for _, wait := range []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute} {
		j, ok := claim(at)
		if !ok {
			t.Fatalf("nothing due at %v", at.Sub(now))
		}
		if _, again := claim(at); again {
			t.Fatal("claimed twice")
		}
		if err := s.Finish(ctx, at, j, errors.New("boom")); err != nil {
			t.Fatal(err)
		}
		if _, early := claim(at.Add(wait - time.Second)); early {
			t.Fatal("retried too early")
		}
		at = at.Add(wait)
	}
	j, _ := claim(at)
	_ = s.Finish(ctx, at, j, errors.New("boom"))
	if _, ok := claim(at.Add(24 * time.Hour)); ok {
		t.Fatal("fifth failure must be final")
	}
	for range 7 {
		add("2")
	}
	j, _ = claim(now)
	if len(j.Also) != 6 {
		t.Fatalf("bundle = %d", len(j.Also))
	}
	_ = s.Finish(ctx, now, j, nil)
	if _, ok := claim(now.Add(time.Hour)); ok {
		t.Fatal("bundled messages must be gone")
	}
}
```

- [ ] **Step 2: implementar**

```go
// Package outbox is the queue of messages waiting to be sent.
package outbox

var ErrPermanent = errors.New("cannot be delivered")

var backoff = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute}

type Item struct {
	ID, AlertID, UserID, Kind, Provider, Address, Lang string
	RunAt                                              time.Time
	Attempts                                           int
}

// Job is one message to send; Also are others it stands for.
type Job struct {
	Item
	Also []string
}

type Sent struct {
	UserName string     `json:"userName"`
	Kind     string     `json:"kind"`
	Provider string     `json:"provider"`
	Status   string     `json:"status"`
	Error    string     `json:"error"`
	RunAt    time.Time  `json:"runAt"`
	SentAt   *time.Time `json:"sentAt"`
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Enqueue skips a message already waiting for the same alert and destination.
func (s *Store) Enqueue(ctx context.Context, tx pgx.Tx, i Item) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at)
		SELECT nullif($1,'')::uuid, nullif($2,'')::uuid, $3, $4, $5, $6, $7
		WHERE $1 = '' OR NOT EXISTS (SELECT 1 FROM notifications WHERE alert_id = nullif($1,'')::uuid
			AND user_id IS NOT DISTINCT FROM nullif($2,'')::uuid AND kind = $3 AND provider = $4
			AND address = $5 AND run_at = $7 AND status = 'pending')`,
		i.AlertID, i.UserID, i.Kind, i.Provider, i.Address, i.Lang, i.RunAt)
	return err
}

// Claim reserves the next due message for one minute.
func (s *Store) Claim(ctx context.Context, now time.Time) (Job, bool, error) {
	var j Job
	err := s.pool.QueryRow(ctx, `UPDATE notifications SET run_at = $1::timestamptz + interval '1 minute'
		WHERE id = (SELECT id FROM notifications WHERE status = 'pending' AND run_at <= $1
			ORDER BY run_at, id FOR UPDATE SKIP LOCKED LIMIT 1)
		RETURNING id, coalesce(alert_id::text,''), coalesce(user_id::text,''), kind, provider, address, lang, attempts`, now).
		Scan(&j.ID, &j.AlertID, &j.UserID, &j.Kind, &j.Provider, &j.Address, &j.Lang, &j.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return j, false, nil
	}
	if err != nil {
		return j, false, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id FROM notifications WHERE status = 'pending' AND run_at <= $1
		AND kind = 'alert' AND provider = $2 AND address = $3 AND id <> $4`, now, j.Provider, j.Address, j.ID)
	if err != nil {
		return j, false, err
	}
	also, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if len(also)+1 > 5 && j.Kind == "alert" {
		j.Also = also
	}
	return j, true, err
}

func (s *Store) Finish(ctx context.Context, now time.Time, j Job, sendErr error) error {
	ids := append([]string{j.ID}, j.Also...)
	if sendErr == nil {
		_, err := s.pool.Exec(ctx, "UPDATE notifications SET status = 'sent', sent_at = $2, last_error = '' WHERE id = ANY($1)", ids, now)
		return err
	}
	status, next := "pending", now
	if errors.Is(sendErr, ErrPermanent) || j.Attempts >= len(backoff) {
		status = "failed"
	} else {
		next = now.Add(backoff[j.Attempts])
	}
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET status = $2, run_at = $3, attempts = attempts + 1, last_error = $4
		WHERE id = ANY($1) AND status = 'pending'`, ids, status, next, sendErr.Error())
	return err
}

// Cancel drops what has not left yet. Change notices are kept.
func Cancel(ctx context.Context, tx pgx.Tx, alertID string) error {
	_, err := tx.Exec(ctx, "UPDATE notifications SET status = 'canceled' WHERE alert_id = $1 AND status = 'pending' AND kind = 'alert'", alertID)
	return err
}

func (s *Store) ForAlert(ctx context.Context, alertID string) ([]Sent, error) {
	rows, err := s.pool.Query(ctx, `SELECT coalesce(u.name,''), n.kind, n.provider, n.status, n.last_error, n.run_at, n.sent_at
		FROM notifications n LEFT JOIN users u ON u.id = n.user_id WHERE n.alert_id = $1 ORDER BY n.id`, alertID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Sent])
}

// Late reports whether something has been waiting since before the given time.
func (s *Store) Late(ctx context.Context, before time.Time) (bool, error) {
	var late bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM notifications WHERE status = 'pending' AND run_at < $1)", before).Scan(&late)
	return late, err
}
```

- [ ] **Step 3: testes e commit** — `go test ./internal/outbox/` → `ok`; `feat: add the notification queue`.

---

### Task 4: executar a política e ciclo do alerta

**Files:**
- Create: `internal/escalation/run.go`, `internal/directory/oncall.go`
- Modify: `internal/alert/store.go`
- Test: `internal/escalation/run_test.go`

**Interfaces:**
- Consumes: `contact.Store.Plan`, `outbox.Store.Enqueue`, `outbox.Cancel`, `At`.
- Produces: `directory.Store.OnCall(ctx, scheduleID, at)`; `escalation.Store.Tick(ctx, now time.Time, lang string) (bool, error)`; `EscalateNow(ctx, actorID, alertID string) error`; `alert.Store.Create(ctx, actorID, serviceID, title, details string, priority int) (string, error)`; `alert.NewStore(pool)` passa a cancelar envios; `Alert` ganha `StepsRun int`, `NextStepAt *time.Time`, `Exhausted bool`, `HasPolicy bool` (json `stepsRun`, `nextStepAt`, `exhausted`, `hasPolicy`).

- [ ] **Step 1: `oncall.go`**

```go
// OnCall returns who is on duty in a schedule at a given instant.
func (st *Store) OnCall(ctx context.Context, scheduleID string, at time.Time) ([]string, error) {
	sc, err := st.Schedule(ctx, scheduleID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil // the schedule was deleted after the policy was saved
	}
	if err != nil {
		return nil, err
	}
	members, err := st.ActiveMembers(ctx, sc.TeamID)
	if err != nil {
		return nil, err
	}
	overrides, err := st.Overrides(ctx, sc.ID, at, at.Add(time.Minute))
	if err != nil {
		return nil, err
	}
	engine, err := sc.Engine(members)
	if err != nil {
		return nil, err
	}
	return engine.OnCall(EngineOverrides(overrides, members), at), nil
}
```

- [ ] **Step 2: teste que falha** (`run_test.go`, usa `seed` da Task 2)

```go
type nobody struct{}

func (nobody) OnCall(context.Context, string, time.Time) ([]string, error) { return nil, nil }

func TestEscalatesUntilAcknowledged(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	ana, team, service := seed(t, pool)
	queue := outbox.NewStore(pool)
	s := NewStore(pool, contact.NewStore(pool), queue, nobody{})
	id, err := s.Save(ctx, ana, Policy{TeamID: team, Name: "p", Repeat: 0, Steps: []Step{
		{WaitMinutes: 5, Targets: []Target{{Kind: "user", ID: ana}}},
		{WaitMinutes: 5, Targets: []Target{{Kind: "channel", Provider: "teams"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.NewStore(pool).SetPolicy(ctx, ana, service, id); err != nil {
		t.Fatal(err)
	}
	alerts := alert.NewStore(pool)
	alertID, err := alerts.Create(ctx, ana, service, "Disk full", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(time.Second)
	tick := func(at time.Time, want bool) {
		t.Helper()
		did, err := s.Tick(ctx, at, "en")
		if err != nil || did != want {
			t.Fatalf("tick at %v = %v %v", at.Sub(now), did, err)
		}
	}
	count := func() int { list, _ := queue.ForAlert(ctx, alertID); return len(list) }
	tick(now, true)
	tick(now.Add(4*time.Minute), false)
	if count() != 1 {
		t.Fatalf("step 1 queued %d", count())
	}
	tick(now.Add(5*time.Minute), true)
	if count() != 2 {
		t.Fatalf("step 2 queued %d", count())
	}
	tick(now.Add(10*time.Minute), true) // runs out
	a, _, _ := alerts.Get(ctx, alertID)
	if !a.Exhausted || a.NextStepAt != nil || a.Status != "open" {
		t.Fatalf("alert = %+v", a)
	}
	if err := alerts.Move(ctx, ana, alertID, "acked"); err != nil {
		t.Fatal(err)
	}
	for _, n := range must(queue.ForAlert(ctx, alertID)) {
		if n.Status == "pending" {
			t.Fatal("acknowledging must cancel what is waiting")
		}
	}
	if err := s.EscalateNow(ctx, ana, alertID); !errors.Is(err, directory.ErrConflict) {
		t.Fatal(err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
```

- [ ] **Step 3: `run.go`**

```go
// Tick runs the next step of one due alert and reports whether it found one.
func (s *Store) Tick(ctx context.Context, now time.Time, lang string) (bool, error) {
	found := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var alertID string
		var policyID *string
		var run int
		err := tx.QueryRow(ctx, `SELECT a.id, v.policy_id, a.steps_run FROM alerts a JOIN services v ON v.id = a.service_id
			WHERE a.status = 'open' AND a.next_step_at <= $1
			ORDER BY a.next_step_at FOR UPDATE OF a SKIP LOCKED LIMIT 1`, now).Scan(&alertID, &policyID, &run)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		var repeat int
		var steps []Step
		if policyID != nil {
			if err := tx.QueryRow(ctx, "SELECT repeat, steps FROM escalation_policies WHERE id = $1", *policyID).
				Scan(&repeat, &steps); err != nil {
				return err
			}
		}
		index, ok := At(len(steps), repeat, run)
		if !ok {
			if _, err := tx.Exec(ctx, "UPDATE alerts SET next_step_at = NULL, exhausted = $2 WHERE id = $1", alertID, policyID != nil); err != nil {
				return err
			}
			if policyID == nil {
				return nil
			}
			return event(ctx, tx, alertID, "exhausted")
		}
		reached, err := s.send(ctx, tx, alertID, steps[index], now, lang)
		if err != nil {
			return err
		}
		next := now.Add(time.Duration(steps[index].WaitMinutes) * time.Minute)
		if reached == 0 {
			next = now // nobody there: move on at once
			if err := event(ctx, tx, alertID, "skipped"); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE alerts SET steps_run = $2, next_step_at = $3 WHERE id = $1", alertID, run+1, next)
		return err
	})
	return found, err
}

func (s *Store) send(ctx context.Context, tx pgx.Tx, alertID string, step Step, now time.Time, lang string) (int, error) {
	reached := 0
	seen := map[string]bool{}
	for _, t := range step.Targets {
		var users []string
		switch t.Kind {
		case "user":
			users = []string{t.ID}
		case "schedule":
			var err error
			if users, err = s.oncall.OnCall(ctx, t.ID, now); err != nil {
				return 0, err
			}
		case "channel":
			reached++
			if err := s.queue.Enqueue(ctx, tx, outbox.Item{AlertID: alertID, Kind: "alert",
				Provider: t.Provider, Address: t.Address, Lang: lang, RunAt: now}); err != nil {
				return 0, err
			}
		}
		for _, id := range users {
			if seen[id] {
				continue
			}
			seen[id] = true
			userLang, plan, err := s.contacts.Plan(ctx, tx, id)
			if err != nil {
				return 0, err
			}
			if len(plan) > 0 {
				reached++
			}
			for _, d := range plan {
				if err := s.queue.Enqueue(ctx, tx, outbox.Item{AlertID: alertID, UserID: id, Kind: "alert",
					Provider: d.Provider, Address: d.Address, Lang: userLang,
					RunAt: now.Add(time.Duration(d.DelayMinutes) * time.Minute)}); err != nil {
					return 0, err
				}
			}
		}
	}
	return reached, nil
}

func event(ctx context.Context, tx pgx.Tx, alertID, kind string) error {
	_, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind) VALUES ($1,$2)", alertID, kind)
	return err
}

// EscalateNow brings the next step forward.
func (s *Store) EscalateNow(ctx context.Context, actorID, alertID string) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE alerts SET next_step_at = now() WHERE id = $1 AND status = 'open' AND next_step_at IS NOT NULL", alertID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrConflict
		}
		if _, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind, actor_id) VALUES ($1,'escalated',$2)", alertID, actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "escalate", "alert", alertID)
	}))
}
```

- [ ] **Step 4: `alert/store.go`**
  - No `INSERT` de `receive`, incluir a coluna `next_step_at` com o valor `(SELECT CASE WHEN policy_id IS NOT NULL THEN now() END FROM services WHERE id = $1)`. O `ON CONFLICT DO UPDATE` não toca nela (repetição não reinicia).
  - No ramo `a.Resolved`, depois do `UPDATE`: `next_step_at = NULL` no mesmo `SET`, chamar `outbox.Cancel(ctx, tx, id)` e `notifyChange(ctx, tx, id, "")`.
  - Em `Move`, acrescentar `next_step_at = NULL` ao `UPDATE`, chamar `outbox.Cancel` e `notifyChange(ctx, tx, id, actorID)`.
  - `selectAlerts` ganha `a.steps_run, a.next_step_at, a.exhausted, s.policy_id IS NOT NULL` e `scan` os campos.
  - Novo:

```go
// Create opens an alert by hand.
func (s *Store) Create(ctx context.Context, actorID, serviceID, title, details string, priority int) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 200 || len(details) > 4000 || priority < 1 || priority > 5 {
		return "", ErrInvalid
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO alerts (service_id, dedup_key, title, details, labels, annotations, priority, next_step_at)
			SELECT id, 'manual:' || uuidv7(), $2, $3, '{}', '{}', $4, CASE WHEN policy_id IS NOT NULL THEN now() END
			FROM services WHERE id = $1 RETURNING id`, serviceID, title, details, priority).Scan(&id); err != nil {
			return err
		}
		if err := event(ctx, tx, id, "opened", actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "alert", id)
	})
	return id, directory.Translate(err)
}

// notifyChange tells, once per destination, the people who were warned and asked for updates.
func notifyChange(ctx context.Context, tx pgx.Tx, alertID, actorID string) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at)
		SELECT DISTINCT n.alert_id, n.user_id, 'change', n.provider, n.address, n.lang, now()
		FROM notifications n JOIN users u ON u.id = n.user_id
		WHERE n.alert_id = $1 AND n.kind = 'alert' AND n.status = 'sent' AND u.notify_changes
		AND u.id::text <> $2`, alertID, actorID)
	return err
}
```

  com `var ErrInvalid = errors.New("invalid alert")`.

- [ ] **Step 5: testes e commit** — `go test ./internal/escalation/ ./internal/alert/ ./internal/api/` → `ok`; `feat: run escalation steps and cancel on acknowledge`.

---

### Task 5: links de ação e envio

**Files:**
- Create: `internal/ack/ack.go`, `internal/dispatch/dispatch.go`
- Modify: `internal/settings/providers.go` (`Deliver`, `EmailProvider`), `internal/settings/general.go` (campo `EmailProvider`), `internal/i18n/locales/{en,pt-BR,es}.json`
- Test: `internal/ack/ack_test.go`, `internal/dispatch/dispatch_test.go`

**Interfaces:**
- Produces: `ack.New(key []byte) *Signer` (nil sem chave); `Sign(alertID, userID string, expires time.Time) string`; `Parse(token string, now time.Time) (alertID, userID string, ok bool)`; `settings.Store.Deliver(ctx, kind string, m notify.Message) error` (envolve `outbox.ErrPermanent` se desligado); `dispatch.Dispatcher{Queue, Settings, Alerts, Links, Catalog, DefaultLanguage}`; `Run(ctx, now) error`; `SendCode(ctx, kind, address, code, lang string) error`.

- [ ] **Step 1: testes que falham**

```go
func TestLinks(t *testing.T) {
	s, now := New(bytes.Repeat([]byte{1}, 32)), time.Now()
	token := s.Sign("alert", "user", now.Add(time.Hour))
	if a, u, ok := s.Parse(token, now); !ok || a != "alert" || u != "user" {
		t.Fatal("round trip")
	}
	if _, _, ok := s.Parse(token, now.Add(2*time.Hour)); ok {
		t.Fatal("expired")
	}
	if _, _, ok := s.Parse("x"+token, now); ok {
		t.Fatal("tampered")
	}
	if _, _, ok := New(bytes.Repeat([]byte{2}, 32)).Parse(token, now); ok {
		t.Fatal("other key")
	}
	if New(nil) != nil {
		t.Fatal("no key, no signer")
	}
}
```

```go
func TestSendsWithALinkAndNoDetails(t *testing.T) {
	var got map[string]string
	hook := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer hook.Close()
	ctx, pool := context.Background(), dbtest.New(t)
	// seed: user, team, service (copie de escalation/store_test.go), depois:
	cfg, _ := settings.NewStore(pool, bytes.Repeat([]byte{7}, 32))
	if err := cfg.SaveProvider(ctx, ana, "webhook", true, notify.Config{URL: hook.URL}, "k"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveGeneral(ctx, ana, settings.General{Organization: "x", Timezone: "UTC", PublicURL: "https://s.example"}); err != nil {
		t.Fatal(err)
	}
	alerts, queue := alert.NewStore(pool), outbox.NewStore(pool)
	id, _ := alerts.Create(ctx, ana, service, "Disk full", "password=hunter2", 1)
	cat, _ := i18n.New()
	d := &Dispatcher{Queue: queue, Settings: cfg, Alerts: alerts, Links: ack.New(bytes.Repeat([]byte{7}, 32)), Catalog: cat, DefaultLanguage: "en"}
	now := time.Now()
	_ = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return queue.Enqueue(ctx, tx, outbox.Item{AlertID: id, UserID: ana, Kind: "alert", Provider: "webhook", Lang: "en", RunAt: now})
	})
	if err := d.Run(ctx, now); err != nil {
		t.Fatal(err)
	}
	all := got["subject"] + got["text"]
	if !strings.Contains(all, "Disk full") || !strings.Contains(all, "https://s.example/a/") || strings.Contains(all, "hunter2") {
		t.Fatalf("message = %q", all)
	}
}
```

- [ ] **Step 2: `ack.go`**

```go
// Package ack signs the links that let a person act on one alert without signing in.
package ack

type Signer struct{ key []byte }

// New derives its own key, so a link can never be confused with stored secrets.
func New(secret []byte) *Signer {
	if len(secret) == 0 {
		return nil
	}
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("seriema ack link"))
	return &Signer{m.Sum(nil)}
}

func (s *Signer) mac(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *Signer) Sign(alertID, userID string, expires time.Time) string {
	p := base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%s|%s|%d", alertID, userID, expires.Unix()))
	return p + "." + s.mac(p)
}

func (s *Signer) Parse(token string, now time.Time) (string, string, bool) {
	p, sig, found := strings.Cut(token, ".")
	if s == nil || !found || !hmac.Equal([]byte(sig), []byte(s.mac(p))) {
		return "", "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(p)
	parts := strings.Split(string(raw), "|")
	if err != nil || len(parts) != 3 {
		return "", "", false
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || now.Unix() >= exp {
		return "", "", false
	}
	return parts[0], parts[1], true
}
```

- [ ] **Step 3: settings** — extrair de `Test` a leitura de config e segredo para `load(ctx, kind) (enabled bool, c notify.Config, secret string, err error)`, e acrescentar:

```go
// Deliver sends m through an enabled provider. "email" picks SMTP or Resend.
func (s *Store) Deliver(ctx context.Context, kind string, m notify.Message) error {
	if kind == "email" {
		var err error
		if kind, err = s.EmailProvider(ctx); err != nil {
			return err
		}
	}
	enabled, c, secret, err := s.load(ctx, kind)
	if err != nil || !enabled {
		return fmt.Errorf("%w: provider %s is not available", outbox.ErrPermanent, kind)
	}
	return notify.Send(ctx, kind, c, secret, m)
}

// EmailProvider is the chosen e-mail provider, or the first enabled one.
func (s *Store) EmailProvider(ctx context.Context) (string, error) {
	var kind string
	err := s.pool.QueryRow(ctx, `SELECT p.kind FROM providers p, settings s
		WHERE p.enabled AND p.kind IN ('smtp', 'resend')
		ORDER BY p.kind = s.email_provider DESC, p.kind = 'smtp' DESC LIMIT 1`).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: no e-mail provider is enabled", outbox.ErrPermanent)
	}
	return kind, err
}
```

  `General` ganha `EmailProvider string \`json:"emailProvider"\``, lido e gravado junto dos outros campos, com `slices.Contains([]string{"", "smtp", "resend"}, g.EmailProvider)` na validação.

- [ ] **Step 4: textos** (`internal/i18n/locales`)

| chave | en | pt-BR | es |
|---|---|---|---|
| `msg.alert.subject` | `[P{priority}] {title}` | `[P{priority}] {title}` | `[P{priority}] {title}` |
| `msg.alert.text` | `Alert: {title}\nService: {service} · Team: {team}` | `Alerta: {title}\nServiço: {service} · Time: {team}` | `Alerta: {title}\nServicio: {service} · Equipo: {team}` |
| `msg.acked` | `Acknowledged: {title}` | `Reconhecido: {title}` | `Reconocido: {title}` |
| `msg.closed` | `Closed: {title}` | `Fechado: {title}` | `Cerrado: {title}` |
| `msg.summary` | `{count} alerts are waiting for you.` | `{count} alertas esperando por você.` | `{count} alertas le están esperando.` |
| `msg.code.subject` | `Seriema verification code` | `Código de verificação do Seriema` | `Código de verificación de Seriema` |
| `msg.code.text` | `Your code is {code}. It expires in 10 minutes.` | `Seu código é {code}. Vale por 10 minutos.` | `Su código es {code}. Vence en 10 minutos.` |

- [ ] **Step 5: `dispatch.go`**

```go
// Package dispatch writes the message for a queued item and sends it.
package dispatch

type Dispatcher struct {
	Queue           *outbox.Store
	Settings        *settings.Store
	Alerts          *alert.Store
	Links           *ack.Signer // nil without a secret key
	Catalog         *i18n.Catalog
	DefaultLanguage string
}

func (d *Dispatcher) text(lang, key string, pairs ...string) string {
	return strings.NewReplacer(pairs...).Replace(d.Catalog.T(lang, key))
}

// Run sends everything that is due.
func (d *Dispatcher) Run(ctx context.Context, now time.Time) error {
	for {
		job, ok, err := d.Queue.Claim(ctx, now)
		if err != nil || !ok {
			return err
		}
		m, err := d.message(ctx, job, now)
		if err == nil {
			err = d.Settings.Deliver(ctx, job.Provider, m)
		}
		if err := d.Queue.Finish(ctx, now, job, err); err != nil {
			return err
		}
	}
}

func (d *Dispatcher) message(ctx context.Context, j outbox.Job, now time.Time) (notify.Message, error) {
	g, err := d.Settings.General(ctx)
	if err != nil {
		return notify.Message{}, err
	}
	base := strings.TrimRight(g.PublicURL, "/")
	link := func(path string) string {
		if base == "" {
			return ""
		}
		return "\n" + base + path
	}
	m := notify.Message{To: j.Address}
	if n := len(j.Also) + 1; n > 1 {
		m.Subject = d.text(j.Lang, "msg.summary", "{count}", strconv.Itoa(n))
		m.Text = m.Subject + link("/alerts")
		return m, nil
	}
	a, _, err := d.Alerts.Get(ctx, j.AlertID)
	if err != nil {
		return m, err
	}
	pairs := []string{"{title}", a.Title, "{priority}", strconv.Itoa(a.Priority), "{service}", a.ServiceName, "{team}", a.TeamName}
	if j.Kind == "change" {
		m.Subject = d.text(j.Lang, "msg."+a.Status, pairs...)
		m.Text = m.Subject + link("/alerts/"+a.ID)
		return m, nil
	}
	m.Subject = d.text(j.Lang, "msg.alert.subject", pairs...)
	path := "/alerts/" + a.ID
	if j.UserID != "" && d.Links != nil {
		path = "/a/" + d.Links.Sign(a.ID, j.UserID, now.Add(24*time.Hour))
	}
	m.Text = d.text(j.Lang, "msg.alert.text", pairs...) + link(path)
	return m, nil
}

// SendCode delivers a verification code right away.
func (d *Dispatcher) SendCode(ctx context.Context, kind, address, code, lang string) error {
	return d.Settings.Deliver(ctx, kind, notify.Message{To: address,
		Subject: d.text(lang, "msg.code.subject"), Text: d.text(lang, "msg.code.text", "{code}", code)})
}
```

- [ ] **Step 6: testes e commit** — `go test ./internal/ack/ ./internal/dispatch/ ./internal/settings/` → `ok`; `feat: send queued notifications with signed action links`.

---

### Task 6: API, laço de execução e saúde

**Files:**
- Create: `internal/api/policies.go`, `internal/api/contacts.go`, `internal/api/acklink.go`, `internal/api/escalation_test.go`
- Modify: `internal/api/{server,alerts,services,schedules,respond,api_test}.go`, `cmd/seriema/main.go`

**Rotas**

| Rota | Quem | Faz |
|---|---|---|
| `GET /api/teams/{id}/policies` | logado | lista |
| `POST /api/teams/{id}/policies` | `managing` | cria |
| `PUT /api/policies/{id}`, `DELETE /api/policies/{id}` | gestor do time | altera, exclui |
| `GET /api/channels` | logado | providers ligados (`[]string`) |
| `PUT /api/services/{id}/policy` | admin | `{policyId}` |
| `GET /api/me/notifications` | logado | `contact.Settings` |
| `PUT /api/me/notifications` | logado | `{rules, notifyChanges}` |
| `POST /api/me/contacts` | logado | `{kind, address}` e envia o código |
| `POST /api/me/contacts/{id}/code` | logado | reenvia |
| `POST /api/me/contacts/{id}/verify` | logado | `{code}` |
| `DELETE /api/me/contacts/{id}` | logado | remove |
| `POST /api/alerts` | logado | `{serviceId, title, details, priority}` |
| `POST /api/alerts/{id}/escalate` | quem pode agir | antecipa |
| `GET /api/alerts/{id}` | logado | acrescenta `notifications` |
| `GET /api/ack/{token}` | link | `{title, serviceName, teamName, priority, status, language}` |
| `POST /api/ack/{token}/{action}` | link | `ack` ou `close` |

- [ ] **Step 1: teste que falha** (`escalation_test.go`)

```go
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
```

  Em `newClient`, preencher os novos `Deps` (`Contacts`, `Policies`, `Queue`, `Links`, `Dispatch`, `CodeLimiter`).

- [ ] **Step 2: implementar**
  - `server.go`: novos campos em `Deps` e as rotas da tabela. `/healthz`:

```go
public("GET /healthz", func(w http.ResponseWriter, r *http.Request) error {
	late, err := s.Queue.Late(r.Context(), time.Now().Add(-5*time.Minute))
	if err != nil {
		return err
	}
	if late {
		return apiError{503, "queue_late"}
	}
	w.WriteHeader(204)
	return nil
})
```

  - `respond.go`: `escalation.ErrInvalid`, `contact.ErrInvalid` e `alert.ErrInvalid` → `errInvalid`; `contact.ErrBadCode` → `apiError{400, "bad_code"}`; novo `errDelivery = apiError{502, "delivery_failed"}`.
  - `contacts.go`, envio do código:

```go
func (s *server) sendCode(r *http.Request, me directory.User, kind, address, code string) error {
	if !s.CodeLimiter.Allow(me.ID) {
		return errTooMany
	}
	if err := s.Dispatch.SendCode(r.Context(), kind, address, code, me.Language); err != nil {
		log.Printf("verification code: %v", err)
		return errDelivery
	}
	return nil
}
```

  `addContact` chama `Contacts.Add` e `sendCode`, responde `201 {"id": id}`. `verifyContact` decodifica `{code}` e chama `Contacts.Verify(..., time.Now())`.
  - `policies.go`: `createPolicy` força `TeamID` do caminho e `ID = ""`; `updatePolicy` e `deletePolicy` carregam a política, checam `s.canManage(r, me, p.TeamID)` e mantêm o `TeamID` salvo.
  - `acklink.go`:

```go
// linked resolves a signed link to its alert and person.
func (s *server) linked(r *http.Request) (alert.Alert, directory.User, error) {
	alertID, userID, ok := s.Links.Parse(r.PathValue("token"), time.Now())
	if !ok {
		return alert.Alert{}, directory.User{}, errNotFound
	}
	u, err := s.Store.User(r.Context(), userID)
	if err != nil || !u.Active {
		return alert.Alert{}, directory.User{}, errNotFound
	}
	a, _, err := s.Alerts.Get(r.Context(), alertID)
	return a, u, err
}
```

  As duas rotas usam `IngestLimiter.Allow("ack:" + host do RemoteAddr)`; a de ação aceita só `ack` e `close` e chama `Alerts.Move(ctx, u.ID, a.ID, "acked"|"closed")`.
  - `alerts.go`: `createAlert`, `escalateAlert` (exige `canAct`), e `getAlert` acrescenta `"notifications"` de `Queue.ForAlert`.
  - `schedules.go`, em `onCall`: juntar os ids de plantão, chamar `Contacts.WithoutRules` e acrescentar `"unreachable": [...ids]` em cada entrada.
  - `main.go`:

```go
contacts, queue := contact.NewStore(pool), outbox.NewStore(pool)
dir := directory.NewStore(pool)
alerts := alert.NewStore(pool)
policies := escalation.NewStore(pool, contacts, queue, dir)
links := ack.New(cfg.SecretKey)
sender := &dispatch.Dispatcher{Queue: queue, Settings: cfgStore, Alerts: alerts, Links: links,
	Catalog: cat, DefaultLanguage: cfg.DefaultLanguage}
go work(ctx, policies, sender, cfgStore, cfg.DefaultLanguage)
```

```go
// work advances escalations and drains the queue every few seconds.
func work(ctx context.Context, p *escalation.Store, d *dispatch.Dispatcher, s *settings.Store, fallback string) {
	for range time.Tick(5 * time.Second) {
		g, err := s.General(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
			continue
		}
		for {
			did, err := p.Tick(ctx, time.Now(), cmp.Or(g.Language, fallback))
			if err != nil {
				log.Printf("escalation: %v", err)
			}
			if err != nil || !did {
				break
			}
		}
		if err := d.Run(ctx, time.Now()); err != nil {
			log.Printf("dispatch: %v", err)
		}
	}
}
```

- [ ] **Step 3: testes e commit** — `GOTOOLCHAIN=go1.26.12 rtk proxy go test ./...` → `ok`; `feat: expose escalation over HTTP and run the worker`.

---

### Task 7: Perfil — contatos e regras

**Files:**
- Create: `web/src/components/Notifications.tsx`
- Modify: `web/src/api.ts`, `web/src/pages/Profile.tsx`, `web/src/locales/*.json`

**Interfaces:**
- Produces (em `api.ts`):

```ts
export type ContactKind = 'email' | 'telegram' | 'slack'
export type Contact = { id: string; kind: ContactKind; address: string; verified: boolean }
export type NotifyRule = { contactId: string; delayMinutes: number }
export type NotifySettings = { methods: Contact[]; rules: NotifyRule[]; notifyChanges: boolean }
export type Target = { kind: 'schedule' | 'user' | 'channel'; id?: string; provider?: string; address?: string }
export type Step = { targets: Target[]; waitMinutes: number }
export type Policy = { id: string; teamId: string; name: string; repeat: number; steps: Step[] }
export type SentNotice = { userName: string; kind: 'alert' | 'change'; provider: string; status: 'pending' | 'sent' | 'failed' | 'canceled'; error: string; runAt: string; sentAt: string | null }
```

  `Service` ganha `policyId: string | null`; `Alert` ganha `stepsRun`, `nextStepAt: string | null`, `exhausted`, `hasPolicy`; `AlertEvent['kind']` ganha `'escalated' | 'skipped' | 'exhausted'`; `General` ganha `emailProvider`; `OnCallEntry` ganha `unreachable: string[]`.

- [ ] **Step 1: componente**

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type ContactKind, type NotifySettings } from '../api'
import { ErrorText, Field } from './Field'
import { Select } from './Select'

export function Notifications() {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [data, setData] = useState<NotifySettings>()
  const [kind, setKind] = useState<ContactKind>('email')
  const load = () => run(async () => setData(await api<NotifySettings>('GET', '/me/notifications')))
  useEffect(() => { void load() }, [])
  if (!data) return <ErrorText code={error} />

  const verified = data.methods.filter((m) => m.verified)
  const save = async (next: Partial<NotifySettings>) => {
    const body = { rules: data.rules, notifyChanges: data.notifyChanges, ...next }
    if (await run(() => api('PUT', '/me/notifications', body))) await load()
  }
  const change = async (action: () => Promise<unknown>) => {
    await run(action)
    // The contact may have been saved even when the code could not be sent.
    setData(await api<NotifySettings>('GET', '/me/notifications'))
  }
  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const address = String(new FormData(form).get('address'))
    await change(() => api('POST', '/me/contacts', { kind, address }))
    form.reset()
  }
  async function verify(e: FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault()
    const code = String(new FormData(e.currentTarget).get('code')).trim()
    if (await run(() => api('POST', `/me/contacts/${id}/verify`, { code }))) await load()
  }

  return (
    <section className="settings" aria-labelledby="notify-title">
      <h2 id="notify-title">{t('notify.title')}</h2>
      <ErrorText code={error} />
      <ul className="contacts">
        {data.methods.map((m) => (
          <li key={m.id}>
            <span><strong>{t(`notify.kind_${m.kind}`)}</strong> {m.address}</span>
            <span className={`tag ${m.verified ? 'on' : 'warn'}`}>{t(m.verified ? 'notify.verified' : 'notify.pending')}</span>
            {!m.verified && (
              <form onSubmit={(e) => void verify(e, m.id)}>
                <Field label={t('notify.code')} name="code" inputMode="numeric" autoComplete="one-time-code" maxLength={6} />
                <button>{t('notify.verify')}</button>
                <button type="button" className="quiet" onClick={() => void change(() => api('POST', `/me/contacts/${m.id}/code`))}>{t('notify.resend')}</button>
              </form>
            )}
            <button className="danger" onClick={() => void change(() => api('DELETE', `/me/contacts/${m.id}`))}>{t('action.remove')}</button>
          </li>
        ))}
      </ul>
      <form className="inline" onSubmit={(e) => void add(e)}>
        <Select label={t('notify.channel')} value={kind} onChange={(v) => setKind(v as ContactKind)}
          options={(['email', 'telegram', 'slack'] as const).map((value) => ({ value, label: t(`notify.kind_${value}`) }))} />
        <Field label={t(`notify.address_${kind}`)} name="address" type={kind === 'email' ? 'email' : 'text'} />
        <button>{t('notify.add')}</button>
      </form>

      <h2>{t('notify.rules')}</h2>
      {data.rules.length === 0 && <p>{t('notify.safetyNet')}</p>}
      <ul className="contacts">
        {data.rules.map((r, i) => {
          const m = data.methods.find((x) => x.id === r.contactId)
          return (
            <li key={`${r.contactId}-${r.delayMinutes}`}>
              <span>{t('notify.rule', { contact: m ? `${t(`notify.kind_${m.kind}`)} ${m.address}` : '', count: r.delayMinutes })}</span>
              <button className="danger" onClick={() => void save({ rules: data.rules.filter((_, j) => j !== i) })}>{t('action.remove')}</button>
            </li>
          )
        })}
      </ul>
      {verified.length > 0 && <AddRule methods={verified} onAdd={(rule) => void save({ rules: [...data.rules, rule] })} />}
      <label className="switch">
        {t('notify.changes')}
        <input type="checkbox" role="switch" checked={data.notifyChanges} onChange={(e) => void save({ notifyChanges: e.target.checked })} />
      </label>
    </section>
  )
}

function AddRule({ methods, onAdd }: { methods: NotifySettings['methods']; onAdd: (r: { contactId: string; delayMinutes: number }) => void }) {
  const { t } = useTranslation()
  const [contactId, setContact] = useState(methods[0].id)
  return (
    <form className="inline" onSubmit={(e) => { e.preventDefault(); onAdd({ contactId, delayMinutes: Number(new FormData(e.currentTarget).get('delay')) }) }}>
      <Select label={t('notify.contact')} value={contactId} onChange={setContact}
        options={methods.map((m) => ({ value: m.id, label: `${t(`notify.kind_${m.kind}`)} ${m.address}` }))} />
      <Field label={t('notify.delay')} name="delay" type="number" min={0} max={1440} defaultValue={0} />
      <button>{t('notify.addRule')}</button>
    </form>
  )
}
```

- [ ] **Step 2:** em `Profile.tsx`, renderizar `<Notifications />` depois do formulário de preferências.
- [ ] **Step 3:** CSS no fim de `styles.css`:

```css
.contacts { list-style: none; margin: 0; padding: 0; display: grid; gap: .5rem; }
.contacts li { display: flex; flex-wrap: wrap; align-items: center; gap: .75rem; padding: .7rem .9rem; border: 1px solid var(--line); border-radius: 8px; }
.contacts li > span:first-child { margin-right: auto; overflow-wrap: anywhere; }
.contacts form, form.inline { display: flex; flex-wrap: wrap; align-items: end; gap: .6rem; }
```

- [ ] **Step 4: textos** (`notify.*` e `error.*`)

| chave | en | pt-BR | es |
|---|---|---|---|
| `notify.title` | How to reach me | Como me avisar | Cómo avisarme |
| `notify.channel` | Channel | Canal | Canal |
| `notify.contact` | Contact | Contato | Contacto |
| `notify.kind_email` | E-mail | E-mail | Correo |
| `notify.kind_telegram` | Telegram | Telegram | Telegram |
| `notify.kind_slack` | Slack | Slack | Slack |
| `notify.address_email` | E-mail address | Endereço de e-mail | Dirección de correo |
| `notify.address_telegram` | Chat ID | ID do chat | ID del chat |
| `notify.address_slack` | Member ID | ID de membro | ID de miembro |
| `notify.add` | Add contact | Adicionar contato | Agregar contacto |
| `notify.verified` | Verified | Verificado | Verificado |
| `notify.pending` | Not verified | Não verificado | Sin verificar |
| `notify.code` | Code | Código | Código |
| `notify.verify` | Verify | Verificar | Verificar |
| `notify.resend` | Send again | Reenviar | Reenviar |
| `notify.rules` | When to notify me | Quando me avisar | Cuándo avisarme |
| `notify.safetyNet` | No rules yet: alerts go to your account e-mail right away. | Sem regras: os alertas vão na hora para o e-mail da sua conta. | Sin reglas: las alertas van de inmediato al correo de su cuenta. |
| `notify.rule` | {{contact}} after {{count}} min | {{contact}} após {{count}} min | {{contact}} tras {{count}} min |
| `notify.delay` | After how many minutes | Depois de quantos minutos | Después de cuántos minutos |
| `notify.addRule` | Add rule | Adicionar regra | Agregar regla |
| `notify.changes` | Tell me when someone else acknowledges or closes | Avisar quando outra pessoa reconhecer ou fechar | Avisarme cuando otra persona reconozca o cierre |
| `error.bad_code` | Wrong or expired code. | Código errado ou vencido. | Código incorrecto o vencido. |
| `error.delivery_failed` | Saved, but the message could not be sent. Check the provider. | Salvo, mas a mensagem não saiu. Confira o provider. | Guardado, pero el mensaje no se envió. Revise el proveedor. |

- [ ] **Step 5:** `yarn --cwd web test && yarn --cwd web build` → verde; commit `feat: let people manage contacts and rules`.

---

### Task 8: políticas do time e do serviço

**Files:**
- Create: `web/src/components/TeamPolicies.tsx`, `web/src/components/PolicyForm.tsx`
- Modify: `web/src/pages/TeamDetail.tsx` (aba `policies`, ícone `send`), `web/src/components/Integrations.tsx`, `web/src/locales/*.json`

- [ ] **Step 1: `PolicyForm.tsx`**

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, type PersonRef, type Policy, type Schedule, type Step, type Target, type User } from '../api'
import { useSortable } from '../useSortable'
import { Field } from './Field'
import { Icon } from './Icon'
import { Select } from './Select'

type Row = Step & { key: string }
const addressed = ['slack', 'telegram', 'email']
const newRow = (): Row => ({ key: crypto.randomUUID(), waitMinutes: 15, targets: [] })

export function PolicyForm({ teamId, policy, onSave, onCancel }: {
  teamId: string; policy?: Policy; onSave: (p: Omit<Policy, 'id' | 'teamId'>) => void; onCancel: () => void
}) {
  const { t } = useTranslation()
  const [rows, setRows] = useState<Row[]>(() => policy?.steps.map((s) => ({ ...s, key: crypto.randomUUID() })) ?? [newRow()])
  const [schedules, setSchedules] = useState<Schedule[]>([])
  const [people, setPeople] = useState<PersonRef[]>([])
  const [channels, setChannels] = useState<string[]>([])
  useEffect(() => {
    void api<Schedule[]>('GET', `/teams/${teamId}/schedules`).then(setSchedules)
    void api<User[]>('GET', '/users').then((u) => setPeople(u.filter((x) => x.active)))
    void api<string[]>('GET', '/channels').then(setChannels)
  }, [teamId])
  const sort = useSortable<HTMLOListElement>(rows.map((r) => r.key), (keys) => setRows(keys.map((k) => rows.find((r) => r.key === k)!)))
  const patch = (key: string, p: Partial<Row>) => setRows((all) => all.map((r) => (r.key === key ? { ...r, ...p } : r)))

  const label = (x: Target) =>
    x.kind === 'schedule' ? schedules.find((s) => s.id === x.id)?.name ?? '…'
      : x.kind === 'user' ? people.find((p) => p.id === x.id)?.name ?? '…'
        : `${t(`policy.channel_${x.provider}`)}${x.address ? ` ${x.address}` : ''}`
  const options = [
    ...schedules.map((s) => ({ value: `schedule:${s.id}`, label: `${t('policy.schedule')}: ${s.name}` })),
    ...people.map((p) => ({ value: `user:${p.id}`, label: p.name })),
    ...channels.map((c) => (c === 'smtp' || c === 'resend' ? 'email' : c))
      .filter((c, i, all) => all.indexOf(c) === i)
      .map((c) => ({ value: `channel:${c}`, label: t(`policy.channel_${c}`) })),
  ]
  function addTarget(row: Row, value: string) {
    const [kind, id] = value.split(':')
    let target: Target = { kind: kind as Target['kind'], id }
    if (kind === 'channel') {
      const address = addressed.includes(id) ? window.prompt(t(`policy.address_${id}`))?.trim() : ''
      if (address === undefined || (addressed.includes(id) && !address)) return
      target = { kind: 'channel', provider: id, ...(address && { address }) }
    }
    patch(row.key, { targets: [...row.targets, target] })
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    onSave({ name: String(form.get('name')), repeat: Number(form.get('repeat')), steps: rows.map(({ targets, waitMinutes }) => ({ targets, waitMinutes })) })
  }

  return (
    <form onSubmit={submit}>
      <Field label={t('field.name')} name="name" defaultValue={policy?.name} />
      <ol className="steps" ref={sort.ref}>
        {rows.map((row, i) => (
          <li key={row.key}>
            <button type="button" className="grip" {...sort.handle(row.key)} aria-label={t('policy.move', { n: i + 1 })}><Icon name="grip" /></button>
            <strong>{t('policy.step', { n: i + 1 })}</strong>
            <ul className="chips">
              {row.targets.map((x, j) => (
                <li key={j}>{label(x)}
                  <button type="button" aria-label={t('action.remove')} onClick={() => patch(row.key, { targets: row.targets.filter((_, k) => k !== j) })}><Icon name="close" /></button>
                </li>
              ))}
            </ul>
            <Select label={t('policy.addTarget')} value="" onChange={(v) => addTarget(row, v)} options={options} />
            <Field label={t('policy.wait')} type="number" min={1} max={1440} value={row.waitMinutes}
              onChange={(e) => patch(row.key, { waitMinutes: Number(e.target.value) })} />
            {rows.length > 1 && <button type="button" className="danger" onClick={() => setRows(rows.filter((r) => r.key !== row.key))}>{t('policy.removeStep')}</button>}
          </li>
        ))}
      </ol>
      <button type="button" className="quiet" disabled={rows.length >= 10} onClick={() => setRows([...rows, newRow()])}>{t('policy.addStep')}</button>
      <Field label={t('policy.repeat')} name="repeat" type="number" min={0} max={9} defaultValue={policy?.repeat ?? 0} />
      <div className="dialog-actions">
        <button type="button" className="quiet" onClick={onCancel}>{t('action.cancel')}</button>
        <button>{t('action.save')}</button>
      </div>
    </form>
  )
}
```

- [ ] **Step 2: `TeamPolicies.tsx`** — mesmo molde de `TeamSchedules.tsx`:

```tsx
export function TeamPolicies({ teamId, canManage }: { teamId: string; canManage: boolean }) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<Policy[]>()
  const [open, setOpen] = useState<{ policy?: Policy }>()
  const load = () => run(async () => setList(await api<Policy[]>('GET', `/teams/${teamId}/policies`)))
  useEffect(() => { void load() }, [teamId])
  const done = async (action: () => Promise<unknown>) => {
    if (await run(action)) { setOpen(undefined); await load() }
  }
  return (
    <>
      <div className="tools">
        {canManage && <button className="end" onClick={() => { clear(); setOpen({}) }}><Icon name="plus" />{t('policy.new')}</button>}
      </div>
      {!open && <ErrorText code={error} />}
      {list?.length === 0 && <p className="empty">{t('policy.none')}</p>}
      <ul className="contacts">
        {list?.map((p) => (
          <li key={p.id}>
            <span><strong>{p.name}</strong> {t('policy.summary', { count: p.steps.length, repeat: p.repeat })}</span>
            {canManage && <button className="quiet" onClick={() => { clear(); setOpen({ policy: p }) }}>{t('policy.edit')}</button>}
            {canManage && <button className="danger" onClick={() => window.confirm(t('policy.confirmDelete', { name: p.name })) && void done(() => api('DELETE', `/policies/${p.id}`))}>{t('action.delete')}</button>}
          </li>
        ))}
      </ul>
      {open && (
        <Modal title={open.policy ? open.policy.name : t('policy.new')} onClose={() => setOpen(undefined)}>
          <ErrorText code={error} />
          <PolicyForm teamId={teamId} policy={open.policy} onCancel={() => setOpen(undefined)}
            onSave={(body) => void done(() => open.policy
              ? api('PUT', `/policies/${open.policy.id}`, body)
              : api('POST', `/teams/${teamId}/policies`, body))} />
        </Modal>
      )}
    </>
  )
}
```

- [ ] **Step 3:** em `TeamDetail.tsx`, `<NavLink to={`/teams/${id}/policies`}><Icon name="send" />{t('policy.title')}</NavLink>` e `{tab === 'policies' && <TeamPolicies teamId={team.id} canManage={canManage} />}`.
- [ ] **Step 4:** em `Integrations.tsx`, carregar `Promise.all(teams.map((x) => api<Policy[]>('GET', `/teams/${x.id}/policies`)))` e, em cada cartão de serviço:

```tsx
<Select label={t('policy.of')} value={s.policyId ?? ''}
  onChange={(v) => void run(() => api('PUT', `/services/${s.id}/policy`, { policyId: v })).then(load)}
  options={[{ value: '', label: t('policy.noneOption') },
    ...policies.filter((p) => p.teamId === s.teamId).map((p) => ({ value: p.id, label: p.name }))]} />
{!s.policyId && <p className="warning">{t('policy.silent')}</p>}
```

- [ ] **Step 5:** CSS:

```css
.steps { list-style: none; margin: 0; padding: 0; display: grid; gap: .7rem; }
.steps > li { display: grid; gap: .6rem; padding: .8rem; border: 1px solid var(--line); border-radius: 8px; }
.chips { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: .4rem; }
.chips li { display: flex; align-items: center; gap: .3rem; padding: .2rem .3rem .2rem .6rem; border: 1px solid var(--line); border-radius: 99px; }
.warning { color: var(--warn); }
dialog:has(.steps) { width: min(36rem, calc(100vw - 2rem)); }
dialog:has(.steps) .dialog-body { max-height: 70vh; overflow-y: auto; }
```

- [ ] **Step 6: textos** `policy.*`

| chave | en | pt-BR | es |
|---|---|---|---|
| `title` | Policies | Políticas | Políticas |
| `new` | New policy | Nova política | Nueva política |
| `edit` | Edit | Editar | Editar |
| `none` | No policy yet. Without one, alerts notify nobody. | Nenhuma política. Sem ela, os alertas não avisam ninguém. | Sin políticas. Sin ellas, las alertas no avisan a nadie. |
| `summary` | {{count}} steps, repeats {{repeat}} | {{count}} passos, repete {{repeat}} | {{count}} pasos, repite {{repeat}} |
| `confirmDelete` | Delete policy {{name}}? | Excluir a política {{name}}? | ¿Eliminar la política {{name}}? |
| `step` | Step {{n}} | Passo {{n}} | Paso {{n}} |
| `move` | Move step {{n}} | Mover o passo {{n}} | Mover el paso {{n}} |
| `schedule` | Schedule | Escala | Turno |
| `addTarget` | Add who to notify | Adicionar quem avisar | Agregar a quién avisar |
| `wait` | Minutes until the next step | Minutos até o próximo passo | Minutos hasta el siguiente paso |
| `addStep` | Add step | Adicionar passo | Agregar paso |
| `removeStep` | Remove step | Remover passo | Quitar paso |
| `repeat` | Repeat from the start (times) | Repetir do início (vezes) | Repetir desde el inicio (veces) |
| `of` | Escalation policy | Política de escalonamento | Política de escalado |
| `noneOption` | None | Nenhuma | Ninguna |
| `silent` | Alerts for this service notify nobody. | Alertas deste serviço não avisam ninguém. | Las alertas de este servicio no avisan a nadie. |
| `channel_slack` | Slack channel | Canal do Slack | Canal de Slack |
| `channel_telegram` | Telegram group | Grupo do Telegram | Grupo de Telegram |
| `channel_email` | E-mail | E-mail | Correo |
| `channel_discord` | Discord | Discord | Discord |
| `channel_rocketchat` | Rocket.Chat | Rocket.Chat | Rocket.Chat |
| `channel_teams` | Teams | Teams | Teams |
| `channel_webhook` | Webhook | Webhook | Webhook |
| `address_slack` | Channel name or ID | Nome ou ID do canal | Nombre o ID del canal |
| `address_telegram` | Group chat ID | ID do chat do grupo | ID del chat del grupo |
| `address_email` | E-mail address | Endereço de e-mail | Dirección de correo |

- [ ] **Step 7:** `yarn --cwd web test && yarn --cwd web build` → verde; commit `feat: manage escalation policies in the UI`.

---

### Task 9: alerta, link, plantão e configurações

**Files:**
- Create: `web/src/pages/Ack.tsx`, `web/src/components/NewAlert.tsx`
- Modify: `web/src/App.tsx`, `web/src/pages/{AlertDetail,Alerts,OnCall}.tsx`, `web/src/components/GeneralSettings.tsx`, `web/src/locales/*.json`

- [ ] **Step 1: `Ack.tsx`** (sem login)

```tsx
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type AlertStatus } from '../api'
import { ErrorText } from '../components/Field'
import { Gate } from '../components/Gate'

type Linked = { title: string; serviceName: string; teamName: string; priority: number; status: AlertStatus; language: string }

export function Ack({ token }: { token: string }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [alert, setAlert] = useState<Linked>()
  const load = () => run(async () => {
    const a = await api<Linked>('GET', `/ack/${token}`)
    await i18n.changeLanguage(a.language)
    setAlert(a)
  })
  useEffect(() => { void load() }, [token])
  const act = async (action: 'ack' | 'close') => {
    if (await run(() => api('POST', `/ack/${token}/${action}`))) await load()
  }
  return (
    <Gate title={alert?.title ?? t('ack.title')}>
      <ErrorText code={error} />
      {alert && (
        <>
          <p><span className={`priority p${alert.priority}`}>P{alert.priority}</span> {alert.serviceName} · {alert.teamName}</p>
          <p><span className={`tag ${alert.status}`}>{t(`alerts.${alert.status}`)}</span></p>
          <div className="buttons">
            {alert.status === 'open' && <button onClick={() => void act('ack')}>{t('alerts.ack')}</button>}
            {alert.status !== 'closed' && <button className="quiet" onClick={() => void act('close')}>{t('alerts.close')}</button>}
          </div>
        </>
      )}
    </Gate>
  )
}
```

  Em `App.tsx`, antes de `if (state.kind === 'loading')`:

```tsx
const linked = window.location.pathname.match(/^\/a\/([\w.-]+)$/)
if (linked) return <Ack token={linked[1]} />
```

  e no `useEffect` retornar cedo quando `location.pathname.startsWith('/a/')`.

- [ ] **Step 2: `AlertDetail.tsx`** — `Detail` ganha `notifications: SentNotice[]`. No cabeçalho, junto dos botões:

```tsx
{canAct && alert.status === 'open' && alert.nextStepAt && (
  <button className="quiet" onClick={() => void escalate()}>{t('alerts.escalate')}</button>
)}
```

```ts
async function escalate() {
  if (await run(() => api('POST', `/alerts/${id}/escalate`))) await load()
}
```

  Antes da linha do tempo:

```tsx
{!alert.hasPolicy && alert.status === 'open' && <p className="warning">{t('policy.silent')}</p>}
{alert.exhausted && <p className="warning">{t('alerts.exhausted')}</p>}
{alert.nextStepAt && <p>{t('alerts.next', { at: when.format(new Date(alert.nextStepAt)) })}</p>}
{notifications.length > 0 && (
  <>
    <h2>{t('alerts.notices')}</h2>
    <ul className="contacts">
      {notifications.map((n, i) => (
        <li key={i}>
          <span>{n.userName || t('alerts.channel')} · {n.provider} · <time dateTime={n.sentAt ?? n.runAt}>{when.format(new Date(n.sentAt ?? n.runAt))}</time>
            {n.error && <small className="error"> {n.error}</small>}</span>
          <span className={`tag ${n.status === 'sent' ? 'on' : n.status === 'failed' ? 'warn' : ''}`}>{t(`alerts.send_${n.status}`)}</span>
        </li>
      ))}
    </ul>
  </>
)}
```

- [ ] **Step 3: `NewAlert.tsx`** e botão em `Alerts.tsx` (`<button className="end">{t('alerts.new')}</button>`):

```tsx
export function NewAlert({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { error, run } = useAsync()
  const [services, setServices] = useState<{ id: string; name: string; teamName: string }[]>([])
  const [serviceId, setService] = useState('')
  const [priority, setPriority] = useState('2')
  useEffect(() => { void run(async () => setServices(await api('GET', '/services/names'))) }, [])
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    await run(async () => {
      const { id } = await api<{ id: string }>('POST', '/alerts', {
        serviceId, priority: Number(priority), title: form.get('title'), details: form.get('details'),
      })
      navigate(`/alerts/${id}`)
    })
  }
  return (
    <Modal title={t('alerts.new')} onClose={onClose}>
      <form onSubmit={(e) => void submit(e)}>
        <Select label={t('alerts.service')} value={serviceId} onChange={setService}
          options={services.map((s) => ({ value: s.id, label: `${s.name} · ${s.teamName}` }))} />
        <Field label={t('alerts.titleField')} name="title" maxLength={200} />
        <Field label={t('alerts.details')} name="details" required={false} maxLength={4000} />
        <Select label={t('alerts.priority')} value={priority} onChange={setPriority}
          options={[1, 2, 3, 4, 5].map((n) => ({ value: String(n), label: `P${n}` }))} />
        <ErrorText code={error} />
        <div className="dialog-actions">
          <button type="button" className="quiet" onClick={onClose}>{t('action.cancel')}</button>
          <button disabled={!serviceId}>{t('alerts.open_new')}</button>
        </div>
      </form>
    </Modal>
  )
}
```

  `GET /api/services` é só de admin, então adicionar `GET /api/services/names` (logado) em `internal/api/services.go`, devolvendo `id`, `name`, `teamName` sem chaves, com um teste em `services_test.go`: `b.expect(200, "GET", "/api/services/names", nil)` para um membro.

- [ ] **Step 4: `OnCall.tsx`** — ao lado de cada nome cujo id está em `entry.unreachable`: `<span className="tag warn">{t('oncall.noRules')}</span>`.
- [ ] **Step 5: `GeneralSettings.tsx`** — `Select` "E-mail enviado por" com as opções `''` (automático), `smtp`, `resend`, gravando `emailProvider` junto dos outros campos.
- [ ] **Step 6: textos**

| chave | en | pt-BR | es |
|---|---|---|---|
| `ack.title` | Alert | Alerta | Alerta |
| `alerts.escalate` | Escalate now | Escalar agora | Escalar ahora |
| `alerts.exhausted` | The policy ran out and nobody acknowledged. | A política se esgotou e ninguém reconheceu. | La política se agotó y nadie reconoció. |
| `alerts.next` | Next escalation: {{at}} | Próximo escalonamento: {{at}} | Siguiente escalado: {{at}} |
| `alerts.notices` | Notifications | Avisos | Avisos |
| `alerts.channel` | Channel | Canal | Canal |
| `alerts.send_pending` | Waiting | Na fila | En cola |
| `alerts.send_sent` | Sent | Enviado | Enviado |
| `alerts.send_failed` | Failed | Falhou | Falló |
| `alerts.send_canceled` | Canceled | Cancelado | Cancelado |
| `alerts.event_escalated` | {{name}} escalated | {{name}} escalou | {{name}} escaló |
| `alerts.event_skipped` | Nobody to notify in this step | Ninguém para avisar neste passo | Nadie a quien avisar en este paso |
| `alerts.event_exhausted` | Policy ran out | Política esgotada | Política agotada |
| `alerts.new` | New alert | Novo alerta | Nueva alerta |
| `alerts.service` | Service | Serviço | Servicio |
| `alerts.titleField` | Title | Título | Título |
| `alerts.details` | Details | Detalhes | Detalles |
| `alerts.priority` | Priority | Prioridade | Prioridad |
| `alerts.open_new` | Open alert | Abrir alerta | Abrir alerta |
| `oncall.noRules` | No contact rules | Sem regras de aviso | Sin reglas de aviso |
| `settings.emailProvider` | Send e-mail with | E-mail enviado por | Correo enviado por |
| `settings.automatic` | Automatic | Automático | Automático |

- [ ] **Step 7:** `yarn --cwd web test && yarn --cwd web build`; commit `feat: show escalation on alerts and add the action link page`.

---

### Task 10: teste de ponta a ponta, documentação e publicação

**Files:**
- Create: `web/e2e/escalation.spec.ts`, `website/docs/escalation.md` (+ `pt-BR` e `es`)
- Modify: `README*.md`

- [ ] **Step 1: teste de navegador** — roda depois de `basics.spec.ts` (mesma base; acrescentar `workers: 1` ao `playwright.config.ts`, senão os dois arquivos rodam em paralelo). O próprio teste sobe um servidor HTTP que recebe o webhook:

```ts
import { createServer } from 'node:http'
import { expect, test } from '@playwright/test'

test('a manual alert reaches the webhook and the link acknowledges it', async ({ page }) => {
  const got: { subject: string; text: string }[] = []
  const hook = createServer((req, res) => {
    let body = ''
    req.on('data', (c) => (body += c))
    req.on('end', () => { got.push(JSON.parse(body)); res.end() })
  })
  await new Promise<void>((done) => hook.listen(9911, '0.0.0.0', done))
  const H = { 'X-Requested-With': 'seriema' }
  const req = page.request
  await req.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const me = await (await req.get('/api/me')).json()
  await req.put('/api/settings', { headers: H, data: { organization: 'e2e', publicUrl: process.env.SERIEMA_E2E_URL ?? 'http://localhost:8080', language: 'pt-BR', timezone: 'UTC', emailProvider: '' } })
  await req.put('/api/providers/webhook', { headers: H, data: { enabled: true, config: { url: 'http://host.docker.internal:9911/' }, secret: 'k' } })
  const team = await (await req.post('/api/teams', { headers: H, data: { name: 'Escalonamento' } })).json()
  const svc = await (await req.post('/api/services', { headers: H, data: { teamId: team.id, name: 'api' } })).json()
  const policy = await (await req.post(`/api/teams/${team.id}/policies`, { headers: H, data: {
    name: 'p', repeat: 0, steps: [{ waitMinutes: 5, targets: [{ kind: 'user', id: me.id }, { kind: 'channel', provider: 'webhook' }] }] } })).json()
  await req.put(`/api/services/${svc.id}/policy`, { headers: H, data: { policyId: policy.id } })
  await req.post('/api/alerts', { headers: H, data: { serviceId: svc.id, title: 'BancoFora', priority: 1 } })

  await expect.poll(() => got.length, { timeout: 30_000 }).toBeGreaterThan(0)
  expect(got[0].subject).toContain('BancoFora')
  expect(got[0].text).toContain('/alerts/')
  await page.goto('/alerts')
  await page.getByRole('link', { name: 'BancoFora' }).click()
  await expect(page.getByRole('main')).toContainText('Avisos')
  await page.getByRole('button', { name: 'Reconhecer' }).click()
  await expect(page.getByRole('main')).toContainText('Reconhecido')
  hook.close()
})
```

  O link pessoal (`/a/…`) é coberto em Go (`dispatch` e `api`), porque exige um servidor de e-mail. Acrescentar em `internal/api/escalation_test.go` um caso com token válido: assinar com o `ack.New` usado pelo servidor de teste, `GET` (200, status continua `open`) e `POST .../ack` (204).
  No `uitest.yml`, acrescentar `extra_hosts: ["host.docker.internal:host-gateway"]` ao serviço `seriema`.

- [ ] **Step 2:** rodar na cópia de teste: `up -d --build --wait`, `SERIEMA_E2E_URL=http://localhost:8082 yarn --cwd web playwright test` → 2 passed; `down -v`.
- [ ] **Step 3: docs** nos três idiomas: criar política, ligar ao serviço, cadastrar contato e regras, URL pública para os links, e o aviso de que **sem ligação e SMS um alerta de madrugada pode não acordar ninguém** (também no README).
- [ ] **Step 4:** `yarn --cwd website build` → 3 idiomas sem link quebrado.
- [ ] **Step 5:** commit `docs: explain escalation`; `docker compose up -d --build --wait`; conferir `curl -s -o /dev/null -w '%{http_code}' localhost:8080/healthz` → 204.
