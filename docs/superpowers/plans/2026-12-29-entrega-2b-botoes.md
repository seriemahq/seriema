# Entrega 2b: botões no Telegram e no Slack — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** reconhecer e fechar um alerta por botões na própria mensagem do Telegram ou do Slack, com a mensagem acompanhando o estado.

**Architecture:** o envio passa a devolver a referência da mensagem e a anexar botões. Ouvintes (long polling no Telegram, Socket Mode no Slack) recebem os toques, sem URL pública, em uma única réplica escolhida por advisory lock. O laço de envio edita as mensagens cujo alerta mudou de estado.

**Tech Stack:** Go 1.26, pgx v5, Postgres 18, React 19. Uma dependência nova: `github.com/coder/websocket` (licença ISC).

**Spec:** `docs/superpowers/specs/2026-12-29-seriema-escalonamento-design.md` (§2 e §7)

## Global Constraints

- Go 1.26 (`GOTOOLCHAIN=go1.26.12`); Node sempre com `yarn`.
- Commits em inglês, terminando com `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Textos em `en`, `pt-BR` e `es`.
- Sem URL pública: Telegram por long polling, Slack por Socket Mode.
- Botões **desligados por padrão** em cada provider. No Telegram, `getUpdates` falha se o bot tiver um webhook ou outro consumidor.
- Só age quem tem um contato **verificado** daquele tipo, e é administrador, do time do serviço ou foi avisado do alerta.
- Segredos cifrados, nunca devolvidos pela API nem escritos em erro ou log.
- Baixar a dependência (`go get`) exige autorização do usuário no momento da execução.
- Testes Go: Postgres na 5433. Navegador: só na cópia `seriema-uitest` (8082).

## Arquivos

| Arquivo | Responsabilidade |
|---|---|
| `internal/db/migrations/0007_buttons.sql` | Referência da mensagem e token de app |
| `internal/notify/chat.go` | Enviar com botões, editar, chamadas do Telegram e do Slack |
| `internal/settings/buttons.go` | Token de app e quem deve ser ouvido |
| `internal/outbox/edits.go` | Referências e mensagens a atualizar |
| `internal/chat/actions.go` | Quem tocou, se pode, e a resposta |
| `internal/chat/telegram.go`, `slack.go` | Ouvintes |
| `internal/chat/listen.go` | Uma réplica só; reinicia quando a configuração muda |

---

### Task 1: esquema e configuração

**Files:** Create `internal/db/migrations/0007_buttons.sql`, `internal/settings/buttons.go`, `internal/settings/buttons_test.go`. Modify `internal/notify/notify.go` (`Config.Buttons`), `internal/settings/providers.go`, `internal/db/db_test.go` (6 → 7).

**Interfaces — Produces:** `Config.Buttons bool`; `Provider.HasAppToken bool`; `SaveAppToken(ctx, actorID, token string) error`; `Listener{Kind, Token, AppToken string}`; `Listeners(ctx) ([]Listener, error)`.

- [ ] **Step 1: migração**

```sql
ALTER TABLE providers ADD COLUMN app_secret bytea; -- Slack app-level token
ALTER TABLE notifications ADD COLUMN external_ref text NOT NULL DEFAULT '';
ALTER TABLE notifications ADD COLUMN shown_status text NOT NULL DEFAULT 'open';
ALTER TABLE notifications ADD COLUMN edit_attempts smallint NOT NULL DEFAULT 0;
ALTER TABLE notifications ADD COLUMN edit_after timestamptz;
CREATE INDEX notifications_buttons_idx ON notifications (alert_id) WHERE external_ref <> '';
```

- [ ] **Step 2: teste que falha** (`buttons_test.go`, usa `newStore`)

```go
func TestSlackButtonsNeedTheAppToken(t *testing.T) {
	ctx := context.Background()
	s, ana := newStore(t)
	c := notify.Config{Buttons: true}
	if err := s.SaveProvider(ctx, ana, "slack", true, c, "xoxb-1"); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("saved without app token: %v", err)
	}
	if err := s.SaveAppToken(ctx, ana, "xoxb-wrong"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := s.SaveAppToken(ctx, ana, "xapp-1-abc"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProvider(ctx, ana, "slack", true, c, "xoxb-1"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Listeners(ctx)
	if err != nil || len(got) != 1 || got[0] != (Listener{Kind: "slack", Token: "xoxb-1", AppToken: "xapp-1-abc"}) {
		t.Fatalf("listeners = %v %v", got, err)
	}
	list, _ := s.Providers(ctx)
	if !list[0].HasAppToken {
		t.Fatal("HasAppToken")
	}
}
```

- [ ] **Step 3: implementar.** O token de app pode ser salvo antes do provider existir, então a linha nasce desligada.

```go
package settings

type Listener struct{ Kind, Token, AppToken string }

const appOwner = "slack:app"

// SaveAppToken stores the token Slack needs to open a socket.
func (s *Store) SaveAppToken(ctx context.Context, actorID, token string) error {
	if !strings.HasPrefix(token, "xapp-") {
		return ErrInvalid
	}
	if s.box == nil {
		return ErrNoSecretKey
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO providers (kind, enabled, config, app_secret) VALUES ('slack', false, '{}', $1)
			ON CONFLICT (kind) DO UPDATE SET app_secret = $1 RETURNING id`, s.box.seal([]byte(token), appOwner)).Scan(&id); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "update", "provider", id)
	})
}

// Listeners returns the enabled providers that have buttons turned on.
func (s *Store) Listeners(ctx context.Context) ([]Listener, error) {
	if s.box == nil {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT kind, secret, app_secret FROM providers
		WHERE enabled AND kind IN ('slack', 'telegram') AND config->>'buttons' = 'true' AND secret IS NOT NULL ORDER BY kind`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Listener
	for rows.Next() {
		var kind string
		var secret, app []byte
		if err := rows.Scan(&kind, &secret, &app); err != nil {
			return nil, err
		}
		token, err := s.box.open(secret, kind)
		if err != nil {
			continue // unreadable: the provider screen already says so on test
		}
		l := Listener{Kind: kind, Token: string(token)}
		if kind == "slack" {
			plain, err := s.box.open(app, appOwner)
			if err != nil {
				continue
			}
			l.AppToken = string(plain)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
```

Em `SaveProvider`, antes do `INSERT`:

```go
if kind == "slack" && c.Buttons {
	var has bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM providers WHERE kind = 'slack' AND app_secret IS NOT NULL)").Scan(&has); err != nil {
		return err
	}
	if !has {
		return ErrSecretRequired
	}
}
```

Em `Providers`, selecionar `app_secret IS NOT NULL` e preencher `HasAppToken` (json `hasAppToken`). Uma linha criada só pelo token de app tem `secret` nulo, e a tela já a mostra como "Não configurado".

- [ ] **Step 4:** `go test ./internal/settings/ ./internal/db/` → `ok`. Commit `feat: store what Slack and Telegram buttons need`.

---

### Task 2: enviar com botões e editar

**Files:** Create `internal/notify/chat.go`, `internal/notify/chat_test.go`. Modify `internal/notify/notify.go`.

**Interfaces — Produces:** `Button{Label, Action, ID string}`; `Message.Buttons []Button`; `Post(ctx, kind, c, secret, m) (ref string, err error)` (`Send` chama `Post` e ignora a referência); `Edit(ctx, kind, secret, ref string, m Message) error`. `ref` é `<chat>/<mensagem>` no Telegram e `<canal>/<ts>` no Slack; vazio nos outros.

- [ ] **Step 1: teste que falha**

```go
func TestButtonsAndEdit(t *testing.T) {
	var path string
	var body map[string]any
	telegramURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		path, body = r.URL.Path, map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":7,"chat":{"id":-42}}}`)
	})
	m := msg
	m.Buttons = []Button{{Label: "Ack", Action: "ack", ID: "n1"}}
	ref, err := Post(ctx, "telegram", Config{}, "123:token", m)
	if err != nil || ref != "-42/7" {
		t.Fatalf("ref = %q %v", ref, err)
	}
	if !strings.Contains(fmt.Sprint(body["reply_markup"]), "ack:n1") {
		t.Fatalf("body = %v", body)
	}
	if err := Edit(ctx, "telegram", "123:token", ref, Message{Subject: "Closed"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "/editMessageText") || body["chat_id"] != "-42" || body["message_id"] != float64(7) || body["reply_markup"] != nil {
		t.Fatalf("%s %v", path, body)
	}

	slackURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		body = map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true,"channel":"C1","ts":"1.2"}`)
	})
	if ref, err = Post(ctx, "slack", Config{}, "xoxb-1", m); err != nil || ref != "C1/1.2" {
		t.Fatalf("ref = %q %v", ref, err)
	}
	if !strings.Contains(fmt.Sprint(body["blocks"]), "value:n1") {
		t.Fatalf("body = %v", body)
	}
}
```

- [ ] **Step 2: implementar**

```go
package notify

type Button struct{ Label, Action, ID string }

var slackUpdateURL = "https://slack.com/api/chat.update"

func telegramMarkup(buttons []Button) any {
	row := []map[string]string{}
	for _, b := range buttons {
		row = append(row, map[string]string{"text": b.Label, "callback_data": b.Action + ":" + b.ID})
	}
	return map[string]any{"inline_keyboard": [][]map[string]string{row}}
}

func slackPayload(channel string, m Message) map[string]any {
	text := "*" + m.Subject + "*\n" + m.Text
	p := map[string]any{"channel": channel, "text": text}
	blocks := []any{map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}}
	if len(m.Buttons) > 0 {
		var els []any
		for _, b := range m.Buttons {
			els = append(els, map[string]any{"type": "button", "action_id": b.Action, "value": b.ID,
				"text": map[string]string{"type": "plain_text", "text": b.Label}})
		}
		blocks = append(blocks, map[string]any{"type": "actions", "elements": els})
	}
	p["blocks"] = blocks // always sent, so that an edit can remove the buttons
	return p
}

type telegramResult struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int64 `json:"message_id"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"result"`
	Description string `json:"description"`
}

func telegramCall(ctx context.Context, token, method string, payload any) (telegramResult, error) {
	var res telegramResult
	out, err := post(ctx, telegramURL+"/bot"+token+"/"+method, payload, nil)
	// The URL carries the token, so it is dropped from network errors.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return res, urlErr.Err
	}
	_ = json.Unmarshal(out, &res)
	if err != nil && res.Description != "" {
		return res, fmt.Errorf("telegram: %s", res.Description)
	}
	return res, err
}

func slackCall(ctx context.Context, target, token string, payload any) (channel, ts string, err error) {
	out, err := post(ctx, target, payload, func(h http.Header, _ []byte) { h.Set("Authorization", "Bearer "+token) })
	if err != nil {
		return "", "", err
	}
	var res struct {
		OK                 bool
		Error, Channel, TS string
	}
	if err := json.Unmarshal(out, &res); err != nil || !res.OK {
		return "", "", fmt.Errorf("slack: %s", res.Error)
	}
	return res.Channel, res.TS, nil
}

// Edit replaces the text and buttons of a message already posted.
func Edit(ctx context.Context, kind, secret, ref string, m Message) error {
	chat, id, ok := strings.Cut(ref, "/")
	if !ok {
		return ErrInvalid
	}
	switch kind {
	case "telegram":
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return ErrInvalid
		}
		p := map[string]any{"chat_id": chat, "message_id": n, "text": m.Subject + "\n" + m.Text}
		if len(m.Buttons) > 0 {
			p["reply_markup"] = telegramMarkup(m.Buttons)
		}
		_, err = telegramCall(ctx, secret, "editMessageText", p)
		return err
	case "slack":
		p := slackPayload(chat, m)
		p["ts"] = id
		_, _, err := slackCall(ctx, slackUpdateURL, secret, p)
		return err
	}
	return ErrInvalid
}
```

Em `notify.go`: `Send` vira `Post` (retorna `ref`); o ramo `telegram` usa `telegramCall(..., "sendMessage", ...)` com `reply_markup` quando há botões e monta `ref` com `res.Result.Chat.ID` e `MessageID` (vazio se `MessageID == 0`); o ramo `slack` usa `slackCall(ctx, slackURL, secret, slackPayload(m.To, m))` e monta `ref` (vazio se `TS == ""`). Remover `sendSlack`. O teste `TestSlack` passa a ler `body` como `map[string]any`. `Send` fica:

```go
func Send(ctx context.Context, kind string, c Config, secret string, m Message) error {
	_, err := Post(ctx, kind, c, secret, m)
	return err
}
```

- [ ] **Step 3:** `go test ./internal/notify/` → `ok`. Commit `feat: post chat messages with buttons and edit them`.

---

### Task 3: guardar a referência e atualizar a mensagem

**Files:** Create `internal/outbox/edits.go`, `edits_test.go`. Modify `internal/settings/providers.go` (`Deliver`), `internal/dispatch/dispatch.go`, `dispatch_test.go`, `internal/i18n/locales/*.json`.

**Interfaces — Produces:** `Deliver(ctx, kind, m) (ref string, err error)` (põe `m.Buttons = nil` se o provider não tem `config.Buttons`); `EditMessage(ctx, kind, ref string, m) error`; `outbox.Store.SetRef(ctx, id, ref string) error`; `Edit{ID, AlertID, Provider, Lang, Ref string}`; `ClaimEdit(ctx, now) (Edit, bool, error)`; `Edited(ctx, id, status string, err error) error`.

- [ ] **Step 1: teste que falha**

```go
func TestMessagesAreEditedOncePerState(t *testing.T) {
	ctx, pool := context.Background(), dbtest.New(t)
	s := NewStore(pool)
	var alertID, id string
	// seed: time, serviço e alerta mínimos
	if err := pool.QueryRow(ctx, `WITH t AS (INSERT INTO teams (name) VALUES ('t') RETURNING id),
		v AS (INSERT INTO services (team_id, name) SELECT id, 's' FROM t RETURNING id)
		INSERT INTO alerts (service_id, dedup_key, title, labels, annotations, priority)
		SELECT id, 'k', 'x', '{}', '{}', 1 FROM v RETURNING id`).Scan(&alertID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO notifications (alert_id, kind, provider, lang, run_at, status)
		VALUES ($1, 'alert', 'telegram', 'en', now(), 'sent') RETURNING id`, alertID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRef(ctx, id, "-42/7"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, ok, _ := s.ClaimEdit(ctx, now); ok {
		t.Fatal("nothing changed yet")
	}
	_, _ = pool.Exec(ctx, "UPDATE alerts SET status = 'acked'")
	e, ok, err := s.ClaimEdit(ctx, now)
	if err != nil || !ok || e.Ref != "-42/7" {
		t.Fatalf("%+v %v %v", e, ok, err)
	}
	if err := s.Edited(ctx, e.ID, "acked", nil); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.ClaimEdit(ctx, now.Add(time.Hour)); ok {
		t.Fatal("edited twice")
	}
}
```

- [ ] **Step 2: `edits.go`**

```go
package outbox

type Edit struct{ ID, AlertID, Provider, Lang, Ref string }

func (s *Store) SetRef(ctx context.Context, id, ref string) error {
	_, err := s.pool.Exec(ctx, "UPDATE notifications SET external_ref = $2 WHERE id = $1", id, ref)
	return err
}

// ClaimEdit reserves a message whose alert changed since it was last written.
func (s *Store) ClaimEdit(ctx context.Context, now time.Time) (Edit, bool, error) {
	var e Edit
	err := s.pool.QueryRow(ctx, `UPDATE notifications SET edit_after = $1::timestamptz + interval '1 minute'
		WHERE id = (SELECT n.id FROM notifications n JOIN alerts a ON a.id = n.alert_id
			WHERE n.external_ref <> '' AND n.kind = 'alert' AND n.status = 'sent' AND a.status <> n.shown_status
			AND n.edit_attempts < 5 AND (n.edit_after IS NULL OR n.edit_after <= $1)
			ORDER BY n.id FOR UPDATE OF n SKIP LOCKED LIMIT 1)
		RETURNING id, alert_id, provider, lang, external_ref`, now).Scan(&e.ID, &e.AlertID, &e.Provider, &e.Lang, &e.Ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, false, nil
	}
	return e, err == nil, err
}

// Edited records the outcome. A failed edit is tried again, up to five times.
func (s *Store) Edited(ctx context.Context, id, status string, editErr error) error {
	sql := "UPDATE notifications SET shown_status = $2, edit_attempts = 0, edit_after = NULL WHERE id = $1"
	if editErr != nil {
		sql = "UPDATE notifications SET edit_attempts = edit_attempts + 1 WHERE id = $1 AND $2 <> ''"
	}
	_, err := s.pool.Exec(ctx, sql, id, status)
	return err
}
```

- [ ] **Step 3: `dispatch.go`.** Textos novos:

| chave | en | pt-BR | es |
|---|---|---|---|
| `msg.button.ack` | Acknowledge | Reconhecer | Reconocer |
| `msg.button.close` | Close | Fechar | Cerrar |

```go
func (d *Dispatcher) buttons(lang, id, status string) []notify.Button {
	var out []notify.Button
	if status == "open" {
		out = append(out, notify.Button{Label: d.text(lang, "msg.button.ack"), Action: "ack", ID: id})
	}
	if status != "closed" {
		out = append(out, notify.Button{Label: d.text(lang, "msg.button.close"), Action: "close", ID: id})
	}
	return out
}
```

Em `message`, para `j.Kind == "alert"` sem agrupamento: `m.Buttons = d.buttons(j.Lang, j.ID, a.Status)`. Em `Run`, depois de um envio sem erro e com `ref != ""`, chamar `SetRef(ctx, job.ID, ref)` antes de `Finish`. No fim de `Run`, quando não há mais envios:

```go
func (d *Dispatcher) edits(ctx context.Context, now time.Time) error {
	for {
		e, ok, err := d.Queue.ClaimEdit(ctx, now)
		if err != nil || !ok {
			return err
		}
		a, _, err := d.Alerts.Get(ctx, e.AlertID)
		if err != nil {
			return err
		}
		pairs := []string{"{title}", a.Title, "{priority}", strconv.Itoa(a.Priority), "{service}", a.ServiceName, "{team}", a.TeamName}
		subject := d.text(e.Lang, "msg.alert.subject", pairs...)
		if a.Status != "open" {
			subject = d.text(e.Lang, "msg."+a.Status, pairs...)
		}
		m := notify.Message{Subject: subject, Text: d.text(e.Lang, "msg.alert.text", pairs...), Buttons: d.buttons(e.Lang, e.ID, a.Status)}
		editErr := d.Settings.EditMessage(ctx, e.Provider, e.Ref, m)
		if err := d.Queue.Edited(ctx, e.ID, a.Status, editErr); err != nil {
			return err
		}
	}
}
```

- [ ] **Step 4:** em `dispatch_test.go`, um caso com um Telegram falso não é possível de fora do pacote `notify`; cobrir `buttons` por estado:

```go
func TestButtonsFollowTheState(t *testing.T) {
	cat, _ := i18n.New()
	d := &Dispatcher{Catalog: cat}
	for status, want := range map[string]int{"open": 2, "acked": 1, "closed": 0} {
		if got := d.buttons("pt-BR", "n", status); len(got) != want {
			t.Errorf("%s: %d buttons", status, len(got))
		}
	}
}
```

- [ ] **Step 5:** `go test ./...` → `ok`. Commit `feat: keep chat messages in step with the alert`.

---

### Task 4: quem tocou e se pode

**Files:** Create `internal/chat/actions.go`, `actions_test.go`. Modify `internal/i18n/locales/*.json`.

**Interfaces — Produces:** `Press{Provider, User, Ref, ID, Action string}`; `Actions{Pool *pgxpool.Pool; Alerts *alert.Store; Catalog *i18n.Catalog}`; `Do(ctx, Press) (reply string)`.

| chave | en | pt-BR | es |
|---|---|---|---|
| `msg.reply.acked` | Acknowledged. | Reconhecido. | Reconocido. |
| `msg.reply.closed` | Closed. | Fechado. | Cerrado. |
| `msg.reply.unknown` | Add this account in your Seriema profile and verify it to use the buttons. | Cadastre e verifique esta conta no seu Perfil do Seriema para usar os botões. | Registre y verifique esta cuenta en su Perfil de Seriema para usar los botones. |
| `msg.reply.forbidden` | You cannot act on this alert. | Você não pode agir neste alerta. | No puede actuar sobre esta alerta. |
| `msg.reply.conflict` | Someone else got there first. | Outra pessoa agiu antes. | Otra persona se adelantó. |
| `msg.reply.failed` | Something went wrong. Use the web page. | Algo deu errado. Use a tela. | Algo salió mal. Use la web. |

- [ ] **Step 1: teste que falha** — criar time, serviço, alerta, `bob` (membro, fora do time) e `ana` (admin), com contato `telegram` verificado `111` (ana) e `222` (bob), e um envio com `external_ref = '-42/7'`. Verificar:

```go
press := func(user, ref, action string) string {
	return a.Do(ctx, Press{Provider: "telegram", User: user, Ref: ref, ID: notificationID, Action: action})
}
for _, c := range []struct{ name, user, ref, action, want string }{
	{"stranger", "999", "-42/7", "ack", "msg.reply.unknown"},
	{"outsider", "222", "-42/7", "ack", "msg.reply.forbidden"},
	{"wrong message", "111", "-42/8", "ack", "msg.reply.failed"},
	{"ack", "111", "-42/7", "ack", "msg.reply.acked"},
	{"again", "111", "-42/7", "ack", "msg.reply.conflict"},
} {
	if got := press(c.user, c.ref, c.action); got != cat.T("en", c.want) {
		t.Errorf("%s: %q", c.name, got)
	}
}
```

- [ ] **Step 2: implementar**

```go
// Package chat receives button presses from Telegram and Slack.
package chat

type Press struct{ Provider, User, Ref, ID, Action string }

type Actions struct {
	Pool    *pgxpool.Pool
	Alerts  *alert.Store
	Catalog *i18n.Catalog
}

// Do applies a press and returns what to tell the person who pressed.
func (a *Actions) Do(ctx context.Context, p Press) string {
	var alertID, teamID, lang string
	// The id must belong to this very message: the callback data is not trusted alone.
	err := a.Pool.QueryRow(ctx, `SELECT al.id, s.team_id, n.lang FROM notifications n
		JOIN alerts al ON al.id = n.alert_id JOIN services s ON s.id = al.service_id
		WHERE n.id::text = $1 AND n.provider = $2 AND n.external_ref = $3`, p.ID, p.Provider, p.Ref).
		Scan(&alertID, &teamID, &lang)
	reply := func(key string) string { return a.Catalog.T(lang, "msg.reply."+key) }
	to := map[string]string{"ack": "acked", "close": "closed"}[p.Action]
	if err != nil || to == "" {
		return reply("failed")
	}
	rows, err := a.Pool.Query(ctx, `SELECT u.id, u.language, u.role = 'admin'
		OR EXISTS (SELECT 1 FROM team_members m WHERE m.team_id = $3 AND m.user_id = u.id)
		OR EXISTS (SELECT 1 FROM notifications n WHERE n.alert_id = $4 AND n.user_id = u.id)
		FROM contact_methods c JOIN users u ON u.id = c.user_id
		WHERE c.kind = $1 AND c.address = $2 AND c.verified_at IS NOT NULL AND u.active`, p.Provider, p.User, teamID, alertID)
	if err != nil {
		return reply("failed")
	}
	type person struct {
		ID, Lang string
		Allowed  bool
	}
	people, err := pgx.CollectRows(rows, pgx.RowToStructByPos[person])
	if err != nil {
		return reply("failed")
	}
	// Two accounts claiming one chat identity cannot be told apart.
	if len(people) != 1 {
		return reply("unknown")
	}
	lang = people[0].Lang
	if !people[0].Allowed {
		return reply("forbidden")
	}
	switch err := a.Alerts.Move(ctx, people[0].ID, alertID, to); {
	case errors.Is(err, directory.ErrConflict):
		return reply("conflict")
	case err != nil:
		return reply("failed")
	}
	return reply(to)
}
```

- [ ] **Step 3:** `go test ./internal/chat/` → `ok`. Commit `feat: decide who may act from a chat button`.

---

### Task 5: ouvinte do Telegram

**Files:** Modify `internal/notify/chat.go`. Create `internal/chat/telegram.go`, `telegram_test.go`.

**Interfaces — Produces:** `notify.TelegramUpdate{ID int64; CallbackID, From, Ref, Data string}`; `notify.TelegramUpdates(ctx, token string, offset int64) ([]TelegramUpdate, error)`; `notify.TelegramAnswer(ctx, token, callbackID, text string) error`; `chat.TelegramBot(token string) TelegramAPI`; `chat.Telegram(ctx, api TelegramAPI, handle func(context.Context, Press) string) error`.

- [ ] **Step 1: em `notify`.** O long polling precisa de um cliente com prazo maior que os 10 s do envio, mantendo o mesmo `dialer`:

```go
var polling = &http.Client{Timeout: 40 * time.Second, Transport: &http.Transport{DialContext: dialer.DialContext},
	CheckRedirect: client.CheckRedirect}
```

  `post` passa a ser `postWith(client, ...)`. `TelegramUpdates` chama `getUpdates` com `{"offset": offset, "timeout": 25, "allowed_updates": ["callback_query"]}` usando `polling`, decodifica `result[].update_id` e `result[].callback_query.{id, from.id, data, message.message_id, message.chat.id}`, e monta `Ref` como `<chat>/<mensagem>` e `From` como o número em texto. Testar com o servidor falso, conferindo os cinco campos e que um erro de rede não contém o token.

- [ ] **Step 2: teste do laço** com uma API falsa que devolve um toque e depois cancela o contexto:

```go
type fake struct {
	offsets []int64
	answer  string
	stop    context.CancelFunc
}

func (f *fake) Updates(_ context.Context, offset int64) ([]notify.TelegramUpdate, error) {
	f.offsets = append(f.offsets, offset)
	if len(f.offsets) == 1 {
		return []notify.TelegramUpdate{{ID: 5, CallbackID: "c", From: "111", Ref: "-42/7", Data: "ack:n1"}}, nil
	}
	f.stop()
	return nil, context.Canceled
}

func (f *fake) Answer(_ context.Context, _, text string) error { f.answer = text; return nil }

func TestTelegramLoop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fake{stop: cancel}
	var got Press
	_ = Telegram(ctx, f, func(_ context.Context, p Press) string { got = p; return "ok" })
	if got != (Press{"telegram", "111", "-42/7", "n1", "ack"}) || f.answer != "ok" || f.offsets[1] != 6 {
		t.Fatalf("%+v %q %v", got, f.answer, f.offsets)
	}
}
```

- [ ] **Step 3: implementar**

```go
type TelegramAPI interface {
	Updates(ctx context.Context, offset int64) ([]notify.TelegramUpdate, error)
	Answer(ctx context.Context, callbackID, text string) error
}

// Telegram long-polls for button presses until ctx ends.
func Telegram(ctx context.Context, api TelegramAPI, handle func(context.Context, Press) string) error {
	var offset int64
	for ctx.Err() == nil {
		updates, err := api.Updates(ctx, offset)
		if err != nil {
			log.Printf("telegram updates: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(15 * time.Second):
			}
			continue
		}
		for _, u := range updates {
			offset = u.ID + 1
			action, id, ok := strings.Cut(u.Data, ":")
			if !ok || u.CallbackID == "" {
				continue
			}
			reply := handle(ctx, Press{Provider: "telegram", User: u.From, Ref: u.Ref, ID: id, Action: action})
			if err := api.Answer(ctx, u.CallbackID, reply); err != nil {
				log.Printf("telegram answer: %v", err)
			}
		}
	}
	return ctx.Err()
}
```

  Com um adaptador `telegramAPI{token string}` que chama as duas funções de `notify`.

- [ ] **Step 4:** testes → `ok`. Commit `feat: receive Telegram button presses`.

---

### Task 6: ouvinte do Slack

**Files:** Modify `go.mod`, `internal/notify/chat.go`. Create `internal/chat/slack.go`, `slack_test.go`.

- [ ] **Step 1: pedir autorização** e rodar `GOTOOLCHAIN=go1.26.12 go get github.com/coder/websocket@latest`. Conferir a API de `Dial`, `Read`, `Write` e `SetReadLimit` na versão baixada antes de escrever o código.

- [ ] **Step 2: em `notify`:** `SlackSocket(ctx, appToken string) (url string, err error)` faz `POST https://slack.com/api/apps.connections.open` com `Bearer` e lê `{ok, error, url}`. `SlackReply(ctx, responseURL, text string) error` recusa o que não for `https://hooks.slack.com/` e envia `{"response_type":"ephemeral","replace_original":false,"text":text}`. Testar os dois com servidor falso (variáveis `slackSocketURL` e `slackHooks`).

- [ ] **Step 3: teste do pacote de envelope** (parte pura):

```go
func TestSlackEnvelope(t *testing.T) {
	raw := `{"type":"interactive","envelope_id":"e1","payload":{"type":"block_actions","user":{"id":"U1"},
		"channel":{"id":"C1"},"message":{"ts":"1.2"},"response_url":"https://hooks.slack.com/x",
		"actions":[{"action_id":"ack","value":"n1"}]}}`
	env, press, reply, err := parseSlack([]byte(raw))
	if err != nil || env != "e1" || reply != "https://hooks.slack.com/x" || *press != (Press{"slack", "U1", "C1/1.2", "n1", "ack"}) {
		t.Fatal(env, press, reply, err)
	}
	if _, press, _, _ := parseSlack([]byte(`{"type":"hello"}`)); press != nil {
		t.Fatal("hello is not a press")
	}
}
```

- [ ] **Step 4: implementar**

```go
var errReconnect = errors.New("slack asked to reconnect")

func parseSlack(data []byte) (envelope string, press *Press, responseURL string, err error) {
	var m struct {
		Type     string `json:"type"`
		Envelope string `json:"envelope_id"`
		Payload  struct {
			Type        string                  `json:"type"`
			User        struct{ ID string }     `json:"user"`
			Channel     struct{ ID string }     `json:"channel"`
			Message     struct{ TS string }     `json:"message"`
			ResponseURL string                  `json:"response_url"`
			Actions     []struct {
				ID    string `json:"action_id"`
				Value string `json:"value"`
			} `json:"actions"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", nil, "", err
	}
	if m.Type == "disconnect" {
		return "", nil, "", errReconnect
	}
	p := m.Payload
	if m.Type != "interactive" || p.Type != "block_actions" || len(p.Actions) == 0 {
		return m.Envelope, nil, "", nil
	}
	return m.Envelope, &Press{Provider: "slack", User: p.User.ID, Ref: p.Channel.ID + "/" + p.Message.TS,
		ID: p.Actions[0].Value, Action: p.Actions[0].ID}, p.ResponseURL, nil
}

// Slack keeps a socket open and reconnects until ctx ends.
func Slack(ctx context.Context, appToken string, handle func(context.Context, Press) string) error {
	for ctx.Err() == nil {
		if err := session(ctx, appToken, handle); err != nil && !errors.Is(err, errReconnect) && ctx.Err() == nil {
			log.Printf("slack socket: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(15 * time.Second):
			}
		}
	}
	return ctx.Err()
}

func session(ctx context.Context, appToken string, handle func(context.Context, Press) string) error {
	url, err := notify.SlackSocket(ctx, appToken)
	if err != nil {
		return err
	}
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return errors.New("cannot open the socket") // the URL carries a ticket
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		envelope, press, responseURL, err := parseSlack(data)
		if err != nil {
			return err
		}
		if envelope == "" {
			continue
		}
		// Slack wants the envelope back within three seconds, before any work.
		ack, _ := json.Marshal(map[string]string{"envelope_id": envelope})
		if err := conn.Write(ctx, websocket.MessageText, ack); err != nil {
			return err
		}
		if press != nil {
			if err := notify.SlackReply(ctx, responseURL, handle(ctx, *press)); err != nil {
				log.Printf("slack reply: %v", err)
			}
		}
	}
}
```

- [ ] **Step 5:** `go test ./...` → `ok`. Commit `feat: receive Slack button presses over Socket Mode`.

---

### Task 7: uma réplica só, e reinício quando a configuração muda

**Files:** Create `internal/chat/listen.go`, `listen_test.go`. Modify `cmd/seriema/main.go`.

- [ ] **Step 1: teste que falha:** `Supervise` com uma fonte falsa que devolve `[A]`, depois `[A]`, depois `[B]`; conferir que o ouvinte de A foi iniciado uma vez, cancelado quando B chegou, e B iniciado.

```go
// Supervise runs one listener per configured provider and restarts it when it changes.
func Supervise(ctx context.Context, every time.Duration, source func(context.Context) ([]settings.Listener, error),
	run func(context.Context, settings.Listener)) {
	running := map[settings.Listener]context.CancelFunc{}
	defer func() {
		for _, stop := range running {
			stop()
		}
	}()
	for {
		if wanted, err := source(ctx); err != nil {
			log.Printf("listeners: %v", err)
		} else {
			for l, stop := range running {
				if !slices.Contains(wanted, l) {
					stop()
					delete(running, l)
				}
			}
			for _, l := range wanted {
				if _, ok := running[l]; !ok {
					c, stop := context.WithCancel(ctx)
					running[l] = stop
					go run(c, l)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Lead calls run while this process holds the listener lock, so that only one
// replica talks to Telegram and Slack.
func Lead(ctx context.Context, pool *pgxpool.Pool, run func(context.Context)) {
	const lock = 0x5e71e3a
	for ctx.Err() == nil {
		conn, err := pool.Acquire(ctx)
		var got bool
		if err == nil {
			err = conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lock).Scan(&got)
		}
		if err == nil && got {
			lead, stop := context.WithCancel(ctx)
			go func() {
				defer stop()
				for lead.Err() == nil && conn.Ping(lead) == nil {
					time.Sleep(10 * time.Second)
				}
			}()
			run(lead)
			stop()
		}
		if conn != nil {
			// Closing the connection releases the lock.
			_ = conn.Conn().Close(context.Background())
			conn.Release()
		}
		select {
		case <-ctx.Done():
		case <-time.After(15 * time.Second):
		}
	}
}
```

- [ ] **Step 2: `main.go`**

```go
actions := &chat.Actions{Pool: pool, Alerts: alerts, Catalog: cat}
go chat.Lead(ctx, pool, func(ctx context.Context) {
	chat.Supervise(ctx, 10*time.Second, cfgStore.Listeners, func(ctx context.Context, l settings.Listener) {
		switch l.Kind {
		case "telegram":
			_ = chat.Telegram(ctx, chat.TelegramBot(l.Token), actions.Do)
		case "slack":
			_ = chat.Slack(ctx, l.AppToken, actions.Do)
		}
	})
})
```

  `TelegramBot(token) TelegramAPI` devolve o adaptador da Task 5. O laço de envio precisa responder rápido a um toque: baixar o intervalo de `work` de 5 s para 3 s.

- [ ] **Step 3:** `go test ./...` → `ok`. Commit `feat: listen for chat buttons on one replica`.

---

### Task 8: tela, documentação e publicação

**Files:** Modify `internal/api/settings.go` (campo `AppToken`), `internal/api/settings_test.go`, `web/src/api.ts`, `web/src/components/{Providers,ProviderGuide}.tsx`, `web/src/locales/*.json`, `web/e2e/basics.spec.ts`, `website/docs/escalation.md` (+ `pt-BR`, `es`).

- [ ] **Step 1: API.** `saveProvider` decodifica `AppToken string`; se `kind == "slack"` e não vazio, chama `SaveAppToken` antes de `SaveProvider`. Teste: salvar Slack com botões sem token → 400 `secret_required`; com `xapp-1` → 204; o `GET /api/providers` traz `hasAppToken: true` e não contém `xapp-1`.
- [ ] **Step 2: tela.** `ProviderConfig` ganha `buttons?: boolean` e `Provider` ganha `hasAppToken: boolean`. No modal, para `slack` e `telegram`, antes da chave "Provider ligado":

```tsx
<label className="switch">
  {t('provider.buttons')}
  <input type="checkbox" role="switch" checked={buttons} onChange={(e) => setButtons(e.target.checked)} />
</label>
{buttons && open.provider.kind === 'slack' && (
  <Field label={t('provider.appToken')} name="appToken" type="password" required={!open.provider.hasAppToken}
    placeholder={open.provider.hasAppToken ? undefined : 'xapp-…'} autoComplete="new-password"
    hint={open.provider.hasAppToken ? t('provider.keepSecret') : t('provider.appTokenHint')} />
)}
```

  `buttons` é um estado iniciado com `open.provider.config.buttons` ao abrir o modal; `save` envia `config.buttons` e `appToken` no corpo (fora de `config`).

| chave | en | pt-BR | es |
|---|---|---|---|
| `provider.buttons` | Acknowledge and close buttons | Botões de reconhecer e fechar | Botones de reconocer y cerrar |
| `provider.appToken` | App-level token | Token de app | Token de app |
| `provider.appTokenHint` | Turn on Socket Mode and Interactivity, then create a token with connections:write. | Ligue Socket Mode e Interactivity e crie um token com connections:write. | Active Socket Mode e Interactivity y cree un token con connections:write. |

- [ ] **Step 3: navegador.** No `basics.spec.ts`, abrir o modal do Telegram e conferir que o `switch` "Botões de reconhecer e fechar" existe e começa desligado; no do Slack, ligá-lo e conferir que o campo "Token de app" aparece. Fechar sem salvar.
- [ ] **Step 4: docs** nos três idiomas: como ligar os botões; no Slack, Socket Mode + Interactivity + token `connections:write`; no Telegram, o bot não pode ter webhook nem outro consumidor; quem toca precisa do contato verificado no Perfil (no Telegram, o ID do chat privado é o ID da pessoa).
- [ ] **Step 5:** testes Go, `yarn --cwd web test build`, Playwright na 8082, `yarn --cwd website build`; `docker compose up -d --build --wait`; `/healthz` 204. Commit `feat: turn chat buttons on in the provider dialog`.
- [ ] **Step 6: conferência manual** com um bot do Telegram e um app do Slack reais, pelo usuário: tocar em Reconhecer, ver a mensagem mudar, e tocar de uma conta não cadastrada.
