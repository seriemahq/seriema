package escalation

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/outbox"
)

// Tick runs the next step of one due alert and reports whether it found one.
func (s *Store) Tick(ctx context.Context, now time.Time, lang string) (bool, error) {
	found := false
	var alertID string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var policyID *string
		var run int
		err := tx.QueryRow(ctx, `SELECT a.id, v.policy_id, a.steps_run FROM alerts a JOIN services v ON v.id = a.service_id
			WHERE a.status = 'open' AND a.next_step_at <= $1
			AND (v.maintenance_until IS NULL OR v.maintenance_until <= $1)
			ORDER BY a.next_step_at FOR UPDATE OF a SKIP LOCKED LIMIT 1`, now).Scan(&alertID, &policyID, &run)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		var repeat int
		var steps []Step
		if policyID != nil {
			if err := tx.QueryRow(ctx, "SELECT repeat, steps FROM escalation_policies WHERE id = $1", *policyID).
				Scan(&repeat, &steps); err != nil {
				return err
			}
		} else if steps, err = onCallStep(ctx, tx, alertID); err != nil {
			return err
		}
		index, ok := At(len(steps), repeat, run)
		if !ok {
			if _, err := tx.Exec(ctx, "UPDATE alerts SET next_step_at = NULL, exhausted = $2 WHERE id = $1", alertID, len(steps) > 0); err != nil {
				return err
			}
			if len(steps) == 0 {
				return nil
			}
			return event(ctx, tx, alertID, "exhausted")
		}
		reached, err := s.send(ctx, tx, alertID, steps[index], now, lang)
		if err != nil {
			return err
		}
		next := now.Add(time.Duration(steps[index].WaitMinutes) * time.Minute)
		if reached == 0 {
			next = now // nobody there: move on at once
			if err := event(ctx, tx, alertID, "skipped"); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE alerts SET steps_run = $2, next_step_at = $3 WHERE id = $1", alertID, run+1, next)
		return err
	})
	if err != nil && alertID != "" {
		// Put it aside for a minute, or it would be picked first forever and
		// hold back every other alert.
		if _, delay := s.pool.Exec(ctx, "UPDATE alerts SET next_step_at = $2 WHERE id = $1", alertID, now.Add(time.Minute)); delay != nil {
			err = errors.Join(err, delay)
		}
	}
	return found, err
}

// onCallStep is what a service without a policy does: tell, once, whoever is on
// call in every schedule of its team, or of every team when it is shared.
func onCallStep(ctx context.Context, tx pgx.Tx, alertID string) ([]Step, error) {
	rows, err := tx.Query(ctx, `SELECT c.id FROM alerts a JOIN services v ON v.id = a.service_id
		JOIN schedules c ON v.team_id IS NULL OR c.team_id = v.team_id WHERE a.id = $1 ORDER BY c.id`, alertID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	step := Step{WaitMinutes: 5}
	for _, id := range ids {
		step.Targets = append(step.Targets, Target{Kind: "schedule", ID: id})
	}
	return []Step{step}, nil
}

func (s *Store) send(ctx context.Context, tx pgx.Tx, alertID string, step Step, now time.Time, lang string) (int, error) {
	reached := 0
	seen := map[string]bool{}
	for _, t := range step.Targets {
		var users []string
		switch t.Kind {
		case "user":
			users = []string{t.ID}
		case "schedule", "rotation":
			var err error
			if users, err = s.oncall.OnCall(ctx, t.ID, now); err != nil {
				return 0, err
			}
		case "channel":
			reached++
			if err := s.queue.Enqueue(ctx, tx, outbox.Item{AlertID: alertID, Kind: "alert",
				Provider: t.Provider, Address: t.Address, Lang: lang, RunAt: now}); err != nil {
				return 0, err
			}
		}
		for _, id := range users {
			if seen[id] {
				continue
			}
			seen[id] = true
			userLang, plan, err := s.contacts.Plan(ctx, tx, id)
			if err != nil {
				return 0, err
			}
			if len(plan) > 0 {
				reached++
			}
			for _, d := range plan {
				if err := s.queue.Enqueue(ctx, tx, outbox.Item{AlertID: alertID, UserID: id, Kind: "alert",
					Provider: d.Provider, Address: d.Address, Lang: userLang,
					RunAt: now.Add(time.Duration(d.DelayMinutes) * time.Minute)}); err != nil {
					return 0, err
				}
			}
		}
	}
	return reached, nil
}

func event(ctx context.Context, tx pgx.Tx, alertID, kind string) error {
	_, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind) VALUES ($1,$2)", alertID, kind)
	return err
}

// EscalateNow brings the next step forward.
func (s *Store) EscalateNow(ctx context.Context, actorID, alertID string) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE alerts SET next_step_at = now() WHERE id = $1 AND status = 'open' AND next_step_at IS NOT NULL", alertID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return directory.ErrConflict
		}
		if _, err := tx.Exec(ctx, "INSERT INTO alert_events (alert_id, kind, actor_id) VALUES ($1,'escalated',$2)", alertID, actorID); err != nil {
			return err
		}
		return directory.Audit(ctx, tx, actorID, "escalate", "alert", alertID)
	}))
}
