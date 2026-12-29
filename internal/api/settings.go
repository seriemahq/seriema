package api

import (
	"cmp"
	"context"
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/notify"
	"github.com/seriemahq/seriema/internal/settings"
)

func (s *server) getSettings(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	g, err := s.Settings.General(r.Context())
	if err != nil {
		return err
	}
	if g.Language == "" {
		g.Language = s.DefaultLanguage
	}
	writeJSON(w, 200, g)
	return nil
}

func (s *server) saveSettings(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var g settings.General
	if err := decode(w, r, &g); err != nil {
		return err
	}
	if !s.Catalog.Supports(g.Language) {
		return errInvalid
	}
	if err := s.Settings.SaveGeneral(r.Context(), me.ID, g); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) listProviders(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	list, err := s.Settings.Providers(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"providers": list, "canStoreSecrets": s.Settings.CanStoreSecrets()})
	return nil
}

func (s *server) saveProvider(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct {
		Enabled bool
		Config  notify.Config
		Secret  string
		// AppToken is Slack's Socket Mode token; empty keeps the saved one.
		AppToken string
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if r.PathValue("kind") == "slack" && in.AppToken != "" {
		if err := s.Settings.SaveAppToken(r.Context(), me.ID, in.AppToken); err != nil {
			return err
		}
	}
	if err := s.Settings.SaveProvider(r.Context(), me.ID, r.PathValue("kind"), in.Enabled, in.Config, in.Secret); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) testProvider(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct{ To string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	lang, _, err := s.defaults(r.Context())
	if err != nil {
		return err
	}
	sendErr, err := s.Settings.Test(r.Context(), r.PathValue("kind"), in.To,
		notify.Message{Subject: s.Catalog.T(lang, "test.subject"), Text: s.Catalog.T(lang, "test.text")})
	if err != nil {
		return err
	}
	res := map[string]any{"ok": sendErr == nil, "error": ""}
	if sendErr != nil {
		res["error"] = sendErr.Error()
	}
	writeJSON(w, 200, res)
	return nil
}

// defaults are the saved language and time zone, falling back to the environment.
func (s *server) defaults(ctx context.Context) (lang, zone string, err error) {
	g, err := s.Settings.General(ctx)
	if err != nil {
		return "", "", err
	}
	return cmp.Or(g.Language, s.DefaultLanguage), g.Timezone, nil
}
