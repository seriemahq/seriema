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
	list, err := s.Store.Schedules(r.Context(), "")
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
				events = append(events, ical.Event{UID: fmt.Sprintf("%s-%d@seriema", sc.ID, sh.Start.Unix()),
					Summary: summary, Start: sh.Start, End: sh.End})
			}
			open = mine
		}
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	_, err = io.WriteString(w, ical.Write(s.Catalog.T(user.Language, "ical.name"), time.Now(), events))
	return err
}
