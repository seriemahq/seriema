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
	// Monthly hands off on the day of the month the layer started, or on the
	// last day of shorter months.
	Monthly = "monthly"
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
	ID           string   `json:"id,omitempty"`
	Participants []string `json:"participants"`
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
	UserID     string
	ReplacedID string // only for Replace
	Start, End time.Time
}

// Temporary replaces the layers with explicit shifts for a period. Overrides
// still apply on top of it.
type Temporary struct {
	Start, End time.Time
	Shifts     []Assignment
}

type Assignment struct {
	UserID string    `json:"userId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type Schedule struct {
	Location    *time.Location
	Layers      []Layer
	Temporaries []Temporary
}

type Shift struct {
	Start, End time.Time
	Users      []string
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

// handoff is when turn n begins, as a wall-clock reading.
func (r Rotation) handoff(start time.Time, n int) time.Time {
	if r.Kind != Monthly {
		return start.Add(time.Duration(n) * r.step())
	}
	first := time.Date(start.Year(), start.Month()+time.Month(n), 1, start.Hour(), start.Minute(), 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(start.Day(), last)-1)
}

// turn counts the handoffs from start up to local, which is not before it.
func (r Rotation) turn(start, local time.Time) int {
	if r.Kind != Monthly {
		return int(local.Sub(start) / r.step())
	}
	n := (local.Year()-start.Year())*12 + int(local.Month()-start.Month())
	if local.Before(r.handoff(start, n)) {
		n--
	}
	return n
}

func (r Rotation) valid() bool { return r.Kind == Monthly || r.step() > 0 }

func (w Window) contains(local time.Time) bool {
	minute := local.Hour()*60 + local.Minute()
	today, yesterday := local.Weekday(), (local.Weekday()+6)%7
	if w.From < w.To {
		return slices.Contains(w.Days, today) && minute >= w.From && minute < w.To
	}
	return slices.Contains(w.Days, today) && minute >= w.From ||
		slices.Contains(w.Days, yesterday) && minute < w.To
}

func (l Layer) at(local time.Time) (string, bool) {
	start, err := ParseStart(l.Start)
	if err != nil || !l.Rotation.valid() || len(l.Participants) == 0 || local.Before(start) {
		return "", false
	}
	if len(l.Restrictions) > 0 && !slices.ContainsFunc(l.Restrictions, func(w Window) bool { return w.contains(local) }) {
		return "", false
	}
	return l.Participants[l.Rotation.turn(start, local)%len(l.Participants)], true
}

// OnCall lists who is on call at t: every layer adds its person, then the
// overrides apply in the order given.
func (s Schedule) OnCall(overrides []Override, t time.Time) []string {
	users := []string{}
	add := func(id string) {
		if !slices.Contains(users, id) {
			users = append(users, id)
		}
	}
	local := wall(t, s.Location)
	i := slices.IndexFunc(s.Temporaries, func(p Temporary) bool { return !t.Before(p.Start) && t.Before(p.End) })
	if i < 0 {
		for _, l := range s.Layers {
			if id, ok := l.at(local); ok {
				add(id)
			}
		}
	} else {
		for _, a := range s.Temporaries[i].Shifts {
			if !t.Before(a.Start) && t.Before(a.End) {
				add(a.UserID)
			}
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
			users = slices.DeleteFunc(users, func(id string) bool { return id == o.UserID })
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
		if err != nil || !l.Rotation.valid() {
			continue
		}
		n := 0
		if first.After(start) {
			n = l.Rotation.turn(start, first)
		}
		for ; l.Rotation.handoff(start, n).Before(last); n++ {
			mark(l.Rotation.handoff(start, n))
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
	for _, p := range s.Temporaries {
		push(p.Start)
		push(p.End)
		for _, a := range p.Shifts {
			push(a.Start)
			push(a.End)
		}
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

// Join adds people to a running rotation as the last in the queue: whoever is
// on call at now stays, and the others keep their turns.
func (l Layer) Join(ids []string, now time.Time, loc *time.Location) Layer {
	var fresh []string
	for _, id := range ids {
		if !slices.Contains(l.Participants, id) && !slices.Contains(fresh, id) {
			fresh = append(fresh, id)
		}
	}
	start, err := ParseStart(l.Start)
	n, local := len(l.Participants), wall(now, loc)
	if len(fresh) == 0 || err != nil || !l.Rotation.valid() || n == 0 || local.Before(start) {
		l.Participants = append(slices.Clone(l.Participants), fresh...)
		return l
	}
	turn := l.Rotation.turn(start, local)
	current := turn % n
	queue := slices.Concat(l.Participants[current:], l.Participants[:current], fresh)
	// The turn number stays, so place the queue where that number lands on its head.
	order := make([]string, len(queue))
	for i, id := range queue {
		order[(turn+i)%len(queue)] = id
	}
	l.Participants = order
	return l
}
