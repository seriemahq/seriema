// Package alert keeps the lifecycle of alerts and their timeline.
package alert

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/ingest"
	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/outbox"
)

type Alert struct {
	ID          string            `json:"id"`
	ServiceID   string            `json:"serviceId"`
	ServiceName string            `json:"serviceName"`
	TeamID      string            `json:"teamId"`
	TeamName    string            `json:"teamName"`
	Title       string            `json:"title"`
	Details     string            `json:"details"`
	SourceURL   string            `json:"sourceUrl"`
	Status      string            `json:"status"`
	Priority    int               `json:"priority"`
	Count       int               `json:"count"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	StepsRun    int               `json:"stepsRun"`
	NextStepAt  *time.Time        `json:"nextStepAt"`
	Exhausted   bool              `json:"exhausted"`
	// Notifies is false when nothing says whom to call: no policy, and a team
	// without schedules.
	Notifies         bool       `json:"notifies"`
	NoiseReason      string     `json:"noiseReason"`
	MaintenanceUntil *time.Time `json:"maintenanceUntil"` // only while it lasts
}

type Event struct {
	Kind      string    `json:"kind"`
	ActorName string    `json:"actorName"`
	At        time.Time `json:"at"`
	Note      string    `json:"note,omitempty"` // only for comments
}

var ErrInvalid = errors.New("invalid alert")

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func event(ctx context.Context, tx pgx.Tx, alertID, kind string, actorID any) error {
	_, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind, actor_id) VALUES ($1,$2,$3)", alertID, kind, actorID)
	return err
}

// Receive applies one request from a monitoring tool, all or nothing.
func (s *Store) Receive(ctx context.Context, serviceID string, batch []ingest.Alert) error {
	// A fixed lock order keeps two batches from deadlocking.
	batch = slices.Clone(batch)
	slices.SortStableFunc(batch, func(a, b ingest.Alert) int { return strings.Compare(a.DedupKey, b.DedupKey) })
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, a := range batch {
			if err := receive(ctx, tx, serviceID, a); err != nil {
				return err
			}
		}
		return nil
	}))
}

func receive(ctx context.Context, tx pgx.Tx, serviceID string, a ingest.Alert) error {
	var id string
	if a.Resolved {
		err := tx.QueryRow(ctx, `UPDATE alerts SET status = 'closed', next_step_at = NULL, updated_at = now()
			WHERE service_id = $1 AND dedup_key = $2 AND status <> 'closed' RETURNING id`,
			serviceID, a.DedupKey).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := outbox.Cancel(ctx, tx, id); err != nil {
			return err
		}
		if err := notifyChange(ctx, tx, id, ""); err != nil {
			return err
		}
		return event(ctx, tx, id, "resolved", nil)
	}
	if a.Labels == nil {
		a.Labels = map[string]string{}
	}
	if a.Annotations == nil {
		a.Annotations = map[string]string{}
	}
	var full bool
	if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM alerts WHERE service_id = $1 AND dedup_key = $2 AND status <> 'closed')
		AND (SELECT count(*) FROM alerts WHERE service_id = $1 AND status <> 'closed') >=
		(SELECT coalesce((limits->>'openAlertsPerService')::int, $3) FROM settings)`,
		serviceID, a.DedupKey, limits.Defaults["openAlertsPerService"]).Scan(&full); err != nil {
		return err
	}
	if full {
		return limits.ErrReached
	}
	var created bool
	// xmax is zero only on a row this statement inserted.
	err := tx.QueryRow(ctx, `INSERT INTO alerts
		(service_id, dedup_key, title, details, labels, annotations, source_url, priority, next_step_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8, (SELECT CASE WHEN v.policy_id IS NOT NULL OR EXISTS (SELECT 1 FROM schedules c WHERE c.team_id = v.team_id) THEN now() END
			FROM services v WHERE v.id = $1))
		ON CONFLICT (service_id, dedup_key) WHERE status <> 'closed' DO UPDATE SET
			title = excluded.title, details = excluded.details, labels = excluded.labels,
			annotations = excluded.annotations, source_url = excluded.source_url,
			priority = excluded.priority, count = alerts.count + 1, updated_at = now()
		RETURNING id, (xmax = 0)`,
		serviceID, a.DedupKey, a.Title, a.Details, a.Labels, a.Annotations, a.SourceURL, a.Priority).Scan(&id, &created)
	if err != nil || !created {
		return err
	}
	return event(ctx, tx, id, "opened", nil)
}

const selectAlerts = `SELECT a.id, a.service_id, s.name, s.team_id, t.name, a.title, a.details, a.source_url,
	a.status, a.priority, a.count, a.labels, a.annotations, a.created_at, a.updated_at,
	a.steps_run, a.next_step_at, a.exhausted, (s.policy_id IS NOT NULL OR EXISTS (SELECT 1 FROM schedules c WHERE c.team_id = s.team_id)),
	a.noise_reason, CASE WHEN s.maintenance_until > now() THEN s.maintenance_until END
	FROM alerts a JOIN services s ON s.id = a.service_id JOIN teams t ON t.id = s.team_id`

