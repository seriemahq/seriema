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
}

// Report counts alerts. Open and Acked are how things stand now; the rest is
// about the alerts raised in the period.
type Report struct {
	Open    int `json:"open"`
	Acked   int `json:"acked"`
	Created int `json:"created"`
	// AckSeconds is the average time to the first acknowledgement, or nil when
	// no alert of the period was acknowledged.
	AckSeconds *float64       `json:"ackSeconds"`
	Days       []DayCount     `json:"days"`
	Services   []ServiceCount `json:"services"`
}

// Report covers the last days calendar days, today included, as they fall in
// the time zone tz.
func (s *Store) Report(ctx context.Context, days int, tz string, now time.Time) (Report, error) {
	var r Report
	var since time.Time
	// The period starts at midnight, days-1 days ago.
	if err := s.pool.QueryRow(ctx, `SELECT (date_trunc('day', $1::timestamptz AT TIME ZONE $2) - make_interval(days => $3)) AT TIME ZONE $2`,
		now, tz, days-1).Scan(&since); err != nil {
		return r, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'open'), count(*) FILTER (WHERE status = 'acked'),
		count(*) FILTER (WHERE created_at >= $1) FROM alerts`, since).Scan(&r.Open, &r.Acked, &r.Created); err != nil {
		return r, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT extract(epoch FROM avg(acked - created_at))::float8 FROM (
			SELECT a.created_at, min(e.created_at) AS acked FROM alerts a
			JOIN alert_events e ON e.alert_id = a.id AND e.kind = 'acked'
			WHERE a.created_at >= $1 GROUP BY a.id) x`, since).Scan(&r.AckSeconds); err != nil {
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
	rows, err = s.pool.Query(ctx, `SELECT v.name, t.name, count(*), count(*) FILTER (WHERE a.status = 'open')
		FROM alerts a JOIN services v ON v.id = a.service_id JOIN teams t ON t.id = v.team_id
		WHERE a.created_at >= $1 GROUP BY v.id, t.id ORDER BY 3 DESC, 1 LIMIT 10`, since)
	if err != nil {
		return r, err
	}
	r.Services, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ServiceCount])
	return r, err
}
