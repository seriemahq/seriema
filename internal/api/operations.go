package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) heartbeat(w http.ResponseWriter, r *http.Request) error {
	token := r.PathValue("token")
	if !s.IngestLimiter.Allow("heartbeat:" + token) {
		return errTooMany
	}
	err := s.Alerts.Ping(r.Context(), token, time.Now())
	if errors.Is(err, directory.ErrNotFound) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) createHeartbeat(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Name           string
		TimeoutMinutes int
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	token, err := s.Services.CreateHeartbeat(r.Context(), me.ID, id, in.Name, in.TimeoutMinutes)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 201, map[string]string{"token": token})
	return nil
}

func (s *server) deleteHeartbeat(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Services.DeleteHeartbeat(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) maintenance(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct{ Hours int }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Services.Maintenance(r.Context(), me.ID, id, in.Hours); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) noise(w http.ResponseWriter, r *http.Request, me directory.User) error {
	a, _, canAct, err := s.alertInPath(r, me)
	if err != nil {
		return err
	}
	if !canAct {
		return errForbidden
	}
	var in struct{ Reason string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Alerts.SetNoise(r.Context(), me.ID, a.ID, in.Reason); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// bulk acknowledges or closes several alerts, skipping those that cannot move
// or are not this person's to move.
func (s *server) bulk(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		IDs    []string
		Action string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	to := map[string]string{"ack": "acked", "close": "closed"}[in.Action]
	if to == "" || len(in.IDs) == 0 || len(in.IDs) > 200 {
		return errInvalid
	}
	done := 0
	for _, id := range in.IDs {
		if !uuidPattern.MatchString(id) {
			return errInvalid
		}
		a, _, err := s.Alerts.Get(r.Context(), id)
		if errors.Is(err, directory.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if me.Role != "admin" {
			member, err := s.Store.IsMember(r.Context(), a.TeamID, me.ID)
			if err != nil {
				return err
			}
			if !member {
				continue
			}
		}
		switch err := s.Alerts.Move(r.Context(), me.ID, id, to); {
		case err == nil:
			done++
		case !errors.Is(err, directory.ErrConflict):
			return err
		}
	}
	writeJSON(w, 200, map[string]int{"done": done, "skipped": len(in.IDs) - done})
	return nil
}
