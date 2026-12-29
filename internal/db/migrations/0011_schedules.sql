-- Layers gain a stable id, so that a policy can point at one rotation.
UPDATE schedules SET layers = (
    SELECT coalesce(jsonb_agg(l || jsonb_build_object('id', replace(uuidv7()::text, '-', '')) ORDER BY n), '[]')
    FROM jsonb_array_elements(layers) WITH ORDINALITY x(l, n));

-- A period during which explicit shifts take the place of the layers.
CREATE TABLE temporaries (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    schedule_id uuid NOT NULL REFERENCES schedules ON DELETE CASCADE,
    starts_at   timestamptz NOT NULL,
    ends_at     timestamptz NOT NULL CHECK (ends_at > starts_at),
    shifts      jsonb NOT NULL
);
CREATE INDEX temporaries_idx ON temporaries (schedule_id, ends_at);

-- One calendar address per person and schedule.
CREATE TABLE calendar_subscriptions (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id        uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    schedule_id    uuid NOT NULL REFERENCES schedules ON DELETE CASCADE,
    name           text NOT NULL,
    hash           bytea NOT NULL UNIQUE,
    reminders      integer[] NOT NULL DEFAULT '{}',
    full_schedule  boolean NOT NULL DEFAULT false,
    last_access_at timestamptz
);

-- Telling a channel who is on call: at a time of day, or at every change.
CREATE TABLE oncall_notices (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    schedule_id uuid NOT NULL REFERENCES schedules ON DELETE CASCADE,
    provider    text NOT NULL,
    address     text NOT NULL DEFAULT '',
    at_time     text NOT NULL DEFAULT '',
    days        smallint[] NOT NULL DEFAULT '{}',
    last_users  text,
    last_day    date
);

ALTER TABLE schedules ADD COLUMN slack_group text NOT NULL DEFAULT '';
ALTER TABLE schedules ADD COLUMN slack_members text NOT NULL DEFAULT '';

ALTER TABLE notifications ADD COLUMN body text NOT NULL DEFAULT '';
ALTER TABLE notifications DROP CONSTRAINT notifications_kind_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('alert', 'change', 'oncall'));
