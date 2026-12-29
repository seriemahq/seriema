package api

import (
	"crypto/rand"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/schedule"
)

type person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func people(ids []string, names map[string]string) []person {
	out := []person{}
	for _, id := range ids {
		out = append(out, person{ID: id, Name: names[id]})
	}
	return out
}

func validLayer(l schedule.Layer, members map[string]string) bool {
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
	case schedule.Daily, schedule.Weekly, schedule.Monthly:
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

func (s *server) readSchedule(w http.ResponseWriter, r *http.Request, teamID string) (directory.Schedule, error) {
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
	people, err := limits.Of(r.Context(), s.Pool, "peoplePerRotation")
	if err != nil {
		return in, err
	}
	seen := map[string]bool{}
	for i, l := range in.Layers {
		if !validLayer(l, members) || len(l.ID) > 40 || strings.Contains(l.ID, "/") {
			return in, errInvalid
		}
		if len(l.Participants) > people {
			return in, limits.ErrReached
		}
		if l.ID == "" || seen[l.ID] {
			in.Layers[i].ID = strings.ToLower(rand.Text())
		}
		seen[in.Layers[i].ID] = true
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
	in.ID = ""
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
func (s *server) shiftsOf(r *http.Request, sc directory.Schedule, from, to time.Time) ([]schedule.Shift, map[string]string, error) {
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
	list, err := s.Store.Schedules(r.Context(), "")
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
		unreachable, err := s.Contacts.WithoutRules(r.Context(), shifts[0].Users)
		if err != nil {
			return err
		}
		out = append(out, map[string]any{"unreachable": unreachable, "teamId": sc.TeamID, "teamName": sc.TeamName, "scheduleId": sc.ID,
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
