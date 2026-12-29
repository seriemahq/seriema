ALTER TABLE alert_events ADD COLUMN note text NOT NULL DEFAULT '';
ALTER TABLE alert_events DROP CONSTRAINT alert_events_kind_check;
ALTER TABLE alert_events ADD CONSTRAINT alert_events_kind_check
    CHECK (kind IN ('opened', 'acked', 'closed', 'resolved', 'escalated', 'skipped', 'exhausted', 'comment'));
