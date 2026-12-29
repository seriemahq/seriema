# Seriema Delivery 2 (Schedules) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Teams define rotating on-call schedules with overrides, see who is on call now and over two weeks, and subscribe to their own shifts from any calendar app.

**Architecture:** `internal/schedule` is a pure package that answers "who is on call at t" and splits a range into shifts. `internal/directory` stores schedules (layers as JSONB) and overrides; `internal/api` validates, authorizes and calls the pure package. `internal/ical` writes the calendar feed.

**Tech Stack:** Go 1.26, pgx v5, Postgres 17, React + TypeScript, Vitest, Playwright. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-29-seriema-design.md` (sections 4, 5.1, 10)

## Global Constraints

- Run Go with `GOTOOLCHAIN=go1.26.12`; JavaScript only with `yarn`.
- Every user-visible string exists in `en`, `pt-BR` and `es`; API errors are codes.
- Code, comments and commit messages in English. Each commit ends with `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Go tests need `docker compose -f docker-compose.dev.yml up -d`.
- The app on port 8080 holds the user's data. Run Playwright only against a throwaway copy: `docker compose -p seriema-uitest -f docker-compose.yml -f <override mapping 127.0.0.1:8081:8080> up -d --build`, then `SERIEMA_E2E_URL=http://localhost:8081 yarn playwright test`, then `down -v` on that project only.
- Use the existing UI pieces: `Select`, `Field`, `Modal`, `Menu`, `Icon`, `Person`.

## Behaviour decided here

1. Only active members of the team count. A deactivated or removed person is skipped by the rotation, which shifts the order of those after them.
2. Handoffs and time windows follow the schedule's local clock. In the hour repeated when clocks move back, an hourly rotation can go back to the previous person for that hour.
3. Layers add people up. Overrides apply last, in creation order. "Replace" does nothing if the replaced person is not on call.
4. Admins and team managers edit schedules. Any team member creates overrides; the author or a manager removes them. Everyone signed in can read.
5. The web calendar shows the browser's time zone. The iCal feed uses UTC instants, so each calendar app converts.

## File Structure

| File | Responsibility |
|---|---|
| `internal/schedule/schedule.go` | Pure on-call computation |
| `internal/ical/ical.go` | RFC 5545 output |
| `internal/db/migrations/0002_schedules.sql` | Tables and feed token |
| `internal/directory/schedules.go` | Persistence |
| `internal/api/schedules.go`, `calendar.go` | Endpoints and permissions |
| `web/src/timeline.ts` | Splits shifts into calendar days |
| `web/src/components/TeamSchedules.tsx`, `ScheduleForm.tsx`, `Timeline.tsx` | Team tab, editor, calendar |
| `web/src/pages/ScheduleDetail.tsx`, `OnCall.tsx` | Schedule page, "on call now" |

---

### Task 1: On-call computation

**Files:** Create `internal/schedule/schedule.go`, `internal/schedule/schedule_test.go`

**Interfaces — Produces:** `Schedule{Location, Layers}`, `Layer{Participants, Start, Rotation, Restrictions}`, `Window{Days, From, To}`, `Override{Kind, UserID, ReplacedID, Start, End}`, `Shift{Start, End, Users}`, `ParseStart(string)`, `(Schedule).OnCall(overrides, t) []int64`, `(Schedule).Shifts(overrides, from, to) []Shift`, constants `Daily Weekly Hourly Add Remove Replace`.

- [ ] **Step 1: Write the test**

```go
package schedule

import (
	"slices"
	"testing"
	"time"
)

func at(t *testing.T, loc *time.Location, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation(startFormat, s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func load(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

var workdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}

func TestOnCall(t *testing.T) {
	sp := load(t, "America/Sao_Paulo")
	weekly := Layer{Participants: []int64{1, 2, 3}, Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Weekly}}
	daily := Layer{Participants: []int64{4, 5}, Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Daily}}
	night := Layer{Participants: []int64{6}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Daily},
		Restrictions: []Window{{Days: workdays, From: 22 * 60, To: 6 * 60}}}

	cases := []struct {
		name   string
		layers []Layer
		when   string
		want   []int64
	}{
		{"before the start", []Layer{weekly}, "2027-01-04T08:59", []int64{}},
		{"first handoff", []Layer{weekly}, "2027-01-04T09:00", []int64{1}},
		{"just before the next", []Layer{weekly}, "2027-01-11T08:59", []int64{1}},
		{"second week", []Layer{weekly}, "2027-01-11T09:00", []int64{2}},
		{"wraps around", []Layer{weekly}, "2027-01-25T09:00", []int64{1}},
		{"daily", []Layer{daily}, "2027-01-05T09:00", []int64{5}},
		{"layers add up", []Layer{weekly, daily}, "2027-01-05T10:00", []int64{1, 5}},
		{"night window, Friday evening", []Layer{night}, "2027-01-08T23:00", []int64{6}},
		{"night window continues into Saturday", []Layer{night}, "2027-01-09T05:59", []int64{6}},
		{"night window not on Saturday evening", []Layer{night}, "2027-01-09T23:00", []int64{}},
		{"empty layer", []Layer{{Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Daily}}}, "2027-01-05T09:00", []int64{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Schedule{Location: sp, Layers: c.layers}.OnCall(nil, at(t, sp, c.when))
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// The handoff stays at 09:00 on the local clock after clocks move forward.
func TestHandoffFollowsLocalClockAcrossDST(t *testing.T) {
	lisbon := load(t, "Europe/Lisbon") // moves forward on 2027-03-28
	s := Schedule{Location: lisbon, Layers: []Layer{
		{Participants: []int64{1, 2}, Start: "2027-03-27T09:00", Rotation: Rotation{Kind: Daily}}}}
	for when, want := range map[string]int64{"2027-03-28T08:59": 1, "2027-03-28T09:00": 2, "2027-03-29T09:00": 1} {
		if got := s.OnCall(nil, at(t, lisbon, when)); !slices.Equal(got, []int64{want}) {
			t.Errorf("%s: got %v, want %d", when, got, want)
		}
	}
	shifts := s.Shifts(nil, at(t, lisbon, "2027-03-27T09:00"), at(t, lisbon, "2027-03-29T09:00"))
	if len(shifts) != 2 || shifts[0].End.Sub(shifts[0].Start) != 23*time.Hour {
		t.Errorf("shifts = %+v", shifts)
	}
}

func TestOverrides(t *testing.T) {
	utc := time.UTC
	s := Schedule{Location: utc, Layers: []Layer{
		{Participants: []int64{1}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Weekly}}}}
	span := func(kind string, user, replaced int64) []Override {
		return []Override{{Kind: kind, UserID: user, ReplacedID: replaced,
			Start: at(t, utc, "2027-01-02T10:00"), End: at(t, utc, "2027-01-02T12:00")}}
	}
	inside := at(t, utc, "2027-01-02T11:00")
	for name, c := range map[string]struct {
		o    []Override
		want []int64
	}{
		"add":                         {span(Add, 2, 0), []int64{1, 2}},
		"remove":                      {span(Remove, 1, 0), []int64{}},
		"replace":                     {span(Replace, 2, 1), []int64{2}},
		"replace someone not on call": {span(Replace, 2, 9), []int64{1}},
	} {
		if got := s.OnCall(c.o, inside); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
	if got := s.OnCall(span(Remove, 1, 0), at(t, utc, "2027-01-02T12:00")); !slices.Equal(got, []int64{1}) {
		t.Errorf("end is exclusive: %v", got)
	}
}

func TestShiftsMergeEqualNeighbours(t *testing.T) {
	utc := time.UTC
	s := Schedule{Location: utc, Layers: []Layer{
		{Participants: []int64{1}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Daily}}}}
	o := []Override{{Kind: Replace, UserID: 2, ReplacedID: 1,
		Start: at(t, utc, "2027-01-02T10:00"), End: at(t, utc, "2027-01-02T12:00")}}
	got := s.Shifts(o, at(t, utc, "2027-01-01T00:00"), at(t, utc, "2027-01-04T00:00"))
	if len(got) != 3 || !slices.Equal(got[1].Users, []int64{2}) || got[0].End != o[0].Start || got[2].Start != o[0].End {
		t.Errorf("shifts = %+v", got)
	}
}

// Every shift must agree with OnCall at any instant inside it.
func TestShiftsAgreeWithOnCall(t *testing.T) {
	for _, zone := range []string{"UTC", "Europe/Lisbon", "Australia/Lord_Howe", "America/Santiago"} {
		loc := load(t, zone)
		s := Schedule{Location: loc, Layers: []Layer{
			{Participants: []int64{1, 2, 3}, Start: "2027-03-01T02:30", Rotation: Rotation{Kind: Hourly, Hours: 5}},
			{Participants: []int64{4, 5}, Start: "2027-03-01T09:00", Rotation: Rotation{Kind: Daily},
				Restrictions: []Window{{Days: workdays, From: 90, To: 150}}},
		}}
		from, to := at(t, loc, "2027-03-20T00:00"), at(t, loc, "2027-04-10T00:00")
		shifts := s.Shifts(nil, from, to)
		i := 0
		for x := from; x.Before(to); x = x.Add(15 * time.Minute) {
			for !x.Before(shifts[i].End) {
				i++
			}
			if got := s.OnCall(nil, x); !slices.Equal(got, shifts[i].Users) {
				t.Fatalf("%s at %s: OnCall %v, shift %v", zone, x, got, shifts[i].Users)
			}
		}
	}
}
```

- [ ] **Step 2:** `go test ./internal/schedule/` — expected: build failure, `undefined: Schedule`.
- [ ] **Step 3: Implement**

