package api

import (
	"net"
	"net/http"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/directory"
)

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

func (s *server) allowLink(r *http.Request) error {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !s.IngestLimiter.Allow("ack:" + host) {
		return errTooMany
	}
	return nil
}

func (s *server) showLinked(w http.ResponseWriter, r *http.Request) error {
	if err := s.allowLink(r); err != nil {
		return err
	}
	a, u, err := s.linked(r)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"title": a.Title, "serviceName": a.ServiceName, "teamName": a.TeamName,
		"priority": a.Priority, "status": a.Status, "language": u.Language})
	return nil
}

func (s *server) actLinked(w http.ResponseWriter, r *http.Request) error {
	if err := s.allowLink(r); err != nil {
		return err
	}
	a, u, err := s.linked(r)
	if err != nil {
		return err
	}
	to := map[string]string{"ack": "acked", "close": "closed"}[r.PathValue("action")]
	if to == "" {
		return errInvalid
	}
	if err := s.Alerts.Move(r.Context(), u.ID, a.ID, to); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
