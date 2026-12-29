package api

import (
	"net/http"

	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) overview(w http.ResponseWriter, r *http.Request, _ directory.User) error {
	steps, err := s.Services.Overview(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"steps": steps})
	return nil
}