```go
// Package schedule computes who is on call. It is pure: no I/O, no clock.
package schedule

import (
	"slices"
	"time"
	_ "time/tzdata"
)

const (
	Daily  = "daily"
	Weekly = "weekly"
	Hourly = "hours"
)

type Rotation struct {
	Kind  string `json:"kind"`
	Hours int    `json:"hours,omitempty"` // only for Hourly
}

// Window limits a layer to part of the week, in local time. When To <= From the
// window crosses midnight and Days name the day it starts.
type Window struct {
	Days []time.Weekday `json:"days"`
	From int            `json:"from"` // minutes since midnight
	To   int            `json:"to"`
}

type Layer struct {
	Participants []int64  `json:"participants"`
	Start        string   `json:"start"` // local "2006-01-02T15:04", the first handoff
	Rotation     Rotation `json:"rotation"`
	Restrictions []Window `json:"restrictions,omitempty"`
}

const (
	Add     = "add"
	Remove  = "remove"
	Replace = "replace"
)

type Override struct {
	Kind       string
	UserID     int64
	ReplacedID int64 // only for Replace
	Start, End time.Time
}

type Schedule struct {
	Location *time.Location
	Layers   []Layer
}

type Shift struct {
	Start, End time.Time
	Users      []int64
}

const startFormat = "2006-01-02T15:04"

// ParseStart reads a layer start as wall-clock time.
func ParseStart(s string) (time.Time, error) { return time.Parse(startFormat, s) }

// wall returns the local clock reading of t as if it were UTC, so that
// differences count clock hours and ignore daylight saving jumps.
func wall(t time.Time, loc *time.Location) time.Time {
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), l.Minute(), l.Second(), 0, time.UTC)
}

func (r Rotation) step() time.Duration {
	switch r.Kind {
	case Daily:
		return 24 * time.Hour
	case Weekly:
		return 7 * 24 * time.Hour
	}
	return time.Duration(r.Hours) * time.Hour
}

func (w Window) contains(local time.Time) bool {
	minute := local.Hour()*60 + local.Minute()
	today, yesterday := local.Weekday(), (local.Weekday()+6)%7
	if w.From < w.To {
		return slices.Contains(w.Days, today) && minute >= w.From && minute < w.To
	}
	return slices.Contains(w.Days, today) && minute >= w.From ||
		slices.Contains(w.Days, yesterday) && minute < w.To
}

func (l Layer) at(local time.Time) (int64, bool) {
	start, err := ParseStart(l.Start)
	step := l.Rotation.step()
	if err != nil || step <= 0 || len(l.Participants) == 0 || local.Before(start) {
		return 0, false
	}
	if len(l.Restrictions) > 0 && !slices.ContainsFunc(l.Restrictions, func(w Window) bool { return w.contains(local) }) {
		return 0, false
	}
	return l.Participants[int(local.Sub(start)/step)%len(l.Participants)], true
}

// OnCall lists who is on call at t: every layer adds its person, then the
// overrides apply in the order given.
func (s Schedule) OnCall(overrides []Override, t time.Time) []int64 {
	users := []int64{}
	add := func(id int64) {
		if !slices.Contains(users, id) {
			users = append(users, id)
		}
	}
	local := wall(t, s.Location)
	for _, l := range s.Layers {
		if id, ok := l.at(local); ok {
			add(id)
		}
	}
	for _, o := range overrides {
		if t.Before(o.Start) || !t.Before(o.End) {
			continue
		}
		switch o.Kind {
		case Add:
			add(o.UserID)
		case Remove:
			users = slices.DeleteFunc(users, func(id int64) bool { return id == o.UserID })
		case Replace:
			if i := slices.Index(users, o.ReplacedID); i >= 0 {
				users = slices.Delete(users, i, i+1)
				add(o.UserID)
			}
		}
	}
	return users
}

// boundaries returns every instant in (from, to) where the answer may change.
func (s Schedule) boundaries(overrides []Override, from, to time.Time) []time.Time {
	var out []time.Time
	push := func(t time.Time) {
		if t.After(from) && t.Before(to) {
			out = append(out, t)
		}
	}
	// instant turns a wall-clock reading back into an instant.
	instant := func(w time.Time) time.Time {
		return time.Date(w.Year(), w.Month(), w.Day(), w.Hour(), w.Minute(), 0, 0, s.Location)
	}
	// A clock reading can happen twice when clocks move back (by 30 or 60
	// minutes). Extra candidates are harmless: Shifts merges equal neighbours.
	mark := func(w time.Time) {
		t := instant(w)
		for _, d := range []time.Duration{-time.Hour, -30 * time.Minute, 0, 30 * time.Minute, time.Hour} {
			push(t.Add(d))
		}
	}
	first, last := wall(from, s.Location).Add(-48*time.Hour), wall(to, s.Location).Add(48*time.Hour)
	for _, l := range s.Layers {
		start, err := ParseStart(l.Start)
		step := l.Rotation.step()
		if err != nil || step <= 0 {
			continue
		}
		n := max(0, first.Sub(start)/step)
		for t := start.Add(n * step); t.Before(last); t = t.Add(step) {
			mark(t)
		}
		for _, w := range l.Restrictions {
			for d := first.Truncate(24 * time.Hour); d.Before(last); d = d.AddDate(0, 0, 1) {
				mark(d.Add(time.Duration(w.From) * time.Minute))
				mark(d.Add(time.Duration(w.To) * time.Minute))
			}
		}
	}
	// Clocks jumping forward or back also move people in or out.
	for t := from.In(s.Location); ; {
		_, next := t.ZoneBounds()
		if next.IsZero() || !next.Before(to) {
			break
		}
		push(next)
		t = next
	}
	for _, o := range overrides {
		push(o.Start)
		push(o.End)
	}
	slices.SortFunc(out, time.Time.Compare)
	return out
}

// Shifts splits [from, to) into consecutive periods with the same people.
func (s Schedule) Shifts(overrides []Override, from, to time.Time) []Shift {
	if !from.Before(to) {
		return nil
	}
	var shifts []Shift
	start := from
	for _, end := range append(s.boundaries(overrides, from, to), to) {
		if !end.After(start) {
			continue
		}
		users := s.OnCall(overrides, start)
		if n := len(shifts); n > 0 && slices.Equal(shifts[n-1].Users, users) {
			shifts[n-1].End = end
		} else {
			shifts = append(shifts, Shift{Start: start, End: end, Users: users})
		}
		start = end
	}
	return shifts
}
```

- [ ] **Step 4:** `go test ./internal/schedule/` — expected: `ok`.
- [ ] **Step 5:** `git add internal/schedule && git commit -m "feat: compute who is on call"`

---

### Task 2: iCal writer

**Files:** Create `internal/ical/ical.go`, `internal/ical/ical_test.go`

**Interfaces — Produces:** `ical.Event{UID, Summary, Start, End}`, `ical.Write(name string, now time.Time, events []Event) string`.

- [ ] **Step 1: Write the test**

```go
package ical

import (
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	start := time.Date(2027, 1, 4, 9, 0, 0, 0, time.FixedZone("", -3*3600))
	out := Write("Seriema", start, []Event{{UID: "1@seriema", Start: start, End: start.Add(time.Hour),
		Summary: "Plantão: a, b; c\nd " + strings.Repeat("ã", 80)}})

	for _, want := range []string{"DTSTART:20270104T120000Z\r\n", "DTEND:20270104T130000Z\r\n", `a\, b\; c\nd`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 {
			t.Errorf("line of %d octets", len(line))
		}
	}
	if unfolded := strings.ReplaceAll(out, "\r\n ", ""); !strings.Contains(unfolded, strings.Repeat("ã", 80)) {
		t.Error("folding broke a character")
	}
}
```

- [ ] **Step 2:** `go test ./internal/ical/` — expected: build failure, `undefined: Write`.
- [ ] **Step 3: Implement**

```go
// Package ical writes the small part of RFC 5545 that calendar feeds need.
package ical

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Event struct {
	UID, Summary string
	Start, End   time.Time
}

var escape = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)

// fold breaks a line at 75 octets without splitting a character.
func fold(b *strings.Builder, line string) {
	limit := 75
	for len(line) > limit {
		cut := limit
		for !utf8.RuneStart(line[cut]) {
			cut--
		}
		b.WriteString(line[:cut] + "\r\n ")
		line = line[cut:]
		limit = 74 // the leading space counts
	}
	b.WriteString(line + "\r\n")
}

func Write(name string, now time.Time, events []Event) string {
	const stamp = "20060102T150405Z"
	var b strings.Builder
	for _, l := range []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Seriema//On call//EN", "CALSCALE:GREGORIAN"} {
		fold(&b, l)
	}
	fold(&b, "X-WR-CALNAME:"+escape.Replace(name))
	for _, e := range events {
		fold(&b, "BEGIN:VEVENT")
		fold(&b, "UID:"+e.UID)
		fold(&b, "DTSTAMP:"+now.UTC().Format(stamp))
		fold(&b, "DTSTART:"+e.Start.UTC().Format(stamp))
		fold(&b, "DTEND:"+e.End.UTC().Format(stamp))
		fold(&b, "SUMMARY:"+escape.Replace(e.Summary))
		fold(&b, "END:VEVENT")
	}
	fold(&b, "END:VCALENDAR")
	return b.String()
}
```

- [ ] **Step 4:** `go test ./internal/ical/` — expected: `ok`.
- [ ] **Step 5:** `git add internal/ical && git commit -m "feat: write iCal feeds"`

---

### Task 3: Schedule and override endpoints

**Files:** Create `internal/db/migrations/0002_schedules.sql`, `internal/directory/schedules.go`, `internal/api/schedules.go`, `internal/api/schedules_test.go`; modify `internal/api/server.go`

**Interfaces — Consumes:** Task 1. **Produces:** `directory.Schedule`, `directory.Override`, `(Schedule).Engine(active)`, `EngineOverrides`, store methods `Schedules(ctx, teamID)` (0 = all), `Overrides(ctx, scheduleID, from, to)`, `ActiveMembers(ctx, teamID) map[int64]string`; routes listed in Step 5.

- [ ] **Step 1: Write the test** (`internal/api/schedules_test.go`)

