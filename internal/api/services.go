package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
)

// allTeams is the teamId that asks for a service shared by every team.
const allTeams = "all"

type serviceInput struct {
	TeamID, Name, Description, Kind string
	Labels                          map[string]string
}

func (s *server) listServices(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Services.Services(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) createService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	// "all" is asked for by name, so that a forgotten team is not taken for it.
	team := in.TeamID
	if team == allTeams {
		team = ""
	} else if !uuidPattern.MatchString(team) {
		return errInvalid
	}
	// Checked first, so that a service never exists without its required labels.
	if err := s.Organize.Check(r.Context(), "service", in.Labels); err != nil {
		return err
	}
	id, err := s.Services.CreateService(r.Context(), me.ID, team, in.Name, in.Description)
	if err != nil {
		return err
	}
	if len(in.Labels) > 0 {
		if err := s.Organize.SetLabels(r.Context(), me.ID, "service", id, in.Labels); err != nil {
			return err
		}
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

func (s *server) updateService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Services.UpdateService(r.Context(), me.ID, id, in.Name, in.Description); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) deleteService(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Services.DeleteService(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in serviceInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	key, err := s.Services.CreateKey(r.Context(), me.ID, id, in.Name, in.Kind)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 201, map[string]string{"key": key})
	return nil
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Services.RevokeKey(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// serviceNames lets anyone pick a service, without exposing its keys.
func (s *server) serviceNames(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Services.Services(r.Context())
	if err != nil {
		return err
	}
	out := []map[string]string{}
	for _, v := range list {
		out = append(out, map[string]string{"id": v.ID, "name": v.Name, "teamName": v.TeamName})
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) setServicePolicy(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct{ PolicyID string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.PolicyID != "" && !uuidPattern.MatchString(in.PolicyID) {
		return errInvalid
	}
	if err := s.Services.SetPolicy(r.Context(), me.ID, id, in.PolicyID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
