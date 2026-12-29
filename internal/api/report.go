package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/seriemahq/seriema/internal/directory"
)

func (s *server) report(w http.ResponseWriter, r *http.Request, me directory.User) error {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days < 1 || days > 90 {
		return errInvalid
	}
	report, err := s.Alerts.Report(r.Context(), days, me.Timezone, time.Now())
	if err != nil {
		return err
	}
	writeJSON(w, 200, report)
	return nil
}
