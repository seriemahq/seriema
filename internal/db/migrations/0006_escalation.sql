CREATE TABLE escalation_policies (
    id      uuid PRIMARY KEY DEFAULT uuidv7(),
    team_id uuid NOT NULL REFERENCES teams ON DELETE CASCADE,
    name    text NOT NULL,
    repeat  smallint NOT NULL DEFAULT 0 CHECK (repeat BETWEEN 0 AND 9),
    steps   jsonb NOT NULL
);
CREATE UNIQUE INDEX escalation_policies_name_key ON escalation_policies (team_id, lower(name));

-- NO ACTION (not RESTRICT): deleting a team removes services and policies in one statement.
ALTER TABLE services ADD COLUMN policy_id uuid REFERENCES escalation_policies;

CREATE TABLE contact_methods (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('email', 'telegram', 'slack')),
    address         text NOT NULL,
    verified_at     timestamptz,
    code_hash       bytea,
    code_expires_at timestamptz,
    attempts        smallint NOT NULL DEFAULT 0,
    UNIQUE (user_id, kind, address)
);

CREATE TABLE notification_rules (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id       uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    contact_id    uuid NOT NULL REFERENCES contact_methods ON DELETE CASCADE,
    delay_minutes integer NOT NULL CHECK (delay_minutes BETWEEN 0 AND 1440),
    UNIQUE (contact_id, delay_minutes)
);

ALTER TABLE users ADD COLUMN notify_changes boolean NOT NULL DEFAULT false;
ALTER TABLE settings ADD COLUMN email_provider text NOT NULL DEFAULT ''
    CHECK (email_provider IN ('', 'smtp', 'resend'));

ALTER TABLE alerts ADD COLUMN steps_run integer NOT NULL DEFAULT 0;
ALTER TABLE alerts ADD COLUMN next_step_at timestamptz;
ALTER TABLE alerts ADD COLUMN exhausted boolean NOT NULL DEFAULT false;
CREATE INDEX alerts_next_step_idx ON alerts (next_step_at) WHERE status = 'open';

ALTER TABLE alert_events DROP CONSTRAINT alert_events_kind_check;
ALTER TABLE alert_events ADD CONSTRAINT alert_events_kind_check
    CHECK (kind IN ('opened', 'acked', 'closed', 'resolved', 'escalated', 'skipped', 'exhausted'));

CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    alert_id   uuid REFERENCES alerts ON DELETE CASCADE,
    user_id    uuid REFERENCES users ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('alert', 'change')),
    provider   text NOT NULL,
    address    text NOT NULL DEFAULT '',
    lang       text NOT NULL,
    run_at     timestamptz NOT NULL,
    attempts   smallint NOT NULL DEFAULT 0,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'canceled')),
    last_error text NOT NULL DEFAULT '',
    sent_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_due_idx ON notifications (run_at) WHERE status = 'pending';
CREATE INDEX notifications_alert_idx ON notifications (alert_id, id);
