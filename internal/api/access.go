package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/settings"
	"github.com/seriemahq/seriema/internal/sso"
)

const flowCookie = "seriema_sso"

func clientOf(r *http.Request) auth.Client {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return auth.Client{UserAgent: r.UserAgent(), IP: ip}
}

func (s *server) redirectURI(ctx context.Context, kind string) (string, error) {
	g, err := s.Settings.General(ctx)
	if err != nil || g.PublicURL == "" {
		return "", errors.Join(err, errors.New("the public address is not set"))
	}
	return strings.TrimSuffix(g.PublicURL, "/") + "/api/auth/" + kind + "/callback", nil
}

// startSSO sends the browser to the provider.
func (s *server) startSSO(w http.ResponseWriter, r *http.Request) error {
	kind := r.PathValue("kind")
	c, _, err := s.Settings.Login(r.Context(), kind)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	redirect, err := s.redirectURI(r.Context(), kind)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	flow := sso.NewFlow()
	target, err := sso.AuthURL(r.Context(), c, redirect, flow)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	raw, err := json.Marshal(flow)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: base64.RawURLEncoding.EncodeToString(raw), Path: "/api/auth",
		MaxAge: 600, HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, target, http.StatusFound)
	return nil
}

// finishSSO is where the provider sends the browser back.
func (s *server) finishSSO(w http.ResponseWriter, r *http.Request) error {
	ctx, kind := r.Context(), r.PathValue("kind")
	var flow sso.Flow
	if c, err := r.Cookie(flowCookie); err == nil {
		raw, _ := base64.RawURLEncoding.DecodeString(c.Value)
		_ = json.Unmarshal(raw, &flow)
	}
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Path: "/api/auth", MaxAge: -1})
	code := r.URL.Query().Get("code")
	if flow.State == "" || r.URL.Query().Get("state") != flow.State || code == "" {
		return s.ssoFailed(w, r, sso.ErrProvider)
	}
	c, secret, err := s.Settings.Login(ctx, kind)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	redirect, err := s.redirectURI(ctx, kind)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	who, err := sso.Exchange(ctx, c, secret, redirect, code, flow)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	u, err := s.account(ctx, c, who)
	if err != nil {
		return s.ssoFailed(w, r, err)
	}
	if err := s.signIn(w, r, u.ID); err != nil {
		return err
	}
	http.Redirect(w, r, "/", http.StatusFound)
	return nil
}

var errUnknownUser = errors.New("there is no account for this person")

// account finds the person by their provider account, then by e-mail, and
// creates them when the provider is allowed to.
func (s *server) account(ctx context.Context, c settings.LoginConfig, who sso.Identity) (directory.User, error) {
	provider := c.Kind + ":" + c.Issuer
	u, err := s.Store.Linked(ctx, provider, who.Subject)
	if errors.Is(err, directory.ErrNotFound) {
		var id string
		if id, _, _, err = s.Store.Credentials(ctx, who.Email); err == nil {
			u, err = s.Store.User(ctx, id)
		} else if errors.Is(err, directory.ErrNotFound) {
			if !c.NewUsers {
				return u, errUnknownUser
			}
			lang, zone, derr := s.defaults(ctx)
			if derr != nil {
				return u, derr
			}
			name := strings.TrimSpace(who.Name)
			if name == "" {
				name = who.Email
			}
			// No password: this person signs in through the provider.
			u, err = s.Store.Register(ctx, directory.NewUser{Name: name, Email: who.Email, Role: "member",
				Language: lang, Timezone: zone})
		}
		if err == nil {
			err = s.Store.Link(ctx, u.ID, provider, who.Subject)
		}
	}
	if err == nil && !u.Active {
		err = errUnknownUser
	}
	return u, err
}

// ssoFailed goes back to the sign-in screen with a code it can explain; the
// detail stays in the log.
func (s *server) ssoFailed(w http.ResponseWriter, r *http.Request, err error) error {
	log.Printf("sign-in through %s: %v", r.PathValue("kind"), err)
	code := "sso_failed"
	switch {
	case errors.Is(err, errUnknownUser):
		code = "sso_unknown_user"
	case errors.Is(err, sso.ErrNotAllowed):
		code = "sso_not_allowed"
	}
	http.Redirect(w, r, "/?sso_error="+code, http.StatusFound)
	return nil
}

type loginSettings struct {
	Providers     []settings.LoginConfig `json:"providers"`
	PasswordLogin bool                   `json:"passwordLogin"`
}

func (s *server) getLogins(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	providers, err := s.Settings.Logins(r.Context())
	if err != nil {
		return err
	}
	on, err := s.Settings.PasswordLogin(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, loginSettings{providers, on})
	return nil
}

func (s *server) saveLogin(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		settings.LoginConfig
		Secret string `json:"secret"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	in.Kind = r.PathValue("kind")
	if err := s.Settings.SaveLogin(r.Context(), me.ID, in.LoginConfig, strings.TrimSpace(in.Secret)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) setPasswordLogin(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	var in struct{ On bool }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Settings.SetPasswordLogin(r.Context(), in.On); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) listSessions(w http.ResponseWriter, r *http.Request, me directory.User) error {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return errUnauthorized
	}
	list, err := s.Sessions.List(r.Context(), me.ID, c.Value)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) revokeSession(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Sessions.Revoke(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) messages(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Queue.Log(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("status"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}
