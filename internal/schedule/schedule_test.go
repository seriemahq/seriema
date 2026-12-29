package schedule

import (
	"slices"
	"strings"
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
	weekly := Layer{Participants: []string{"1", "2", "3"}, Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Weekly}}
	daily := Layer{Participants: []string{"4", "5"}, Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Daily}}
	night := Layer{Participants: []string{"6"}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Daily},
		Restrictions: []Window{{Days: workdays, From: 22 * 60, To: 6 * 60}}}

	cases := []struct {
		name   string
		layers []Layer
		when   string
		want   []string
	}{
		{"before the start", []Layer{weekly}, "2027-01-04T08:59", []string{}},
		{"first handoff", []Layer{weekly}, "2027-01-04T09:00", []string{"1"}},
		{"just before the next", []Layer{weekly}, "2027-01-11T08:59", []string{"1"}},
		{"second week", []Layer{weekly}, "2027-01-11T09:00", []string{"2"}},
		{"wraps around", []Layer{weekly}, "2027-01-25T09:00", []string{"1"}},
		{"daily", []Layer{daily}, "2027-01-05T09:00", []string{"5"}},
		{"layers add up", []Layer{weekly, daily}, "2027-01-05T10:00", []string{"1", "5"}},
		{"night window, Friday evening", []Layer{night}, "2027-01-08T23:00", []string{"6"}},
		{"night window continues into Saturday", []Layer{night}, "2027-01-09T05:59", []string{"6"}},
		{"night window not on Saturday evening", []Layer{night}, "2027-01-09T23:00", []string{}},
		{"empty layer", []Layer{{Start: "2027-01-04T09:00", Rotation: Rotation{Kind: Daily}}}, "2027-01-05T09:00", []string{}},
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
		{Participants: []string{"1", "2"}, Start: "2027-03-27T09:00", Rotation: Rotation{Kind: Daily}}}}
	for when, want := range map[string]string{"2027-03-28T08:59": "1", "2027-03-28T09:00": "2", "2027-03-29T09:00": "1"} {
		if got := s.OnCall(nil, at(t, lisbon, when)); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: got %v, want %s", when, got, want)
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
		{Participants: []string{"1"}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Weekly}}}}
	span := func(kind string, user, replaced string) []Override {
		return []Override{{Kind: kind, UserID: user, ReplacedID: replaced,
			Start: at(t, utc, "2027-01-02T10:00"), End: at(t, utc, "2027-01-02T12:00")}}
	}
	inside := at(t, utc, "2027-01-02T11:00")
	for name, c := range map[string]struct {
		o    []Override
		want []string
	}{
		"add":                         {span(Add, "2", ""), []string{"1", "2"}},
		"remove":                      {span(Remove, "1", ""), []string{}},
		"replace":                     {span(Replace, "2", "1"), []string{"2"}},
		"replace someone not on call": {span(Replace, "2", "9"), []string{"1"}},
	} {
		if got := s.OnCall(c.o, inside); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
	if got := s.OnCall(span(Remove, "1", ""), at(t, utc, "2027-01-02T12:00")); !slices.Equal(got, []string{"1"}) {
		t.Errorf("end is exclusive: %v", got)
	}
}

func TestShiftsMergeEqualNeighbours(t *testing.T) {
	utc := time.UTC
	s := Schedule{Location: utc, Layers: []Layer{
		{Participants: []string{"1"}, Start: "2027-01-01T00:00", Rotation: Rotation{Kind: Daily}}}}
	o := []Override{{Kind: Replace, UserID: "2", ReplacedID: "1",
		Start: at(t, utc, "2027-01-02T10:00"), End: at(t, utc, "2027-01-02T12:00")}}
	got := s.Shifts(o, at(t, utc, "2027-01-01T00:00"), at(t, utc, "2027-01-04T00:00"))
	if len(got) != 3 || !slices.Equal(got[1].Users, []string{"2"}) || got[0].End != o[0].Start || got[2].Start != o[0].End {
		t.Errorf("shifts = %+v", got)
	}
}

// Every shift must agree with OnCall at any instant inside it.
func TestShiftsAgreeWithOnCall(t *testing.T) {
	for _, zone := range []string{"UTC", "Europe/Lisbon", "Australia/Lord_Howe", "America/Santiago"} {
		loc := load(t, zone)
		s := Schedule{Location: loc, Layers: []Layer{
			{Participants: []string{"1", "2", "3"}, Start: "2027-03-01T02:30", Rotation: Rotation{Kind: Hourly, Hours: 5}},
			{Participants: []string{"4", "5"}, Start: "2027-03-01T09:00", Rotation: Rotation{Kind: Daily},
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

// Joining must not change who is on call now or the order of who comes next.
func TestJoinPutsNewPeopleAtTheEndOfTheQueue(t *testing.T) {
	utc := time.UTC
	layer := Layer{Participants: []string{"a", "b", "c"}, Start: "2027-01-01T09:00", Rotation: Rotation{Kind: Daily}}
	now := at(t, utc, "2027-01-05T12:00") // fifth day: "b"
	joined := layer.Join([]string{"b", "d"}, now, utc)
	s := Schedule{Location: utc, Layers: []Layer{joined}}
	for i, want := range []string{"b", "c", "a", "d", "b"} {
		if got := s.OnCall(nil, now.AddDate(0, 0, i)); !slices.Equal(got, []string{want}) {
			t.Errorf("day %d: got %v, want %s", i, got, want)
		}
	}
	if len(layer.Participants) != 3 {
		t.Error("input changed")
	}

	early := layer.Join([]string{"d"}, at(t, utc, "2026-12-01T00:00"), utc)
	if !slices.Equal(early.Participants, []string{"a", "b", "c", "d"}) {
		t.Errorf("before the start: %v", early.Participants)
	}
}

func TestMonthlyRotationAndTemporary(t *testing.T) {
	s := Schedule{Location: time.UTC, Layers: []Layer{{Participants: []string{"a", "b", "c"},
		Start: "2027-01-31T09:00", Rotation: Rotation{Kind: Monthly}}}}
	at := func(v string) time.Time {
		x, err := time.Parse("2006-01-02 15:04", v)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	for when, want := range map[string]string{
		"2027-02-28 08:59": "a", "2027-02-28 09:00": "b", "2027-03-30 12:00": "b",
		"2027-03-31 09:00": "c", "2027-04-30 09:00": "a",
	} {
		if got := s.OnCall(nil, at(when)); len(got) != 1 || got[0] != want {
			t.Errorf("%s: %v, want %s", when, got, want)
		}
	}
	s.Temporaries = []Temporary{{Start: at("2027-02-01 00:00"), End: at("2027-02-03 00:00"),
		Shifts: []Assignment{{UserID: "z", Start: at("2027-02-01 00:00"), End: at("2027-02-02 00:00")}}}}
	shifts := s.Shifts(nil, at("2027-01-31 12:00"), at("2027-02-04 00:00"))
	var got []string
	for _, sh := range shifts {
		got = append(got, strings.Join(sh.Users, ","))
	}
	if strings.Join(got, "|") != "a|z||a" {
		t.Fatal(got)
	}
}
