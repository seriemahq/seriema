package api

import (
	"net/http"
	"strconv"

	"github.com/seriemahq/seriema/internal/directory"
)

func adminOnly(h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, me directory.User) error {
		if me.Role != "admin" {
			return errForbidden
		}
		return h(w, r, me)
	}
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

func validRole(role string) bool { return role == "admin" || role == "member" }

func (s *server) listUsers(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	users, err := s.Store.Users(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, users)
	return nil
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validRole(in.Role) {
		return errInvalid
	}
	n, err := s.newUser(in)
	if err != nil {
		return err
	}
	u, err := s.Store.CreateUser(r.Context(), me.ID, n)
	if err != nil {
		return err
	}
	writeJSON(w, 201, u)
	return nil
}

func (s *server) updateUser(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Name, Role, Language, Timezone, Password *string
		Active                                   *bool
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.validProfile(in.Name, in.Language, in.Timezone); err != nil {
		return err
	}
	if in.Role != nil && !validRole(*in.Role) {
		return errInvalid
	}
	var hash string
	if in.Password != nil {
		if hash, err = hashNew(*in.Password); err != nil {
			return err
		}
	}
	u, err := s.Store.UpdateUser(r.Context(), me.ID, id, directory.UserPatch{Name: in.Name, Role: in.Role,
		Language: in.Language, Timezone: in.Timezone, Active: in.Active})
	if err != nil {
		return err
	}
	if hash != "" {
		if err := s.Store.SetPassword(r.Context(), me.ID, id, hash); err != nil {
			return err
		}
	}
	if hash != "" || !u.Active {
		if err := s.Sessions.DeleteByUser(r.Context(), id); err != nil {
			return err
		}
	}
	writeJSON(w, 200, u)
	return nil
}