```go
package api

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func (c *client) getJSON(path string, v any) {
	c.t.Helper()
	res, err := c.http.Get(c.url + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		c.t.Fatalf("GET %s: %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		c.t.Fatal(err)
	}
}

// onCallTeam creates a team with Bob (member) and a daily schedule for him.
func onCallTeam(t *testing.T) (a *client, teamID, bobID float64, scheduleURL string) {
	t.Helper()
	a = newClient(t)
	a.setup()
	bob := a.expect(201, "POST", "/api/users", map[string]any{"name": "Bob", "email": "bob@x.test",
		"password": "test-password-1", "role": "member"})
	team := a.expect(201, "POST", "/api/teams", map[string]any{"name": "Platform"})
	teamID, bobID = team["id"].(float64), bob["id"].(float64)
	a.expect(204, "PUT", fmt.Sprintf("/api/teams/%.0f/members/%.0f", teamID, bobID), map[string]any{"role": "member"})
	s := a.expect(201, "POST", fmt.Sprintf("/api/teams/%.0f/schedules", teamID), map[string]any{
		"name": "Primary", "timezone": "UTC",
		"layers": []any{map[string]any{"participants": []any{bobID}, "start": "2020-01-01T00:00",
			"rotation": map[string]any{"kind": "daily"}}},
	})
	return a, teamID, bobID, fmt.Sprintf("/api/schedules/%.0f", s["id"])
}

func TestSchedules(t *testing.T) {
	a, teamID, bobID, url := onCallTeam(t)

	var oncall []struct {
		ScheduleName string
		Users        []struct{ Name string }
	}
	a.getJSON("/api/oncall", &oncall)
	if len(oncall) != 1 || len(oncall[0].Users) != 1 || oncall[0].Users[0].Name != "Bob" {
		t.Fatalf("oncall = %+v", oncall)
	}

	// Participants must belong to the team (the admin does not).
	a.expect(400, "POST", fmt.Sprintf("/api/teams/%.0f/schedules", teamID), map[string]any{
		"name": "Bad", "timezone": "UTC", "layers": []any{map[string]any{"participants": []any{1},
			"start": "2020-01-01T00:00", "rotation": map[string]any{"kind": "daily"}}}})

	b := a.fresh()
	b.login("bob@x.test", "test-password-1")
	b.expect(403, "DELETE", url, nil)
	now := time.Now().UTC()
	o := b.expect(201, "POST", url+"/overrides", map[string]any{"kind": "remove", "userId": bobID,
		"startsAt": now.Add(-time.Hour), "endsAt": now.Add(time.Hour)})
	a.getJSON("/api/oncall", &oncall)
	if len(oncall[0].Users) != 0 {
		t.Fatalf("override ignored: %+v", oncall)
	}
	var shifts []struct{ Users []struct{ Name string } }
	a.getJSON(url+"/shifts?from="+now.Format(time.RFC3339)+"&to="+now.Add(48*time.Hour).Format(time.RFC3339), &shifts)
	if len(shifts) != 2 {
		t.Fatalf("shifts = %+v", shifts)
	}
	a.expect(400, "GET", url+"/shifts?from=2027-01-01T00:00:00Z&to=2028-01-01T00:00:00Z", nil)
	b.expect(204, "DELETE", fmt.Sprintf("/api/overrides/%.0f", o["id"]), nil)
	a.expect(204, "DELETE", url, nil)
}
```

- [ ] **Step 2:** `go test ./internal/api/ -run Schedules` — expected: FAIL, `status 404`.
- [ ] **Step 3: Migration** (`0002_schedules.sql`)

```sql
CREATE TABLE schedules (
    id       bigserial PRIMARY KEY,
    team_id  bigint NOT NULL REFERENCES teams ON DELETE CASCADE,
    name     text NOT NULL,
    timezone text NOT NULL,
    layers   jsonb NOT NULL
);
CREATE UNIQUE INDEX schedules_name_key ON schedules (team_id, lower(name));

CREATE TABLE overrides (
    id               bigserial PRIMARY KEY,
    schedule_id      bigint NOT NULL REFERENCES schedules ON DELETE CASCADE,
    kind             text NOT NULL CHECK (kind IN ('add', 'remove', 'replace')),
    user_id          bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    replaced_user_id bigint REFERENCES users ON DELETE CASCADE,
    starts_at        timestamptz NOT NULL,
    ends_at          timestamptz NOT NULL CHECK (ends_at > starts_at),
    created_by       bigint REFERENCES users ON DELETE SET NULL
);
CREATE INDEX overrides_schedule_idx ON overrides (schedule_id, ends_at);

ALTER TABLE users ADD COLUMN ical_token_hash bytea UNIQUE;
```

Also in `internal/db/db_test.go` the expected count goes from 1 to 2: `if n != 2 {` with the message `"applied %d migrations, want 2"`.

- [ ] **Step 4: Store** (`internal/directory/schedules.go`)

```go
package directory

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/seriemahq/seriema/internal/schedule"
)

type Schedule struct {
	ID       int64            `json:"id"`
	TeamID   int64            `json:"teamId"`
	TeamName string           `json:"teamName"`
	Name     string           `json:"name"`
	Timezone string           `json:"timezone"`
	Layers   []schedule.Layer `json:"layers"`
}

type Override struct {
	ID             int64     `json:"id"`
	ScheduleID     int64     `json:"scheduleId"`
	Kind           string    `json:"kind"`
	UserID         int64     `json:"userId"`
	ReplacedUserID *int64    `json:"replacedUserId"`
	StartsAt       time.Time `json:"startsAt"`
	EndsAt         time.Time `json:"endsAt"`
	CreatedBy      *int64    `json:"createdBy"`
}

// Engine builds the pure schedule, leaving out people who are not in active.
func (s Schedule) Engine(active map[int64]string) (schedule.Schedule, error) {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return schedule.Schedule{}, err
	}
	layers := make([]schedule.Layer, len(s.Layers))
	for i, l := range s.Layers {
		l.Participants = slices.DeleteFunc(slices.Clone(l.Participants),
			func(id int64) bool { _, ok := active[id]; return !ok })
		layers[i] = l
	}
	return schedule.Schedule{Location: loc, Layers: layers}, nil
}

// EngineOverrides drops overrides that point at someone who can no longer serve.
func EngineOverrides(list []Override, active map[int64]string) []schedule.Override {
	var out []schedule.Override
	for _, o := range list {
		if _, ok := active[o.UserID]; !ok && o.Kind != schedule.Remove {
			continue
		}
		e := schedule.Override{Kind: o.Kind, UserID: o.UserID, Start: o.StartsAt, End: o.EndsAt}
		if o.ReplacedUserID != nil {
			e.ReplacedID = *o.ReplacedUserID
		}
		out = append(out, e)
	}
	return out
}

const scheduleSelect = `SELECT s.id, s.team_id, t.name, s.name, s.timezone, s.layers
	FROM schedules s JOIN teams t ON t.id = s.team_id`

func scanSchedule(row pgx.Row) (Schedule, error) {
	var s Schedule
	err := row.Scan(&s.ID, &s.TeamID, &s.TeamName, &s.Name, &s.Timezone, &s.Layers)
	return s, translate(err)
}

func (st *Store) Schedule(ctx context.Context, id int64) (Schedule, error) {
	return scanSchedule(st.pool.QueryRow(ctx, scheduleSelect+" WHERE s.id = $1", id))
}

// Schedules lists a team's schedules, or all of them when teamID is 0.
func (st *Store) Schedules(ctx context.Context, teamID int64) ([]Schedule, error) {
	rows, err := st.pool.Query(ctx, scheduleSelect+
		" WHERE $1 = 0 OR s.team_id = $1 ORDER BY lower(t.name), lower(s.name)", teamID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Schedule, error) { return scanSchedule(r) })
}

// SaveSchedule inserts when ID is 0 and updates otherwise.
func (st *Store) SaveSchedule(ctx context.Context, actorID int64, s Schedule) (Schedule, error) {
	action := "update"
	err := st.write(ctx, func(tx pgx.Tx) error {
		var err error
		if s.ID == 0 {
			action = "create"
			err = tx.QueryRow(ctx, "INSERT INTO schedules (team_id, name, timezone, layers) VALUES ($1,$2,$3,$4) RETURNING id",
				s.TeamID, s.Name, s.Timezone, s.Layers).Scan(&s.ID)
		} else {
			err = tx.QueryRow(ctx, "UPDATE schedules SET name = $2, timezone = $3, layers = $4 WHERE id = $1 RETURNING id",
				s.ID, s.Name, s.Timezone, s.Layers).Scan(&s.ID)
		}
		if err != nil {
			return err
		}
		return audit(ctx, tx, actorID, action, "schedule", s.ID)
	})
	if err != nil {
		return Schedule{}, err
	}
	return st.Schedule(ctx, s.ID)
}

func (st *Store) remove(ctx context.Context, actorID, id int64, target, sql string) error {
	return st.write(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, actorID, "delete", target, id)
	})
}

func (st *Store) DeleteSchedule(ctx context.Context, actorID, id int64) error {
	return st.remove(ctx, actorID, id, "schedule", "DELETE FROM schedules WHERE id = $1")
}

const overrideColumns = "id, schedule_id, kind, user_id, replaced_user_id, starts_at, ends_at, created_by"

// Overrides returns those that touch [from, to), oldest first.
func (st *Store) Overrides(ctx context.Context, scheduleID int64, from, to time.Time) ([]Override, error) {
	rows, err := st.pool.Query(ctx, "SELECT "+overrideColumns+
		" FROM overrides WHERE schedule_id = $1 AND ends_at > $2 AND starts_at < $3 ORDER BY id", scheduleID, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Override])
}

func (st *Store) Override(ctx context.Context, id int64) (Override, error) {
	rows, _ := st.pool.Query(ctx, "SELECT "+overrideColumns+" FROM overrides WHERE id = $1", id)
	o, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Override])
	return o, translate(err)
}

func (st *Store) CreateOverride(ctx context.Context, actorID int64, o Override) (Override, error) {
	err := st.write(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO overrides
			(schedule_id, kind, user_id, replaced_user_id, starts_at, ends_at, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			o.ScheduleID, o.Kind, o.UserID, o.ReplacedUserID, o.StartsAt, o.EndsAt, actorID).Scan(&o.ID); err != nil {
			return err
		}
		return audit(ctx, tx, actorID, "create", "override", o.ID)
	})
	o.CreatedBy = &actorID
	return o, err
}

func (st *Store) DeleteOverride(ctx context.Context, actorID, id int64) error {
	return st.remove(ctx, actorID, id, "override", "DELETE FROM overrides WHERE id = $1")
}

// ActiveMembers maps the ids of a team's active members to their names.
func (st *Store) ActiveMembers(ctx context.Context, teamID int64) (map[int64]string, error) {
	rows, err := st.pool.Query(ctx, `SELECT u.id, u.name FROM team_members m JOIN users u ON u.id = m.user_id
		WHERE m.team_id = $1 AND u.active`, teamID)
	if err != nil {
		return nil, err
	}
	out := map[int64]string{}
	var id int64
	var name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error { out[id] = name; return nil })
	return out, err
}
```

