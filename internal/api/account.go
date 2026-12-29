package api

import (
	"cmp"
	"context"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/directory"
)

const minPassword = 10

// decoyHash is verified when no account matches, so that response time does
// not reveal which e-mails are registered.
var decoyHash = sync.OnceValue(func() string {
	h, err := auth.HashPassword("decoy")
	if err != nil {
		panic(err) // the system random source failed
	}
	return h
})

type userInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
}

func (s *server) validProfile(name, language, timezone *string) error {
	if name != nil && strings.TrimSpace(*name) == "" {
		return errInvalid
	}
	if language != nil && !s.Catalog.Supports(*language) {
		return errInvalid
	}
	if timezone != nil {
		if _, err := time.LoadLocation(*timezone); err != nil || *timezone == "" || *timezone == "Local" {
			return errInvalid
		}
	}
	return nil
}

func hashNew(password string) (string, error) {
	if len(password) < minPassword {
		return "", errWeakPassword
	}
	return auth.HashPassword(password)
}

func (s *server) newUser(ctx context.Context, in userInput) (directory.NewUser, error) {
	lang, zone, err := s.defaults(ctx)
	if err != nil {
		return directory.NewUser{}, err
	}
	in.Language = cmp.Or(in.Language, lang)
	in.Timezone = cmp.Or(in.Timezone, zone)
	if err := s.validProfile(&in.Name, &in.Language, &in.Timezone); err != nil {
		return directory.NewUser{}, err
	}
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email {
		return directory.NewUser{}, errInvalid
	}
	hash, err := hashNew(in.Password)
	return directory.NewUser{Name: strings.TrimSpace(in.Name), Email: in.Email, PasswordHash: hash,
		Role: in.Role, Language: in.Language, Timezone: in.Timezone}, err
}

func (s *server) status(w http.ResponseWriter, r *http.Request) error {
	n, err := s.Store.CountUsers(r.Context())
	if err != nil {
		return err
	}
	lang, _, err := s.defaults(r.Context())
	if err != nil {
		return err
	}
	passwords, err := s.Settings.PasswordLogin(r.Context())
	if err != nil {
		return err
	}
	providers, err := s.Settings.Logins(r.Context())
	if err != nil {
		return err
	}
	// Only what the sign-in screen needs: this answer is public.
	ways := []map[string]string{}
	for _, p := range providers {
		if p.Enabled {
			ways = append(ways, map[string]string{"kind": p.Kind, "name": p.Name})
		}
	}
	writeJSON(w, 200, map[string]any{"needsSetup": n == 0, "defaultLanguage": lang, "passwordLogin": passwords,
		"sso": ways, "version": s.Version})
	return nil
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	n, err := s.newUser(r.Context(), in)
	if err != nil {
		return err
	}
	u, err := s.Store.CreateFirstAdmin(r.Context(), n)
	if err != nil {
		return err
	}
	if err := s.signIn(w, r, u.ID); err != nil {
		return err
	}
	writeJSON(w, 201, u)
	return nil
}

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if !s.Limiter.Allow(ip + "|" + strings.ToLower(in.Email)) {
		return errTooMany
	}
	if on, err := s.Settings.PasswordLogin(r.Context()); err != nil {
		return err
	} else if !on {
		return errPasswordOff
	}
	id, hash, active, err := s.Store.Credentials(r.Context(), in.Email)
	if err != nil && err != directory.ErrNotFound {
		return err
	}
	if err != nil {
		hash = decoyHash()
	}
	if ok := auth.VerifyPassword(hash, in.Password); !ok || err != nil || !active {
		return errCredentials
	}
	if err := s.signIn(w, r, id); err != nil {
		return err
	}
	u, err := s.Store.User(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, u)
	return nil
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.Sessions.Delete(r.Context(), c.Value); err != nil {
			return err
		}
	}
	s.setCookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (s *server) me(w http.ResponseWriter, _ *http.Request, me directory.User) error {
	writeJSON(w, 200, me)
	return nil
}

func (s *server) updateMe(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		Name, Language, Timezone *string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.validProfile(in.Name, in.Language, in.Timezone); err != nil {
		return err
	}
	u, err := s.Store.UpdateUser(r.Context(), me.ID, me.ID,
		directory.UserPatch{Name: in.Name, Language: in.Language, Timezone: in.Timezone})
	if err != nil {
		return err
	}
	writeJSON(w, 200, u)
	return nil
}

func (s *server) changePassword(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct{ Current, New string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	old, err := s.Store.PasswordHash(r.Context(), me.ID)
	if err != nil {
		return err
	}
	if !auth.VerifyPassword(old, in.Current) {
		return errCredentials
	}
	hash, err := hashNew(in.New)
	if err != nil {
		return err
	}
	if err := s.Store.SetPassword(r.Context(), me.ID, me.ID, hash); err != nil {
		return err
	}
	// Sign out every other session, then keep this one alive.
	if err := s.Sessions.DeleteByUser(r.Context(), me.ID); err != nil {
		return err
	}
	if err := s.signIn(w, r, me.ID); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
