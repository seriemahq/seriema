package api

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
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

// span is how much of the past and future a feed carries.
func span() (time.Time, time.Time) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	return today.AddDate(0, 0, -30), today.AddDate(0, 0, 90)
}

// mine lists the periods in which a person is on call in one schedule.
func (s *server) mine(r *http.Request, sc directory.Schedule, user directory.User, reminders []int32) ([]ical.Event, error) {
	from, to := span()
	shifts, names, err := s.shiftsOf(r, sc, from, to)
	if err != nil || names[user.ID] == "" {
		return nil, err
	}
	var events []ical.Event
	summary := strings.ReplaceAll(s.Catalog.T(user.Language, "ical.summary"), "{schedule}", sc.Name)
	open := false // merges shifts where only the other people change
	for _, sh := range shifts {
		mine := slices.Contains(sh.Users, user.ID)
		switch {
		case mine && open:
			events[len(events)-1].End = sh.End
		case mine:
			events = append(events, ical.Event{UID: fmt.Sprintf("%s-%d@seriema", sc.ID, sh.Start.Unix()),
				Summary: summary, Start: sh.Start, End: sh.End, Reminders: reminders})
		}
		open = mine
	}
	return events, nil
}

// everyone lists every shift of a schedule, named after who holds it.
func (s *server) everyone(r *http.Request, sc directory.Schedule, reminders []int32) ([]ical.Event, error) {
	from, to := span()
	shifts, names, err := s.shiftsOf(r, sc, from, to)
	if err != nil {
		return nil, err
	}
	var events []ical.Event
	for _, sh := range shifts {
		var who []string
		for _, id := range sh.Users {
			who = append(who, names[id])
		}
		if len(who) == 0 {
			continue
		}
		events = append(events, ical.Event{UID: fmt.Sprintf("%s-all-%d@seriema", sc.ID, sh.Start.Unix()),
			Summary: strings.Join(who, ", ") + " · " + sc.Name, Start: sh.Start, End: sh.End, Reminders: reminders})
	}
	return events, nil
}

func (s *server) feed(w http.ResponseWriter, r *http.Request) error {
	token, ok := strings.CutSuffix(r.PathValue("file"), ".ics")
	if !ok {
		return errNotFound
	}
	ctx := r.Context()
	var user directory.User
	var events []ical.Event
	sub, err := s.Store.UseSubscription(ctx, feedHash(token))
	switch {
	case err == nil:
		if user, err = s.Store.User(ctx, sub.UserID); err != nil || !user.Active {
			return errNotFound
		}
		sc, err := s.Store.Schedule(ctx, sub.ScheduleID)
		if err != nil {
			return err
		}
		if sub.FullSchedule {
			events, err = s.everyone(r, sc, sub.Reminders)
		} else {
			events, err = s.mine(r, sc, user, sub.Reminders)
		}
		if err != nil {
			return err
		}
	case errors.Is(err, directory.ErrNotFound):
		// The older address: all of one person's shifts.
		if user, err = s.Store.UserByFeedToken(ctx, feedHash(token)); err != nil {
			return err
		}
		list, err := s.Store.Schedules(ctx, "")
		if err != nil {
			return err
		}
		for _, sc := range list {
			found, err := s.mine(r, sc, user, nil)
			if err != nil {
				return err
			}
			events = append(events, found...)
		}
	default:
		return err
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	_, err = io.WriteString(w, ical.Write(s.Catalog.T(user.Language, "ical.name"), time.Now(), events))
	return err
}

func (s *server) listSubscriptions(w http.ResponseWriter, r *http.Request, me directory.User) error {
	list, err := s.Store.Subscriptions(r.Context(), me.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) createSubscription(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	sc, err := s.Store.Schedule(r.Context(), id)
	if err != nil {
		return err
	}
	var in struct {
		Name      string
		Reminders []int32
		Full      bool
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" || len(in.Name) > 100 || len(in.Reminders) > 5 ||
		slices.ContainsFunc(in.Reminders, func(m int32) bool { return m < 0 || m > 10080 }) {
		return errInvalid
	}
	if in.Reminders == nil {
		in.Reminders = []int32{}
	}
	token := rand.Text()
	if err := s.Store.CreateSubscription(r.Context(), me.ID, sc.ID, in.Name, feedHash(token), in.Reminders, in.Full); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 201, map[string]string{"path": "/ical/" + token + ".ics"})
	return nil
}

func (s *server) deleteSubscription(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Store.DeleteSubscription(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