- [ ] **Step 5: Handlers** (`internal/api/schedules.go`) and routes

```go
package api

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/schedule"
)

type person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func people(ids []int64, names map[int64]string) []person {
	out := []person{}
	for _, id := range ids {
		out = append(out, person{ID: id, Name: names[id]})
	}
	return out
}

func validLayer(l schedule.Layer, members map[int64]string) bool {
	if len(l.Participants) == 0 || len(l.Restrictions) > 7 {
		return false
	}
	for _, id := range l.Participants {
		if _, ok := members[id]; !ok {
			return false
		}
	}
	if _, err := schedule.ParseStart(l.Start); err != nil {
		return false
	}
	switch l.Rotation.Kind {
	case schedule.Daily, schedule.Weekly:
	case schedule.Hourly:
		if l.Rotation.Hours < 1 || l.Rotation.Hours > 720 {
			return false
		}
	default:
		return false
	}
	for _, w := range l.Restrictions {
		if len(w.Days) == 0 || w.From < 0 || w.From >= 1440 || w.To < 0 || w.To >= 1440 || w.From == w.To {
			return false
		}
		if slices.ContainsFunc(w.Days, func(d time.Weekday) bool { return d < time.Sunday || d > time.Saturday }) {
			return false
		}
	}
	return true
}

func (s *server) readSchedule(w http.ResponseWriter, r *http.Request, teamID int64) (directory.Schedule, error) {
	var in directory.Schedule
	if err := decode(w, r, &in); err != nil {
		return in, err
	}
	in.TeamID, in.Name = teamID, strings.TrimSpace(in.Name)
	members, err := s.Store.ActiveMembers(r.Context(), teamID)
	if err != nil {
		return in, err
	}
	if in.Name == "" || in.Timezone == "" || s.validProfile(nil, nil, &in.Timezone) != nil ||
		len(in.Layers) == 0 || len(in.Layers) > 10 {
		return in, errInvalid
	}
	for _, l := range in.Layers {
		if !validLayer(l, members) {
			return in, errInvalid
		}
	}
	return in, nil
}

// scheduleInPath loads the schedule and tells whether me manages its team.
func (s *server) scheduleInPath(r *http.Request, me directory.User) (directory.Schedule, bool, error) {
	id, err := pathID(r, "id")
	if err != nil {
		return directory.Schedule{}, false, err
	}
	sc, err := s.Store.Schedule(r.Context(), id)
	if err != nil {
		return directory.Schedule{}, false, err
	}
	manage, err := s.canManage(r, me, sc.TeamID)
	return sc, manage, err
}

func (s *server) listSchedules(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	list, err := s.Store.Schedules(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) createSchedule(w http.ResponseWriter, r *http.Request, me directory.User) error {
	teamID, err := pathID(r, "id")
	if err != nil {
		return err
	}
	in, err := s.readSchedule(w, r, teamID)
	if err != nil {
		return err
	}
	in.ID = 0
	out, err := s.Store.SaveSchedule(r.Context(), me.ID, in)
	if err != nil {
		return err
	}
	writeJSON(w, 201, out)
	return nil
}

func (s *server) updateSchedule(w http.ResponseWriter, r *http.Request, me directory.User) error {
	current, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	in, err := s.readSchedule(w, r, current.TeamID)
	if err != nil {
		return err
	}
	in.ID = current.ID
	out, err := s.Store.SaveSchedule(r.Context(), me.ID, in)
	if err != nil {
		return err
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) deleteSchedule(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	if err := s.Store.DeleteSchedule(r.Context(), me.ID, sc.ID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) getSchedule(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	members, err := s.Store.ActiveMembers(r.Context(), sc.TeamID)
	if err != nil {
		return err
	}
	overrides, err := s.Store.Overrides(r.Context(), sc.ID, time.Now(), time.Now().AddDate(10, 0, 0))
	if err != nil {
		return err
	}
	list := []person{}
	for id, name := range members {
		list = append(list, person{id, name})
	}
	slices.SortFunc(list, func(a, b person) int { return strings.Compare(a.Name, b.Name) })
	_, member := members[me.ID]
	writeJSON(w, 200, map[string]any{"schedule": sc, "overrides": overrides, "members": list,
		"canManage": manage, "canOverride": manage || member})
	return nil
}

// shiftsOf computes a schedule's shifts and the names to show them with.
func (s *server) shiftsOf(r *http.Request, sc directory.Schedule, from, to time.Time) ([]schedule.Shift, map[int64]string, error) {
	members, err := s.Store.ActiveMembers(r.Context(), sc.TeamID)
	if err != nil {
		return nil, nil, err
	}
	overrides, err := s.Store.Overrides(r.Context(), sc.ID, from, to)
	if err != nil {
		return nil, nil, err
	}
	engine, err := sc.Engine(members)
	if err != nil {
		return nil, nil, err
	}
	return engine.Shifts(directory.EngineOverrides(overrides, members), from, to), members, nil
}

func (s *server) scheduleShifts(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, _, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	from, err1 := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
	to, err2 := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
	if err1 != nil || err2 != nil || !from.Before(to) || to.Sub(from) > 62*24*time.Hour {
		return errInvalid
	}
	shifts, names, err := s.shiftsOf(r, sc, from, to)
	if err != nil {
		return err
	}
	out := []map[string]any{}
	for _, sh := range shifts {
		out = append(out, map[string]any{"start": sh.Start.UTC(), "end": sh.End.UTC(), "users": people(sh.Users, names)})
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) onCall(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Store.Schedules(r.Context(), 0)
	if err != nil {
		return err
	}
	now := time.Now().Truncate(time.Minute)
	horizon := now.AddDate(0, 0, 15)
	out := []map[string]any{}
	for _, sc := range list {
		shifts, names, err := s.shiftsOf(r, sc, now, horizon)
		if err != nil {
			return err
		}
		var until *time.Time
		if end := shifts[0].End; end.Before(horizon) {
			until = &end
		}
		out = append(out, map[string]any{"teamId": sc.TeamID, "teamName": sc.TeamName, "scheduleId": sc.ID,
			"scheduleName": sc.Name, "users": people(shifts[0].Users, names), "until": until})
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) createOverride(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	members, err := s.Store.ActiveMembers(r.Context(), sc.TeamID)
	if err != nil {
		return err
	}
	if _, ok := members[me.ID]; !ok && !manage {
		return errForbidden
	}
	var in directory.Override
	if err := decode(w, r, &in); err != nil {
		return err
	}
	in.ScheduleID = sc.ID
	_, ok := members[in.UserID]
	switch in.Kind {
	case schedule.Add, schedule.Remove:
		in.ReplacedUserID = nil
	case schedule.Replace:
		ok = ok && in.ReplacedUserID != nil && *in.ReplacedUserID != in.UserID && members[*in.ReplacedUserID] != ""
	default:
		ok = false
	}
	if !ok || !in.StartsAt.Before(in.EndsAt) || in.EndsAt.Sub(in.StartsAt) > 366*24*time.Hour {
		return errInvalid
	}
	out, err := s.Store.CreateOverride(r.Context(), me.ID, in)
	if err != nil {
		return err
	}
	writeJSON(w, 201, out)
	return nil
}

func (s *server) deleteOverride(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	o, err := s.Store.Override(r.Context(), id)
	if err != nil {
		return err
	}
	sc, err := s.Store.Schedule(r.Context(), o.ScheduleID)
	if err != nil {
		return err
	}
	manage, err := s.canManage(r, me, sc.TeamID)
	if err != nil {
		return err
	}
	if !manage && (o.CreatedBy == nil || *o.CreatedBy != me.ID) {
		return errForbidden
	}
	if err := s.Store.DeleteOverride(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
```

In `server.go`, before the `/api/` catch-all:

```go
	signedIn("GET /api/teams/{id}/schedules", s.listSchedules)
	signedIn("POST /api/teams/{id}/schedules", s.managing(s.createSchedule))
	signedIn("GET /api/schedules/{id}", s.getSchedule)
	signedIn("PUT /api/schedules/{id}", s.updateSchedule)
	signedIn("DELETE /api/schedules/{id}", s.deleteSchedule)
	signedIn("GET /api/schedules/{id}/shifts", s.scheduleShifts)
	signedIn("POST /api/schedules/{id}/overrides", s.createOverride)
	signedIn("DELETE /api/overrides/{id}", s.deleteOverride)
	signedIn("GET /api/oncall", s.onCall)
```

- [ ] **Step 6:** `go test ./... && go vet ./...` — expected: all `ok`.
- [ ] **Step 7:** `git add internal && git commit -m "feat: add schedule and override endpoints"`

