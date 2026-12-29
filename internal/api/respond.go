package api

import (
	"encoding/json"
	"errors"
	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/escalation"
	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/organize"
	"log"
	"net/http"

	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/settings"
)

type apiError struct {
	status int
	code   string
}

func (e apiError) Error() string { return e.code }

var (
	errInvalid        = apiError{400, "invalid_request"}
	errWeakPassword   = apiError{400, "weak_password"}
	errCredentials    = apiError{401, "invalid_credentials"}
	errUnauthorized   = apiError{401, "unauthorized"}
	errForbidden      = apiError{403, "forbidden"}
	errNotFound       = apiError{404, "not_found"}
	errConflict       = apiError{409, "conflict"}
	errNoSecretKey    = apiError{409, "no_secret_key"}
	errPasswordOff    = apiError{403, "password_disabled"}
	errSecretRequired = apiError{400, "secret_required"}
	errHasOpenAlerts  = apiError{409, "has_open_alerts"}
	errLastAdmin      = apiError{409, "last_admin"}
	errTooLarge       = apiError{413, "too_large"}
	errTooMany        = apiError{429, "too_many_requests"}
	errDelivery       = apiError{502, "delivery_failed"}
	errBadCode        = apiError{400, "bad_code"}
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var e apiError
	switch {
	case errors.As(err, &e):
	case errors.Is(err, settings.ErrInvalid):
		e = errInvalid
	case errors.Is(err, settings.ErrNoSecretKey):
		e = errNoSecretKey
	case errors.Is(err, settings.ErrSecretRequired):
		e = errSecretRequired
	case errors.Is(err, catalog.ErrInvalid), errors.Is(err, contact.ErrInvalid),
		errors.Is(err, escalation.ErrInvalid), errors.Is(err, alert.ErrInvalid):
		e = errInvalid
	case errors.Is(err, organize.ErrInvalid):
		e = errInvalid
	case errors.Is(err, organize.ErrMissing):
		e = apiError{400, "label_required"}
	case errors.Is(err, limits.ErrReached):
		e = apiError{409, "limit_reached"}
	case errors.Is(err, contact.ErrBadCode):
		e = errBadCode
	case errors.Is(err, directory.ErrHasOpenAlerts):
		e = errHasOpenAlerts
	case errors.Is(err, directory.ErrNotFound):
		e = errNotFound
	case errors.Is(err, directory.ErrConflict):
		e = errConflict
	case errors.Is(err, directory.ErrLastAdmin):
		e = errLastAdmin
	default:
		log.Printf("internal error: %v", err)
		e = apiError{500, "internal"}
	}
	writeJSON(w, e.status, map[string]any{"error": map[string]string{"code": e.code}})
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		return errInvalid
	}
	return nil
}
