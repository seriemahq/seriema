package api

import (
	"cmp"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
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

// reportCSV is one line per alert of the period, for a spreadsheet.
func (s *server) reportCSV(w http.ResponseWriter, r *http.Request, me directory.User) error {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days < 1 || days > 90 {
		return errInvalid
	}
	rows, err := s.Alerts.Rows(r.Context(), days, me.Timezone, time.Now())
	if err != nil {
		return err
	}
	zone, err := time.LoadLocation(me.Timezone)
	if err != nil {
		zone = time.UTC
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="seriema-alerts.csv"`)
	out := csv.NewWriter(w)
	_ = out.Write([]string{"id", "service", "team", "title", "priority", "status", "created", "acknowledged",
		"closed", "seconds_to_acknowledge", "seconds_to_close", "escalated"})
	for _, a := range rows {
		at := func(t *time.Time) (string, string) {
			if t == nil {
				return "", ""
			}
			return t.In(zone).Format(time.RFC3339), strconv.Itoa(int(t.Sub(a.Created).Seconds()))
		}
		acked, toAck := at(a.Acked)
		closed, toClose := at(a.Closed)
		_ = out.Write([]string{a.ID, cell(a.Service), cell(cmp.Or(a.Team, "all teams")), cell(a.Title), strconv.Itoa(a.Priority), a.Status,
			a.Created.In(zone).Format(time.RFC3339), acked, closed, toAck, toClose, strconv.FormatBool(a.Escalated)})
	}
	out.Flush()
	return nil // the status line is gone: a write error cannot be answered
}

// cell stops a spreadsheet from running as a formula a title that came from
// outside.
func cell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