---

### Task 4: Calendar feed

**Files:** Create `internal/api/calendar.go`, `internal/api/calendar_test.go`; modify `internal/api/server.go`, `internal/directory/schedules.go`, `cmd/seriema/main.go`, `internal/i18n/locales/{en,pt-BR,es}.json`

**Interfaces — Consumes:** `shiftsOf`, `ical.Write`. **Produces:** `POST /api/me/calendar-token` → `{"path":"/ical/<token>.ics"}`, `DELETE /api/me/calendar-token`, `GET /ical/{file}`.

- [ ] **Step 1: Test** (`calendar_test.go`)

```go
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
```

- [ ] **Step 2:** `go test ./internal/api/ -run Calendar` — expected: FAIL, `status 404`.
- [ ] **Step 3:** Add to `directory/schedules.go`:

```go
// SetFeedToken stores the hash of a person's calendar token; nil revokes it.
func (st *Store) SetFeedToken(ctx context.Context, userID int64, hash []byte) error {
	_, err := st.pool.Exec(ctx, "UPDATE users SET ical_token_hash = $2 WHERE id = $1", userID, hash)
	return err
}

func (st *Store) UserByFeedToken(ctx context.Context, hash []byte) (User, error) {
	return scanUser(st.pool.QueryRow(ctx,
		"SELECT "+userColumns+" FROM users WHERE ical_token_hash = $1 AND active", hash))
}
```

- [ ] **Step 4:** `internal/api/calendar.go`

```go
package api

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ical"
)

func feedHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *server) createFeedToken(w http.ResponseWriter, r *http.Request, me directory.User) error {
	token := rand.Text()
	if err := s.Store.SetFeedToken(r.Context(), me.ID, feedHash(token)); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]string{"path": "/ical/" + token + ".ics"})
	return nil
}

func (s *server) deleteFeedToken(w http.ResponseWriter, r *http.Request, me directory.User) error {
	if err := s.Store.SetFeedToken(r.Context(), me.ID, nil); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) feed(w http.ResponseWriter, r *http.Request) error {
	token, ok := strings.CutSuffix(r.PathValue("file"), ".ics")
	if !ok {
		return errNotFound
	}
	user, err := s.Store.UserByFeedToken(r.Context(), feedHash(token))
	if err != nil {
		return err
	}
	list, err := s.Store.Schedules(r.Context(), 0)
	if err != nil {
		return err
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var events []ical.Event
	for _, sc := range list {
		shifts, names, err := s.shiftsOf(r, sc, today.AddDate(0, 0, -30), today.AddDate(0, 0, 90))
		if err != nil {
			return err
		}
		if names[user.ID] == "" {
			continue
		}
		summary := strings.ReplaceAll(s.Catalog.T(user.Language, "ical.summary"), "{schedule}", sc.Name)
		open := false // merges shifts where only the other people change
		for _, sh := range shifts {
			mine := slices.Contains(sh.Users, user.ID)
			switch {
			case mine && open:
				events[len(events)-1].End = sh.End
			case mine:
				events = append(events, ical.Event{UID: fmt.Sprintf("%d-%d@seriema", sc.ID, sh.Start.Unix()),
					Summary: summary, Start: sh.Start, End: sh.End})
			}
			open = mine
		}
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	_, err = io.WriteString(w, ical.Write(s.Catalog.T(user.Language, "ical.name"), time.Now(), events))
	return err
}
```

- [ ] **Step 5:** Routes in `server.go`:

```go
	signedIn("POST /api/me/calendar-token", s.createFeedToken)
	signedIn("DELETE /api/me/calendar-token", s.deleteFeedToken)
	public("GET /ical/{file}", s.feed)
```

In `cmd/seriema/main.go`, next to `root.Handle("/api/", handler)`: `root.Handle("/ical/", handler)`.

Server messages (keep `app.name`, add):

| key | en | pt-BR | es |
|---|---|---|---|
| `ical.name` | Seriema on call | Plantões Seriema | Guardias Seriema |
| `ical.summary` | On call: {schedule} | Plantão: {schedule} | Guardia: {schedule} |

- [ ] **Step 6:** `go test ./... && go vet ./...` — expected: all `ok`.
- [ ] **Step 7:** `git add cmd internal && git commit -m "feat: publish personal on-call calendar feeds"`

---

### Task 5: Schedule editor in the team page

**Files:** Create `web/src/components/TeamSchedules.tsx`, `web/src/components/ScheduleForm.tsx`; modify `web/src/api.ts`, `web/src/pages/TeamDetail.tsx`, `web/src/components/Icon.tsx`, `web/src/styles.css`, locales

**Interfaces — Consumes:** Task 3 endpoints. **Produces:** types below; `<ScheduleForm members initial? timezone onSave onCancel error />`; tab URL `/teams/:id/schedules`.

- [ ] **Step 1: Types** (append to `api.ts`)

```ts
export type Rotation = { kind: 'daily' | 'weekly' | 'hours'; hours?: number }
export type Window = { days: number[]; from: number; to: number }
export type Layer = { participants: number[]; start: string; rotation: Rotation; restrictions?: Window[] }
export type Schedule = { id: number; teamId: number; teamName: string; name: string; timezone: string; layers: Layer[] }
export type PersonRef = { id: number; name: string }
export type Override = { id: number; kind: 'add' | 'remove' | 'replace'; userId: number; replacedUserId: number | null; startsAt: string; endsAt: string; createdBy: number | null }
export type Shift = { start: string; end: string; users: PersonRef[] }
export type OnCallEntry = { teamId: number; teamName: string; scheduleId: number; scheduleName: string; users: PersonRef[]; until: string | null }
```

- [ ] **Step 2: Translations** (all three locale files)

| key | en | pt-BR | es |
|---|---|---|---|
| `nav.oncall` | On call | Plantão | Guardia |
| `schedules.title` | Schedules | Escalas | Turnos |
| `schedules.new` | New schedule | Nova escala | Nuevo turno |
| `schedules.empty` | No schedules yet. A schedule says who is on call and when. | Nenhuma escala ainda. A escala define quem está de plantão e quando. | Todavía no hay turnos. Un turno define quién está de guardia y cuándo. |
| `schedules.noMembers` | Add members to the team first. | Adicione membros ao time primeiro. | Primero agrega miembros al equipo. |
| `schedules.layer` | Layer {{n}} | Camada {{n}} | Capa {{n}} |
| `schedules.addLayer` | Add layer | Adicionar camada | Agregar capa |
| `schedules.removeLayer` | Remove layer | Remover camada | Quitar capa |
| `schedules.participants` | Rotation order | Ordem do rodízio | Orden de rotación |
| `schedules.addPerson` | Add person | Adicionar pessoa | Agregar persona |
| `schedules.moveUp` | Move {{name}} up | Subir {{name}} | Subir a {{name}} |
| `schedules.moveDown` | Move {{name}} down | Descer {{name}} | Bajar a {{name}} |
| `schedules.removePerson` | Remove {{name}} | Remover {{name}} | Quitar a {{name}} |
| `schedules.start` | First handoff (schedule time zone) | Primeira troca (fuso da escala) | Primer relevo (zona del turno) |
| `schedules.rotation` | Rotation | Rodízio | Rotación |
| `schedules.daily` | Daily | Diário | Diaria |
| `schedules.weekly` | Weekly | Semanal | Semanal |
| `schedules.hours` | Every N hours | A cada N horas | Cada N horas |
| `schedules.hoursCount` | Hours | Horas | Horas |
| `schedules.windows` | Only at these times | Somente nestes horários | Solo en estos horarios |
| `schedules.addWindow` | Limit hours | Limitar horário | Limitar horario |
| `schedules.removeWindow` | Remove time window | Remover horário | Quitar horario |
| `schedules.from` | From | Das | Desde |
| `schedules.to` | To | Até | Hasta |
| `schedules.confirmDelete` | Delete the schedule {{name}}? This cannot be undone. | Excluir a escala {{name}}? Isso não pode ser desfeito. | ¿Eliminar el turno {{name}}? No se puede deshacer. |
| `schedules.calendar` | Calendar | Calendário | Calendario |
| `schedules.layers` | Layers | Camadas | Capas |
| `schedules.nobody` | Nobody | Ninguém | Nadie |
| `schedules.previous` | Previous two weeks | Duas semanas anteriores | Dos semanas anteriores |
| `schedules.next` | Next two weeks | Próximas duas semanas | Próximas dos semanas |
| `schedules.today` | Today | Hoje | Hoy |
| `schedules.shownIn` | Times in {{zone}} | Horários em {{zone}} | Horarios en {{zone}} |
| `overrides.title` | Overrides | Trocas | Cambios |
| `overrides.new` | New override | Nova troca | Nuevo cambio |
| `overrides.kind` | Type | Tipo | Tipo |
| `overrides.replace` | Cover someone | Cobrir alguém | Cubrir a alguien |
| `overrides.add` | Add a person | Somar uma pessoa | Sumar una persona |
| `overrides.remove` | Take a person out | Retirar uma pessoa | Retirar una persona |
| `overrides.person` | Person | Pessoa | Persona |
| `overrides.replaced` | In place of | No lugar de | En lugar de |
| `overrides.starts` | Starts | Início | Inicio |
| `overrides.ends` | Ends | Fim | Fin |
| `overrides.empty` | No upcoming overrides. | Nenhuma troca futura. | No hay cambios próximos. |
| `oncall.until` | until {{time}} | até {{time}} | hasta {{time}} |
| `oncall.empty` | No schedules yet. Create one from a team's page. | Nenhuma escala ainda. Crie uma na página de um time. | Todavía no hay turnos. Crea uno en la página de un equipo. |
| `calendar.title` | Your calendar | Seu calendário | Tu calendario |
| `calendar.hint` | Subscribe to this link to see your shifts in your calendar app. Anyone with the link can read them. It is shown only once. | Assine este link para ver seus plantões no seu app de calendário. Quem tiver o link consegue lê-los. Ele aparece só uma vez. | Suscríbete a este enlace para ver tus guardias en tu calendario. Cualquiera con el enlace puede verlas. Se muestra una sola vez. |
| `calendar.create` | Generate link | Gerar link | Generar enlace |
| `calendar.revoke` | Revoke link | Revogar link | Revocar enlace |
| `calendar.link` | Calendar link | Link do calendário | Enlace del calendario |

