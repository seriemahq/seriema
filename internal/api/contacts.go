package api

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) getNotifications(w http.ResponseWriter, r *http.Request, me directory.User) error {
	out, err := s.Contacts.Get(r.Context(), me.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, out)
	return nil
}

func (s *server) saveNotifications(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in contact.Settings
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Contacts.SaveRules(r.Context(), me.ID, in.Rules, in.NotifyChanges); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) sendCode(r *http.Request, me directory.User, kind, address, code string) error {
	if !s.CodeLimiter.Allow(me.ID) {
		return errTooMany
	}
	if err := s.Dispatch.SendCode(r.Context(), kind, address, code, me.Language); err != nil {
		log.Printf("verification code: %v", err)
		return errDelivery
	}
	return nil
}

func (s *server) addContact(w http.ResponseWriter, r *http.Request, me directory.User) error {
	var in struct{ Kind, Address string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	id, code, err := s.Contacts.Add(r.Context(), me.ID, in.Kind, in.Address)
	if err != nil {
		return err
	}
	if err := s.sendCode(r, me, in.Kind, strings.TrimSpace(in.Address), code); err != nil {
		return err
	}
	writeJSON(w, 201, map[string]string{"id": id})
	return nil
}

func (s *server) resendCode(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	m, code, err := s.Contacts.NewCode(r.Context(), me.ID, id)
	if err != nil {
		return err
	}
	if err := s.sendCode(r, me, m.Kind, m.Address, code); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) verifyContact(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct{ Code string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := s.Contacts.Verify(r.Context(), me.ID, id, in.Code, time.Now()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *server) deleteContact(w http.ResponseWriter, r *http.Request, me directory.User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Contacts.Delete(r.Context(), me.ID, id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
