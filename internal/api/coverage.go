package api

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) createTemporary(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	var in struct {
		directory.Temporary
		AllowGaps bool
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	members, err := s.Store.ActiveMembers(r.Context(), sc.TeamID)
	if err != nil {
		return err
	}
	t := in.Temporary
	if !t.StartsAt.Before(t.EndsAt) || t.EndsAt.Sub(t.StartsAt) > 92*24*time.Hour || len(t.Shifts) == 0 || len(t.Shifts) > 200 {
		return errInvalid
	}
	for _, a := range t.Shifts {
		if members[a.UserID] == "" || !a.Start.Before(a.End) || a.Start.Before(t.StartsAt) || a.End.After(t.EndsAt) {
			return errInvalid
		}
	}
	if !in.AllowGaps && !t.Covered() {
		return apiError{400, "coverage_gap"}
	}
	id, err := s.Store.CreateTemporary(r.Context(), me.ID, sc.ID, t)
	if err != nil {
		return err
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

func (s *server) deleteTemporary(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	id, err := pathID(r, "temporary")
	if err != nil {
		return err
	}
	if err := s.Store.DeleteTemporary(r.Context(), me.ID, sc.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

var (
	clockTime  = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	slackGroup = regexp.MustCompile(`^S[A-Z0-9]{2,20}$`)
)

func (s *server) getNotices(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	list, err := s.Handover.Notices(r.Context(), sc.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"notices": list, "slackGroup": sc.SlackGroup})
	return nil
}

func (s *server) createNotice(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	var in struct {
		Provider, Address, At string
		Days                  []int16
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	in.Address = strings.TrimSpace(in.Address)
	addressed := slices.Contains([]string{"slack", "telegram", "email"}, in.Provider)
	fixed := slices.Contains([]string{"discord", "rocketchat", "teams", "webhook"}, in.Provider)
	ok := (addressed && in.Address != "" && len(in.Address) <= 254) || (fixed && in.Address == "")
	if in.At != "" {
		ok = ok && clockTime.MatchString(in.At) && len(in.Days) > 0 && len(in.Days) <= 7 &&
			!slices.ContainsFunc(in.Days, func(d int16) bool { return d < 0 || d > 6 })
	} else {
		in.Days = []int16{}
	}
	if !ok {
		return errInvalid
	}
	if err := s.Handover.Add(r.Context(), me.ID, sc.ID, in.Provider, in.Address, in.At, in.Days); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) deleteNotice(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	id, err := pathID(r, "notice")
	if err != nil {
		return err
	}
	if err := s.Handover.Delete(r.Context(), me.ID, sc.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) setSlackGroup(w http.ResponseWriter, r *http.Request, me directory.User) error {
	sc, manage, err := s.scheduleInPath(r, me)
	if err != nil {
		return err
	}
	if !manage {
		return errForbidden
	}
	var in struct{ Group string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.Group = strings.TrimSpace(in.Group); in.Group != "" && !slackGroup.MatchString(in.Group) {
		return errInvalid
	}
	if err := s.Handover.SetSlackGroup(r.Context(), me.ID, sc.ID, in.Group); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