Run `yarn test` — expected: locale test passes.

- [ ] **Step 3: Editor** (`ScheduleForm.tsx`)

```tsx
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { Layer, PersonRef, Schedule, Window } from '../api'
import { ErrorText, Field } from './Field'
import { Icon } from './Icon'
import { Select } from './Select'

export type ScheduleInput = Pick<Schedule, 'name' | 'timezone' | 'layers'>

type Props = {
  members: PersonRef[]
  initial?: ScheduleInput
  timezone: string
  error: string
  onSave: (input: ScheduleInput) => void
  onCancel: () => void
}

// 2027-01-03 is a Sunday, so day n of that week has weekday n.
const weekdayName = (day: number, language: string) =>
  new Intl.DateTimeFormat(language, { weekday: 'short', timeZone: 'UTC' }).format(Date.UTC(2027, 0, 3 + day))

const clock = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`
const minutes = (s: string) => Number(s.slice(0, 2)) * 60 + Number(s.slice(3))

const newLayer = (): Layer => ({
  participants: [], rotation: { kind: 'weekly' },
  start: `${new Date().toLocaleDateString('en-CA')}T09:00`,
})

export function ScheduleForm({ members, initial, timezone, error, onSave, onCancel }: Props) {
  const { t, i18n } = useTranslation()
  const [name, setName] = useState(initial?.name ?? '')
  const [zone, setZone] = useState(initial?.timezone ?? timezone)
  const [layers, setLayers] = useState<Layer[]>(initial?.layers ?? [newLayer()])
  const names = new Map(members.map((m) => [m.id, m.name]))
  const patch = (i: number, change: Partial<Layer>) =>
    setLayers(layers.map((l, j) => (j === i ? { ...l, ...change } : l)))

  function move(i: number, from: number, by: number) {
    const next = [...layers[i].participants]
    ;[next[from], next[from + by]] = [next[from + by], next[from]]
    patch(i, { participants: next })
  }
  function patchWindow(i: number, w: number, change: Partial<Window>) {
    patch(i, { restrictions: layers[i].restrictions!.map((r, j) => (j === w ? { ...r, ...change } : r)) })
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    onSave({ name, timezone: zone, layers })
  }

  return (
    <form className="schedule-form" onSubmit={submit}>
      <Field label={t('field.name')} value={name} onChange={(e) => setName(e.target.value)} />
      <Select label={t('field.timezone')} value={zone} onChange={setZone}
        options={[...new Set(['UTC', zone, ...Intl.supportedValuesOf('timeZone')])].map((z) => ({ value: z, label: z }))} />
      {layers.map((l, i) => (
        <fieldset key={i} className="layer">
          <legend>{t('schedules.layer', { n: i + 1 })}</legend>
          <div className="row">
            <Field label={t('schedules.start')} type="datetime-local" value={l.start}
              onChange={(e) => patch(i, { start: e.target.value })} />
            <Select label={t('schedules.rotation')} value={l.rotation.kind}
              onChange={(kind) => patch(i, { rotation: kind === 'hours' ? { kind, hours: 12 } : { kind: kind as 'daily' | 'weekly' } })}
              options={(['daily', 'weekly', 'hours'] as const).map((k) => ({ value: k, label: t(`schedules.${k}`) }))} />
            {l.rotation.kind === 'hours' && (
              <Field label={t('schedules.hoursCount')} type="number" min={1} max={720} value={l.rotation.hours}
                onChange={(e) => patch(i, { rotation: { kind: 'hours', hours: Number(e.target.value) } })} />
            )}
          </div>
          <span className="select-label">{t('schedules.participants')}</span>
          <ol className="order">
            {l.participants.map((id, p) => (
              <li key={id}>
                <span>{names.get(id) ?? `#${id}`}</span>
                <button type="button" className="icon-button" disabled={p === 0} onClick={() => move(i, p, -1)}
                  aria-label={t('schedules.moveUp', { name: names.get(id) })}>↑</button>
                <button type="button" className="icon-button" disabled={p === l.participants.length - 1}
                  onClick={() => move(i, p, 1)} aria-label={t('schedules.moveDown', { name: names.get(id) })}>↓</button>
                <button type="button" className="icon-button"
                  onClick={() => patch(i, { participants: l.participants.filter((x) => x !== id) })}
                  aria-label={t('schedules.removePerson', { name: names.get(id) })}><Icon name="close" /></button>
              </li>
            ))}
          </ol>
          <Select label={t('schedules.addPerson')} value=""
            onChange={(v) => v && patch(i, { participants: [...l.participants, Number(v)] })}
            options={[{ value: '', label: t('schedules.addPerson') },
              ...members.filter((m) => !l.participants.includes(m.id)).map((m) => ({ value: String(m.id), label: m.name }))]} />
          {l.restrictions?.map((r, w) => (
            <div key={w} className="window">
              <span className="select-label">{t('schedules.windows')}</span>
              <div className="days">
                {[1, 2, 3, 4, 5, 6, 0].map((day) => (
                  <button key={day} type="button" aria-pressed={r.days.includes(day)} className="day-toggle"
                    onClick={() => patchWindow(i, w, { days: r.days.includes(day) ? r.days.filter((d) => d !== day) : [...r.days, day] })}>
                    {weekdayName(day, i18n.language)}
                  </button>
                ))}
              </div>
              <div className="row">
                <Field label={t('schedules.from')} type="time" value={clock(r.from)}
                  onChange={(e) => patchWindow(i, w, { from: minutes(e.target.value) })} />
                <Field label={t('schedules.to')} type="time" value={clock(r.to)}
                  onChange={(e) => patchWindow(i, w, { to: minutes(e.target.value) })} />
              </div>
              <button type="button" className="quiet"
                onClick={() => patch(i, { restrictions: l.restrictions!.filter((_, j) => j !== w) })}>
                {t('schedules.removeWindow')}
              </button>
            </div>
          ))}
          <div className="row">
            <button type="button" className="quiet"
              onClick={() => patch(i, { restrictions: [...(l.restrictions ?? []), { days: [1, 2, 3, 4, 5], from: 540, to: 1080 }] })}>
              {t('schedules.addWindow')}
            </button>
            {layers.length > 1 && (
              <button type="button" className="quiet" onClick={() => setLayers(layers.filter((_, j) => j !== i))}>
                {t('schedules.removeLayer')}
              </button>
            )}
          </div>
        </fieldset>
      ))}
      <button type="button" className="quiet" onClick={() => setLayers([...layers, newLayer()])}>
        <Icon name="plus" />{t('schedules.addLayer')}
      </button>
      <ErrorText code={error} />
      <div className="row end">
        <button type="button" className="quiet" onClick={onCancel}>{t('action.cancel')}</button>
        <button>{t('action.save')}</button>
      </div>
    </form>
  )
}
```

- [ ] **Step 4: Tab content** (`TeamSchedules.tsx`)

```tsx
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router-dom'
import { api, useAsync, type PersonRef, type Schedule } from '../api'
import { ErrorText } from './Field'
import { Icon } from './Icon'
import { ScheduleForm, type ScheduleInput } from './ScheduleForm'

type Props = { teamId: number; members: PersonRef[]; canManage: boolean; timezone: string }

