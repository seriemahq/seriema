package alert

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type DayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type ServiceCount struct {
	Name  string `json:"name"`
	Team  string `json:"team"`
	Count int    `json:"count"`
	Open  int    `json:"open"`
	// Averages in seconds, nil when there is nothing to average.
	AckSeconds   *float64 `json:"ackSeconds"`
	CloseSeconds *float64 `json:"closeSeconds"`
	Escalated    int      `json:"escalated"`
}

// Report counts alerts. Open and Acked are how things stand now; the rest is
// about the alerts raised in the period.
type Report struct {
	Open    int `json:"open"`
	Acked   int `json:"acked"`
	Created int `json:"created"`
	// AckSeconds is the average time to the first acknowledgement, or nil when
	// no alert of the period was acknowledged.
	AckSeconds *float64 `json:"ackSeconds"`
	// CloseSeconds is the average time until closed or resolved.
	CloseSeconds *float64 `json:"closeSeconds"`
	// Escalated counts the alerts that went past their first step.
	Escalated int            `json:"escalated"`
	Days      []DayCount     `json:"days"`
	Services  []ServiceCount `json:"services"`
}

// timed is every alert raised since $1 with when it was first acknowledged and
// closed, and whether it went past the first step.
const timed = `WITH t AS (SELECT a.*,
		(SELECT min(e.created_at) FROM alert_events e WHERE e.alert_id = a.id AND e.kind = 'acked') AS acked,
		(SELECT min(e.created_at) FROM alert_events e WHERE e.alert_id = a.id AND e.kind IN ('closed', 'resolved', 'expired')) AS closed,
		a.steps_run > 1 OR EXISTS (SELECT 1 FROM alert_events e WHERE e.alert_id = a.id AND e.kind = 'escalated') AS escalated
	FROM alerts a WHERE a.created_at >= $1) `

// Row is one alert in the export.
type Row struct {
	ID, Service, Team, Title, Status string
	Priority                         int
	Created                          time.Time
	Acked, Closed                    *time.Time
	Escalated                        bool
}

// Rows returns the alerts of the same period as Report, oldest first.
func (s *Store) Rows(ctx context.Context, days int, tz string, now time.Time) ([]Row, error) {
	since, err := s.since(ctx, days, tz, now)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, timed+`SELECT t.id, v.name, coalesce(m.name, ''), t.title, t.status, t.priority, t.created_at,
			t.acked, t.closed, t.escalated
		FROM t JOIN services v ON v.id = t.service_id LEFT JOIN teams m ON m.id = v.team_id
		ORDER BY t.created_at LIMIT 50000`, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Row])
}

// since is midnight, days-1 days ago, in the time zone.
func (s *Store) since(ctx context.Context, days int, tz string, now time.Time) (since time.Time, err error) {
	err = s.pool.QueryRow(ctx, `SELECT (date_trunc('day', $1::timestamptz AT TIME ZONE $2) - make_interval(days => $3)) AT TIME ZONE $2`,
		now, tz, days-1).Scan(&since)
	return since, err
}

// Report covers the last days calendar days, today included, as they fall in
// the time zone tz.
func (s *Store) Report(ctx context.Context, days int, tz string, now time.Time) (Report, error) {
	var r Report
	since, err := s.since(ctx, days, tz, now)
	if err != nil {
		return r, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'open'), count(*) FILTER (WHERE status = 'acked'),
		count(*) FILTER (WHERE created_at >= $1) FROM alerts`, since).Scan(&r.Open, &r.Acked, &r.Created); err != nil {
		return r, err
	}
	if err := s.pool.QueryRow(ctx, timed+`SELECT extract(epoch FROM avg(acked - created_at))::float8,
			extract(epoch FROM avg(closed - created_at))::float8, count(*) FILTER (WHERE escalated)
		FROM t`, since).Scan(&r.AckSeconds, &r.CloseSeconds, &r.Escalated); err != nil {
		return r, err
	}
	rows, err := s.pool.Query(ctx, `SELECT to_char(d, 'YYYY-MM-DD'), count(a.id)
		FROM generate_series($1::timestamptz AT TIME ZONE $2, $3::timestamptz AT TIME ZONE $2, interval '1 day') d
		LEFT JOIN alerts a ON date_trunc('day', a.created_at AT TIME ZONE $2) = d
		GROUP BY d ORDER BY d`, since, tz, now)
	if err != nil {
		return r, err
	}
	if r.Days, err = pgx.CollectRows(rows, pgx.RowToStructByPos[DayCount]); err != nil {
		return r, err
	}
	rows, err = s.pool.Query(ctx, timed+`SELECT v.name, coalesce(m.name, ''), count(*), count(*) FILTER (WHERE t.status = 'open'),
			extract(epoch FROM avg(t.acked - t.created_at))::float8,
			extract(epoch FROM avg(t.closed - t.created_at))::float8, count(*) FILTER (WHERE t.escalated)
		FROM t JOIN services v ON v.id = t.service_id LEFT JOIN teams m ON m.id = v.team_id
		GROUP BY v.id, m.id ORDER BY 3 DESC, 1 LIMIT 10`, since)
	if err != nil {
		return r, err
	}
	r.Services, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ServiceCount])
	return r, err
}
