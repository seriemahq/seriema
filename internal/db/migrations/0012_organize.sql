ALTER TABLE services ADD COLUMN labels jsonb NOT NULL DEFAULT '{}';
ALTER TABLE schedules ADD COLUMN labels jsonb NOT NULL DEFAULT '{}';
ALTER TABLE escalation_policies ADD COLUMN labels jsonb NOT NULL DEFAULT '{}';

CREATE TABLE favorites (
    user_id   uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    kind      text NOT NULL CHECK (kind IN ('team', 'service', 'schedule', 'policy')),
    target_id uuid NOT NULL,
    PRIMARY KEY (user_id, kind, target_id)
);

-- Label keys, separated by commas, that every service has to carry.
ALTER TABLE settings ADD COLUMN required_labels text NOT NULL DEFAULT '';
-- Only the limits changed from their defaults are stored.
ALTER TABLE settings ADD COLUMN limits jsonb NOT NULL DEFAULT '{}';