export function TeamSchedules({ teamId, members, canManage, timezone }: Props) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<Schedule[]>()
  const [creating, setCreating] = useState(false)
  useEffect(() => { void run(async () => setList(await api<Schedule[]>('GET', `/teams/${teamId}/schedules`))) }, [teamId])

  async function create(input: ScheduleInput) {
    await run(async () => {
      const s = await api<Schedule>('POST', `/teams/${teamId}/schedules`, input)
      navigate(`/schedules/${s.id}`)
    })
  }

  if (creating) {
    return (
      <div className="settings">
        <ScheduleForm members={members} timezone={timezone} error={error} onSave={(i) => void create(i)}
          onCancel={() => { clear(); setCreating(false) }} />
      </div>
    )
  }
  return (
    <>
      {canManage && (
        <div className="tools">
          {members.length === 0 && <span className="count">{t('schedules.noMembers')}</span>}
          <button className="end" disabled={members.length === 0} onClick={() => setCreating(true)}>
            <Icon name="plus" />{t('schedules.new')}
          </button>
        </div>
      )}
      <ErrorText code={error} />
      {list?.length === 0 && <p className="empty">{t('schedules.empty')}</p>}
      <ul className="teams">
        {list?.map((s) => (
          <li key={s.id}><Link to={`/schedules/${s.id}`}><strong>{s.name}</strong><span>{s.timezone}</span></Link></li>
        ))}
      </ul>
    </>
  )
}
```

- [ ] **Step 5:** In `TeamDetail.tsx`:
  - replace the tab guard with `if (tab && tab !== 'schedules' && (tab !== 'settings' || !canManage)) return <Navigate to={`/teams/${id}`} replace />`;
  - add between the two tab links: `<NavLink to={`/teams/${id}/schedules`}><Icon name="calendar" />{t('schedules.title')}</NavLink>`;
  - add after the members block: `{tab === 'schedules' && <TeamSchedules teamId={team.id} canManage={canManage} timezone={me.timezone} members={members.filter((m) => byId.get(m.userId)?.active).map((m) => ({ id: m.userId, name: m.name }))} />}`.

  In `Icon.tsx` add `calendar: 'M5 5h14v15H5zM5 10h14M9 3v4M15 3v4'` and `oncall: 'M6 10a6 6 0 0 1 12 0c0 5 2 6 2 6H4s2-1 2-6M10 20h4'`.

  Append to `styles.css`:

```css
.schedule-form { max-width: 44rem; }
.row { display: flex; flex-wrap: wrap; gap: .75rem; align-items: end; }
.row > * { flex: 1 1 12rem; }
.row > button { flex: 0 0 auto; }
.row.end { justify-content: flex-end; }
.layer { display: grid; gap: .9rem; margin: 0; padding: 1.2rem; border: 1px solid var(--line); border-radius: 10px; min-width: 0; }
.layer legend { font-weight: 600; padding: 0 .4rem; }
.order { margin: 0; padding: 0 0 0 1.4rem; display: grid; gap: .25rem; }
.order li > span { display: inline-block; min-width: 12rem; }
.window { display: grid; gap: .6rem; padding-top: .9rem; border-top: 1px solid var(--line); }
.window > button { justify-self: start; }
.days { display: flex; flex-wrap: wrap; gap: .3rem; }
button.day-toggle { background: var(--panel); color: var(--muted); border-color: var(--field-line); }
button.day-toggle[aria-pressed="true"] { background: var(--accent); color: #fff; border-color: var(--accent); }
```

- [ ] **Step 6:** `yarn test && yarn build` — expected: pass.
- [ ] **Step 7:** `git add web && git commit -m "feat: create schedules from the team page"`

---

### Task 6: Schedule page with calendar and overrides

**Files:** Create `web/src/timeline.ts`, `web/src/timeline.test.ts`, `web/src/components/Timeline.tsx`, `web/src/pages/ScheduleDetail.tsx`; modify `web/src/App.tsx`, `web/src/styles.css`

**Interfaces — Consumes:** `Shift`, `ScheduleForm`. **Produces:** `byDay(shifts, from: Date, days: number)`, `color(id)`, route `/schedules/:id/:tab?`.

- [ ] **Step 1: Test** (`timeline.test.ts`)

```ts
import { describe, expect, it } from 'vitest'
import { byDay } from './timeline'

const at = (day: number, hour: number) => new Date(2027, 0, day, hour).toISOString()

describe('byDay', () => {
  it('cuts a shift at midnight and places each piece in its day', () => {
    const rows = byDay([{ start: at(4, 12), end: at(5, 6), users: [] }], new Date(2027, 0, 4), 3)
    expect(rows.map((r) => r.parts.map((p) => [p.left, p.width]))).toEqual([[[50, 50]], [[0, 25]], []])
  })
})
```

- [ ] **Step 2:** `yarn test` — expected: FAIL, cannot resolve `./timeline`.
- [ ] **Step 3:** `timeline.ts`

```ts
import type { Shift } from './api'

export function byDay(shifts: Shift[], from: Date, days: number) {
  return Array.from({ length: days }, (_, i) => {
    const day = new Date(from.getFullYear(), from.getMonth(), from.getDate() + i)
    const next = new Date(from.getFullYear(), from.getMonth(), from.getDate() + i + 1)
    const length = next.getTime() - day.getTime() // 23 or 25 hours on DST days
    const parts = shifts.flatMap((shift) => {
      const start = Math.max(Date.parse(shift.start), day.getTime())
      const end = Math.min(Date.parse(shift.end), next.getTime())
      return end > start
        ? [{ shift, left: ((start - day.getTime()) / length) * 100, width: ((end - start) / length) * 100 }]
        : []
    })
    return { day, parts }
  })
}

/** A stable colour per person. */
export const color = (id: number) => `hsl(${(id * 137) % 360} 55% 40%)`
```

- [ ] **Step 4:** `Timeline.tsx`

```tsx
import { useTranslation } from 'react-i18next'
import type { Shift } from '../api'
import { byDay, color } from '../timeline'

export function Timeline({ shifts, from, days }: { shifts: Shift[]; from: Date; days: number }) {
  const { t, i18n } = useTranslation()
  const day = new Intl.DateTimeFormat(i18n.language, { weekday: 'short', day: '2-digit', month: '2-digit' })
  const time = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const names = (s: Shift) => s.users.map((u) => u.name).join(', ') || t('schedules.nobody')
  return (
    <ol className="timeline">
      {byDay(shifts, from, days).map((row) => (
        <li key={row.day.toISOString()}>
          <span>{day.format(row.day)}</span>
          <div className="track">
            {row.parts.map(({ shift, left, width }) => {
              const label = `${names(shift)} · ${time.format(new Date(shift.start))} – ${time.format(new Date(shift.end))}`
              return (
                <div key={shift.start} className={shift.users.length ? 'slot' : 'slot nobody'} title={label}
                  aria-label={label} role="img"
                  style={{ left: `${left}%`, width: `${width}%`, background: shift.users[0] && color(shift.users[0].id) }}>
                  {names(shift)}
                </div>
              )
            })}
          </div>
        </li>
      ))}
    </ol>
  )
}
```

```css
.timeline { list-style: none; margin: 0; padding: 0 1.7rem 1.7rem; }
.timeline li { display: grid; grid-template-columns: 7rem minmax(0, 1fr); gap: .8rem; align-items: center; padding: .3rem 0; border-bottom: 1px solid var(--line); }
.timeline li > span { color: var(--muted); font-variant-numeric: tabular-nums; }
.track { position: relative; height: 2rem; }
.slot { position: absolute; top: 0; bottom: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; padding: 0 .5rem; border-radius: 6px; border-right: 2px solid var(--bg); color: #fff; font-size: .9rem; line-height: 2rem; }
.slot.nobody { background: var(--hover); color: var(--muted); }
```

- [ ] **Step 5:** `ScheduleDetail.tsx`

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, NavLink, useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Override, type PersonRef, type Schedule, type Shift, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { ScheduleForm, type ScheduleInput } from '../components/ScheduleForm'
import { Select } from '../components/Select'
import { Timeline } from '../components/Timeline'

type Detail = { schedule: Schedule; overrides: Override[] | null; members: PersonRef[]; canManage: boolean; canOverride: boolean }

const DAYS = 14
const midnight = (offset: number) => {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + offset)
}

export function ScheduleDetail({ me }: { me: User }) {
  const { t, i18n } = useTranslation()
  const { id, tab } = useParams()
  const navigate = useNavigate()
  const { error, run, clear } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [shifts, setShifts] = useState<Shift[]>([])
  const [offset, setOffset] = useState(0)
  const [adding, setAdding] = useState(false)
  const [kind, setKind] = useState<Override['kind']>('replace')
  const from = midnight(offset)

  const load = () => run(async () => {
    setDetail(await api<Detail>('GET', `/schedules/${id}`))
    const query = new URLSearchParams({ from: from.toISOString(), to: midnight(offset + DAYS).toISOString() })
    setShifts(await api<Shift[]>('GET', `/schedules/${id}/shifts?${query}`))
  })
  useEffect(() => { void load() }, [id, offset])

  if (!detail) return <ErrorText code={error} />
  const { schedule, members, canManage, canOverride } = detail
  const overrides = detail.overrides ?? []
  const name = (userId: number) => members.find((m) => m.id === userId)?.name ?? `#${userId}`
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const options = members.map((m) => ({ value: String(m.id), label: m.name }))

  async function save(input: ScheduleInput) {
    if (await run(() => api('PUT', `/schedules/${id}`, input))) {
      await load()
      navigate(`/schedules/${id}`)
    }
  }
  async function remove() {
    if (!window.confirm(t('schedules.confirmDelete', { name: schedule.name }))) return
    if (await run(() => api('DELETE', `/schedules/${id}`))) navigate(`/teams/${schedule.teamId}/schedules`)
  }
  async function addOverride(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    const body = {
      kind, userId: Number(data.get('userId')),
      replacedUserId: kind === 'replace' ? Number(data.get('replacedUserId')) : null,
      startsAt: new Date(String(data.get('startsAt'))).toISOString(),
      endsAt: new Date(String(data.get('endsAt'))).toISOString(),
    }
    if (await run(() => api('POST', `/schedules/${id}/overrides`, body))) {
      setAdding(false)
      await load()
    }
  }
  const close = () => { clear(); setAdding(false) }

  return (
    <>
      <header className="team-head">
        <Link className="back" to={`/teams/${schedule.teamId}/schedules`}>{schedule.teamName} /</Link>
        <div className="team-title">
          <span className="team-mark" aria-hidden="true"><Icon name="calendar" /></span>
          <div><h1>{schedule.name}</h1><p>{schedule.timezone}</p></div>
        </div>
        <nav className="tabs" aria-label={schedule.name}>
          <NavLink to={`/schedules/${id}`} end>{t('schedules.calendar')}</NavLink>
          <NavLink to={`/schedules/${id}/overrides`}>{t('overrides.title')}</NavLink>
          {canManage && <NavLink to={`/schedules/${id}/layers`}>{t('schedules.layers')}</NavLink>}
        </nav>
      </header>
      {!adding && tab !== 'layers' && <ErrorText code={error} />}

      {!tab && (
        <>
          <div className="tools">
            <button className="quiet" onClick={() => setOffset(offset - DAYS)} aria-label={t('schedules.previous')}>←</button>
            <button className="quiet" onClick={() => setOffset(0)}>{t('schedules.today')}</button>
            <button className="quiet" onClick={() => setOffset(offset + DAYS)} aria-label={t('schedules.next')}>→</button>
            <span className="count">{t('schedules.shownIn', { zone: Intl.DateTimeFormat().resolvedOptions().timeZone })}</span>
          </div>
          <Timeline shifts={shifts} from={from} days={DAYS} />
        </>
      )}

      {tab === 'overrides' && (
        <>
          {canOverride && (
            <div className="tools">
              <button className="end" onClick={() => { clear(); setAdding(true) }}><Icon name="plus" />{t('overrides.new')}</button>
            </div>
          )}
          {overrides.length === 0 && <p className="empty">{t('overrides.empty')}</p>}
          {overrides.length > 0 && (
            <table>
              <thead><tr><th>{t('overrides.kind')}</th><th>{t('overrides.person')}</th><th>{t('overrides.starts')}</th><th>{t('overrides.ends')}</th><th /></tr></thead>
              <tbody>
                {overrides.map((o) => (
                  <tr key={o.id}>
                    <td>{t(`overrides.${o.kind}`)}</td>
                    <td>{name(o.userId)}{o.replacedUserId && ` → ${name(o.replacedUserId)}`}</td>
                    <td>{when.format(new Date(o.startsAt))}</td>
                    <td>{when.format(new Date(o.endsAt))}</td>
                    <td className="actions">{(canManage || o.createdBy === me.id) && (
                      <button className="quiet" onClick={() => void run(() => api('DELETE', `/overrides/${o.id}`)).then(load)}>
                        {t('action.remove')}
                      </button>
                    )}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </>
      )}

      {tab === 'layers' && canManage && (
        <div className="settings">
          <ScheduleForm key={schedule.id} members={members} initial={schedule} timezone={me.timezone} error={error}
            onSave={(i) => void save(i)} onCancel={() => { clear(); navigate(`/schedules/${id}`) }} />
          <button className="danger" onClick={() => void remove()}>{t('action.delete')}</button>
        </div>
      )}

      {adding && (
        <Modal title={t('overrides.new')} onClose={close}>
          <form onSubmit={(e) => void addOverride(e)}>
            <Select label={t('overrides.kind')} value={kind} onChange={(v) => setKind(v as Override['kind'])}
              options={(['replace', 'add', 'remove'] as const).map((k) => ({ value: k, label: t(`overrides.${k}`) }))} />
            <Select label={t('overrides.person')} name="userId" options={options} />
            {kind === 'replace' && <Select label={t('overrides.replaced')} name="replacedUserId" options={options} defaultValue={options[1]?.value} />}
            <Field label={t('overrides.starts')} name="startsAt" type="datetime-local" />
            <Field label={t('overrides.ends')} name="endsAt" type="datetime-local" />
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={close}>{t('action.cancel')}</button>
              <button>{t('action.add')}</button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}
```

- [ ] **Step 6:** In `App.tsx`: import `ScheduleDetail` and add `<Route path="/schedules/:id/:tab?" element={<ScheduleDetail me={state.user} />} />`.
- [ ] **Step 7:** `yarn test && yarn build` — expected: pass.
- [ ] **Step 8:** `git add web && git commit -m "feat: show the on-call calendar and overrides"`

---

### Task 7: "On call now" page and calendar link

**Files:** Create `web/src/pages/OnCall.tsx`; modify `web/src/App.tsx`, `web/src/components/Layout.tsx`, `web/src/pages/Profile.tsx`

- [ ] **Step 1:** `OnCall.tsx`

```tsx
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type OnCallEntry } from '../api'
import { ErrorText } from '../components/Field'
import { Person } from '../components/Person'

export function OnCall() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [list, setList] = useState<OnCallEntry[]>()
  useEffect(() => {
    const load = () => void run(async () => setList(await api<OnCallEntry[]>('GET', '/oncall')))
    load()
    const timer = setInterval(load, 60_000)
    return () => clearInterval(timer)
  }, [])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  return (
    <>
      <header className="page-head"><h1>{t('nav.oncall')}</h1></header>
      <ErrorText code={error} />
      {list?.length === 0 && <p className="empty">{t('oncall.empty')}</p>}
      {!!list?.length && (
        <table>
          <thead><tr><th>{t('nav.teams')}</th><th>{t('schedules.title')}</th><th>{t('nav.oncall')}</th><th /></tr></thead>
          <tbody>
            {list.map((e) => (
              <tr key={e.scheduleId}>
                <td><Link to={`/teams/${e.teamId}`}>{e.teamName}</Link></td>
                <td><Link to={`/schedules/${e.scheduleId}`}>{e.scheduleName}</Link></td>
                <td>
                  {e.users.length === 0 && <span className="tag">{t('schedules.nobody')}</span>}
                  {e.users.map((u) => <Person key={u.id} name={u.name} email="" />)}
                </td>
                <td>{e.until && t('oncall.until', { time: when.format(new Date(e.until)) })}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
```

- [ ] **Step 2:** In `App.tsx` add `<Route path="/on-call" element={<OnCall />} />` and change the fallback to `<Navigate to="/on-call" replace />`. In `Layout.tsx` add as the first nav link `<NavLink to="/on-call"><Icon name="oncall" />{t('nav.oncall')}</NavLink>`.
- [ ] **Step 3:** In `Profile.tsx` add `const [link, setLink] = useState('')` and this section at the end:

```tsx
      <section className="section">
        <h2>{t('calendar.title')}</h2>
        <form onSubmit={(e) => {
          e.preventDefault()
          void run(async () => setLink(location.origin + (await api<{ path: string }>('POST', '/me/calendar-token')).path))
        }}>
          <p>{t('calendar.hint')}</p>
          {link && <Field label={t('calendar.link')} value={link} readOnly onFocus={(e) => e.target.select()} />}
          <div className="row">
            <button>{t('calendar.create')}</button>
            <button type="button" className="quiet"
              onClick={() => void run(() => api('DELETE', '/me/calendar-token')).then((ok) => ok && setLink(''))}>
              {t('calendar.revoke')}
            </button>
          </div>
        </form>
      </section>
```

- [ ] **Step 4:** `yarn test && yarn build` — expected: pass.
- [ ] **Step 5:** `git add web && git commit -m "feat: add the on-call page and calendar link"`

---

### Task 8: Browser test and documentation

**Files:** Modify `web/e2e/basics.spec.ts`, `website/sidebars.ts`; create `website/docs/schedules.md` and its `pt-BR` and `es` versions under `website/i18n/<lang>/docusaurus-plugin-content-docs/current/`; modify the three READMEs

- [ ] **Step 1:** In `basics.spec.ts`, just before the line that clicks the `Perfil` link:

```ts
  await page.getByRole('link', { name: 'Escalas' }).click()
  await page.getByRole('button', { name: 'Nova escala' }).click()
  await page.getByLabel('Nome').fill('Primária')
  await page.getByRole('combobox', { name: 'Adicionar pessoa' }).click()
  await page.getByRole('option', { name: 'Bob' }).click()
  await page.getByLabel('Primeira troca (fuso da escala)').fill('2020-01-01T09:00')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByRole('heading', { name: 'Primária', level: 1 })).toBeVisible()
  await expect(page.getByRole('img', { name: /^Bob ·/ }).first()).toBeVisible()
  await page.getByRole('link', { name: 'Plantão', exact: true }).click()
  await expect(page.getByRole('row', { name: /Primária.*Bob/ })).toBeVisible()
```

Run it against the throwaway copy (see Global Constraints) — expected: `1 passed`. Take screenshots of the team tab, the editor, the calendar and the on-call page, in light, dark and 390px width, and check there is no horizontal scroll.

- [ ] **Step 2:** `website/docs/schedules.md`

```markdown
---
title: Schedules
---

A schedule says who is on call and when. Create it in **Teams → your team → Schedules**.

- **Layers** rotate people in order: daily, weekly or every N hours. Layers add up, so two layers mean two people on call.
- **Time windows** limit a layer to some weekdays and hours.
- Handoffs follow the clock of the schedule's time zone, including daylight saving.
- **Overrides** let someone cover, join or leave for a period without changing the schedule.
- Only active team members count: removing someone changes the order for those after them.

## Your calendar

In your profile, generate a calendar link and subscribe to it in Google Calendar, Outlook or any app that reads iCal. Anyone with the link can read your shifts; generate a new one or revoke it at any time.
```

`pt-BR`:

```markdown
---
title: Escalas
---

A escala define quem está de plantão e quando. Crie em **Times → seu time → Escalas**.

- **Camadas** fazem o rodízio das pessoas em ordem: diário, semanal ou a cada N horas. Camadas se somam: duas camadas significam duas pessoas de plantão.
- **Horários** limitam uma camada a alguns dias e horas.
- As trocas seguem o relógio do fuso da escala, inclusive no horário de verão.
- **Trocas pontuais** permitem cobrir, somar ou retirar alguém por um período sem mudar a escala.
- Só membros ativos do time contam: remover alguém muda a ordem de quem vem depois.

## Seu calendário

No seu perfil, gere um link de calendário e assine no Google Agenda, Outlook ou outro app que leia iCal. Quem tiver o link lê seus plantões; gere outro ou revogue quando quiser.
```

`es`:

```markdown
---
title: Turnos
---

Un turno define quién está de guardia y cuándo. Créalo en **Equipos → tu equipo → Turnos**.

- Las **capas** rotan a las personas en orden: diaria, semanal o cada N horas. Las capas se suman: dos capas significan dos personas de guardia.
- Los **horarios** limitan una capa a ciertos días y horas.
- Los relevos siguen el reloj de la zona del turno, incluido el horario de verano.
- Los **cambios** permiten cubrir, sumar o retirar a alguien por un período sin modificar el turno.
- Solo cuentan los miembros activos del equipo: quitar a alguien cambia el orden de quienes siguen.

## Tu calendario

En tu perfil, genera un enlace de calendario y suscríbete en Google Calendar, Outlook u otra aplicación que lea iCal. Cualquiera con el enlace ve tus guardias; genera otro o revócalo cuando quieras.
```

`sidebars.ts`: `docs: ['getting-started', 'people-and-teams', 'schedules', 'translating']`. In each README, add schedules, overrides and iCal feeds to the feature list, keeping the note that alerts and notifications do not exist yet.

- [ ] **Step 3:** `cd website && yarn build && node check-i18n.mjs` — expected: three locales built, no warnings.
- [ ] **Step 4:** `git add web/e2e website README*.md && git commit -m "docs: document schedules and cover them end to end"`
