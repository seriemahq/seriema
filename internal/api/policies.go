package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/escalation"
)

func (s *server) listPolicies(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	list, err := s.Policies.Policies(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) createPolicy(w http.ResponseWriter, r *http.Request, me directory.User) error {
	teamID, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var p escalation.Policy
	if err := decode(w, r, &p); err != nil {
		return err
	}
	p.ID, p.TeamID = "", teamID
	id, err := s.Policies.Save(r.Context(), me.ID, p)
	if err != nil {
		return err
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

// managedPolicy loads the policy in the path for someone who manages its team.
func (s *server) managedPolicy(r *http.Request, me directory.User) (escalation.Policy, error) {
	id, err := pathID(r, "id")
	if err != nil {
		return escalation.Policy{}, err
	}
	p, err := s.Policies.Policy(r.Context(), id)
	if err != nil {
		return p, err
	}
	ok, err := s.canManage(r, me, p.TeamID)
	if err == nil && !ok {
		err = errForbidden
	}
	return p, err
}

func (s *server) updatePolicy(w http.ResponseWriter, r *http.Request, me directory.User) error {
	old, err := s.managedPolicy(r, me)
	if err != nil {
		return err
	}
	var p escalation.Policy
	if err := decode(w, r, &p); err != nil {
		return err
	}
	p.ID, p.TeamID = old.ID, old.TeamID
	if _, err := s.Policies.Save(r.Context(), me.ID, p); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) deletePolicy(w http.ResponseWriter, r *http.Request, me directory.User) error {
	p, err := s.managedPolicy(r, me)
	if err != nil {
		return err
	}
	if err := s.Policies.Delete(r.Context(), me.ID, p.ID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// channels lists the providers that a step can post to.
func (s *server) channels(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Settings.Providers(r.Context())
	if err != nil {
		return err
	}
	out := []string{}
	for _, p := range list {
		if p.Enabled {
			out = append(out, p.Kind)
		}
	}
	writeJSON(w, 200, out)
	return nil
}
