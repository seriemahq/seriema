package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) organized(w http.ResponseWriter, r *http.Request, me directory.User) error {
	out, err := s.Organize.All(r.Context(), me.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) favorite(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		Kind, ID string
		Favorite bool
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !uuidPattern.MatchString(in.ID) {
		return errInvalid
	}
	if err := s.Organize.Favorite(r.Context(), me.ID, in.Kind, in.ID, in.Favorite); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// setLabels is for administrators on services and for team managers elsewhere.
func (s *server) setLabels(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	kind := r.PathValue("kind")
	team, err := s.Organize.Team(r.Context(), kind, id)
	if err != nil {
		return err
	}
	allowed := me.Role == "admin"
	if !allowed && kind != "service" {
		if allowed, err = s.canManage(r, me, team); err != nil {
			return err
		}
	}
	if !allowed {
		return errForbidden
	}
	var in struct{ Labels map[string]string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Organize.SetLabels(r.Context(), me.ID, kind, id, in.Labels); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
