package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ingest"
)

func (s *server) receive(w http.ResponseWriter, r *http.Request) error {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return errUnauthorized
	}
	serviceID, kind, err := s.Services.Authenticate(r.Context(), key)
	if errors.Is(err, directory.ErrNotFound) || (err == nil && kind != r.PathValue("kind")) {
		return errUnauthorized
	}
	if err != nil {
		return err
	}
	if !s.IngestLimiter.Allow(key) {
		return errTooMany
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errTooLarge
	}
	if err != nil {
		return errInvalid
	}
	alerts, err := ingest.Parse(kind, body)
	if err != nil {
		return errInvalid
	}
	if err := s.Alerts.Receive(r.Context(), serviceID, alerts); err != nil {
		return err
	}
	w.WriteHeader(202)
	return nil
}
