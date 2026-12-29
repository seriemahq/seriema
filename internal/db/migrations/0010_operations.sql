ALTER TABLE services ADD COLUMN maintenance_until timestamptz;

-- A signal that must keep arriving; its silence opens an alert.
CREATE TABLE heartbeats (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    service_id      uuid NOT NULL REFERENCES services ON DELETE CASCADE,
    name            text NOT NULL,
    timeout_minutes integer NOT NULL CHECK (timeout_minutes BETWEEN 1 AND 10080),
    hash            bytea NOT NULL UNIQUE,
    last4           text NOT NULL,
    last_ping_at    timestamptz,
    down            boolean NOT NULL DEFAULT false
);

ALTER TABLE alerts ADD COLUMN noise_reason text NOT NULL DEFAULT ''
    CHECK (noise_reason IN ('', 'false_positive', 'not_actionable', 'duplicate', 'test'));

-- Zero means never.
ALTER TABLE settings ADD COLUMN auto_close_days integer NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN cleanup_days integer NOT NULL DEFAULT 0;

ALTER TABLE alert_events DROP CONSTRAINT alert_events_kind_check;
ALTER TABLE alert_events ADD CONSTRAINT alert_events_kind_check
    CHECK (kind IN ('opened', 'acked', 'closed', 'resolved', 'escalated', 'skipped', 'exhausted', 'comment', 'expired'));
