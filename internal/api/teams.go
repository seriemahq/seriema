package api

import (
	"net/http"
	"strings"

	"github.com/seriemahq/seriema/internal/directory"
)

type teamInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func readTeam(w http.ResponseWriter, r *http.Request) (teamInput, error) {
	var in teamInput
	if err := decode(w, r, &in); err != nil {
		return in, err
	}
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" {
		return in, errInvalid
	}
	return in, nil
}

func (s *server) canManage(r *http.Request, me directory.User, teamID string) (bool, error) {
	if me.Role == "admin" {
		return true, nil
	}
	return s.Store.IsManager(r.Context(), teamID, me.ID)
}

// managing allows admins and the managers of the team in the path.
func (s *server) managing(h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		ok, err := s.canManage(r, me, id)
		if err != nil {
			return err
		}
		if !ok {
			return errForbidden
		}
		return h(w, r, me)
	}
}

func (s *server) listTeams(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	teams, err := s.Store.Teams(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, teams)
	return nil
}

func (s *server) createTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	in, err := readTeam(w, r)
	if err != nil {
		return err
	}
	t, err := s.Store.CreateTeam(r.Context(), me.ID, in.Name, in.Description)
	if err != nil {
		return err
	}
	writeJSON(w, 201, t)
	return nil
}

func (s *server) getTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	team, err := s.Store.Team(r.Context(), id)
	if err != nil {
		return err
	}
	members, err := s.Store.Members(r.Context(), id)
	if err != nil {
		return err
	}
	manage, err := s.canManage(r, me, id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"team": team, "members": members, "canManage": manage})
	return nil
}

func (s *server) updateTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	in, err := readTeam(w, r)
	if err != nil {
		return err
	}
	t, err := s.Store.UpdateTeam(r.Context(), me.ID, id, in.Name, in.Description)
	if err != nil {
		return err
	}
	writeJSON(w, 200, t)
	return nil
}

func (s *server) deleteTeam(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Store.DeleteTeam(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) memberPath(r *http.Request) (team, user string, err error) {
	if team, err = pathID(r, "id"); err != nil {
		return
	}
	user, err = pathID(r, "userId")
	return
}

func validTeamRole(role string) bool { return role == "manager" || role == "member" }

func (s *server) addMembers(w http.ResponseWriter, r *http.Request, me directory.User) error {
	team, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Members   []directory.Member
		Rotations []directory.Rotation
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if len(in.Members) == 0 || len(in.Members) > 500 || len(in.Rotations) > 100 {
		return errInvalid
	}
	for _, m := range in.Members {
		if !uuidPattern.MatchString(m.UserID) || !validTeamRole(m.Role) {
			return errInvalid
		}
	}
	for _, rotation := range in.Rotations {
		if !uuidPattern.MatchString(rotation.ScheduleID) {
			return errInvalid
		}
	}
	if err := s.Store.SetMembers(r.Context(), me.ID, team, in.Members, in.Rotations); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) setMember(w http.ResponseWriter, r *http.Request, me directory.User) error {
	team, user, err := s.memberPath(r)
	if err != nil {
		return err
	}
	var in struct{ Role string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validTeamRole(in.Role) {
		return errInvalid
	}
	if err := s.Store.SetMember(r.Context(), me.ID, team, user, in.Role); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) removeMember(w http.ResponseWriter, r *http.Request, me directory.User) error {
	team, user, err := s.memberPath(r)
	if err != nil {
		return err
	}
	if err := s.Store.RemoveMember(r.Context(), me.ID, team, user); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