func scan(row pgx.CollectableRow) (Alert, error) {
	var a Alert
	return a, row.Scan(&a.ID, &a.ServiceID, &a.ServiceName, &a.TeamID, &a.TeamName, &a.Title, &a.Details,
		&a.SourceURL, &a.Status, &a.Priority, &a.Count, &a.Labels, &a.Annotations, &a.CreatedAt, &a.UpdatedAt,
		&a.StepsRun, &a.NextStepAt, &a.Exhausted, &a.Notifies,
		&a.NoiseReason, &a.MaintenanceUntil)
}

// List returns the newest 200. An empty status means not closed.
func (s *Store) List(ctx context.Context, status, serviceID string) ([]Alert, error) {
	rows, err := s.pool.Query(ctx, selectAlerts+`
		WHERE (($1 = '' AND a.status <> 'closed') OR a.status = $1)
		AND ($2 = '' OR a.service_id::text = $2)
		ORDER BY a.created_at DESC LIMIT 200`, status, serviceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *Store) Get(ctx context.Context, id string) (Alert, []Event, error) {
	rows, err := s.pool.Query(ctx, selectAlerts+" WHERE a.id = $1", id)
	if err != nil {
		return Alert{}, nil, err
	}
	a, err := pgx.CollectExactlyOneRow(rows, scan)
	if err != nil {
		return Alert{}, nil, directory.Translate(err)
	}
	rows, err = s.pool.Query(ctx, `SELECT e.kind, coalesce(u.name, ''), e.created_at, e.note
		FROM alert_events e LEFT JOIN users u ON u.id = e.actor_id WHERE e.alert_id = $1 ORDER BY e.id`, id)
	if err != nil {
		return Alert{}, nil, err
	}
	events, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) {
		var e Event
		return e, row.Scan(&e.Kind, &e.ActorName, &e.At, &e.Note)
	})
	return a, events, err
}

// Move acknowledges an open alert or closes one that is not closed.
func (s *Store) Move(ctx context.Context, actorID, id, to string) error {
	from := []string{"open"}
	if to == "closed" {
		from = []string{"open", "acked"}
	}
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE alerts SET status = $2, next_step_at = NULL, updated_at = now() WHERE id = $1 AND status = ANY($3)",
			id, to, from)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrConflict
		}
		if err := outbox.Cancel(ctx, tx, id); err != nil {
			return err
		}
		if err := notifyChange(ctx, tx, id, actorID); err != nil {
			return err
		}
		if err := event(ctx, tx, id, to, actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, to, "alert", id)
	}))
}

// Create opens an alert by hand.
// The links are the playbook and graphs of the alert, kept as annotations.
func (s *Store) Create(ctx context.Context, actorID, serviceID, title, details string, priority int, links map[string]string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 200 || len(details) > 4000 || priority < 1 || priority > 5 {
		return "", ErrInvalid
	}
	annotations := map[string]string{}
	for key, link := range links {
		if link == "" {
			continue
		}
		u, err := url.Parse(link)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(link) > 2000 {
			return "", ErrInvalid
		}
		annotations[key] = link
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO alerts (service_id, dedup_key, title, details, labels, annotations, priority, next_step_at)
			SELECT v.id, 'manual:' || uuidv7(), $2, $3, '{}', $5, $4,
			CASE WHEN v.policy_id IS NOT NULL OR EXISTS (SELECT 1 FROM schedules c WHERE c.team_id = v.team_id) THEN now() END
			FROM services v WHERE v.id = $1 RETURNING id`, serviceID, title, details, priority, annotations).Scan(&id); err != nil {
			return err
		}
		if err := event(ctx, tx, id, "opened", actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "create", "alert", id)
	})
	return id, directory.Translate(err)
}

// Comment adds what someone wrote to the timeline of an alert.
func (s *Store) Comment(ctx context.Context, actorID, id, text string) error {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return ErrInvalid
	}
	_, err := s.pool.Exec(ctx, "INSERT INTO alert_events (alert_id, kind, actor_id, note) VALUES ($1, 'comment', $2, $3)", id, actorID, text)
	return directory.Translate(err)
}

// notifyChange tells, once per destination, the people who were warned and asked for updates.
func notifyChange(ctx context.Context, tx pgx.Tx, alertID, actorID string) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at)
		SELECT DISTINCT n.alert_id, n.user_id, 'change', n.provider, n.address, n.lang, now()
		FROM notifications n JOIN users u ON u.id = n.user_id
		WHERE n.provider <> 'voice' AND n.alert_id = $1 AND n.kind = 'alert' AND n.status = 'sent' AND u.notify_changes
		AND u.id::text <> $2`, alertID, actorID)
	return err
}
