package api

import (
	"net/http"
	"slices"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) listAlerts(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	status, service := r.URL.Query().Get("status"), r.URL.Query().Get("service")
	if !slices.Contains([]string{"", "open", "acked", "closed"}, status) ||
		(service != "" && !uuidPattern.MatchString(service)) {
		return errInvalid
	}
	list, err := s.Alerts.List(r.Context(), status, service)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) alertInPath(r *http.Request, me directory.User) (a alert.Alert, events []alert.Event, canAct bool, err error) {
	id, err := pathID(r, "id")
	if err != nil {
		return
	}
	if a, events, err = s.Alerts.Get(r.Context(), id); err != nil {
		return
	}
	if canAct = me.Role == "admin"; !canAct {
		canAct, err = s.Store.IsMember(r.Context(), a.TeamID, me.ID)
	}
	return
}

func (s *server) getAlert(w http.ResponseWriter, r *http.Request, me directory.User) error {
	a, events, canAct, err := s.alertInPath(r, me)
	if err != nil {
		return err
	}
	sent, err := s.Queue.ForAlert(r.Context(), a.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"alert": a, "events": events, "canAct": canAct, "notifications": sent})
	return nil
}

func (s *server) moveAlert(to string) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		a, _, canAct, err := s.alertInPath(r, me)
		if err != nil {
			return err
		}
		if !canAct {
			return errForbidden
		}
		if err := s.Alerts.Move(r.Context(), me.ID, a.ID, to); err != nil {
			return err
		}
		w.WriteHeader(204)
		return nil
	}
}

func (s *server) createAlert(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		ServiceID, Title, Details string
		Priority                  int
		PlaybookURL, GraphURL     string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !uuidPattern.MatchString(in.ServiceID) {
		return errInvalid
	}
	id, err := s.Alerts.Create(r.Context(), me.ID, in.ServiceID, in.Title, in.Details, in.Priority,
		map[string]string{"runbook_url": in.PlaybookURL, "dashboard_url": in.GraphURL})
	if err != nil {
		return err
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

func (s *server) commentAlert(w http.ResponseWriter, r *http.Request, me directory.User) error {
	a, _, canAct, err := s.alertInPath(r, me)
	if err != nil {
		return err
	}
	if !canAct {
		return errForbidden
	}
	var in struct{ Text string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Alerts.Comment(r.Context(), me.ID, a.ID, in.Text); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) escalateAlert(w http.ResponseWriter, r *http.Request, me directory.User) error {
	a, _, canAct, err := s.alertInPath(r, me)
	if err != nil {
		return err
	}
	if !canAct {
		return errForbidden
	}
	if err := s.Policies.EscalateNow(r.Context(), me.ID, a.ID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
