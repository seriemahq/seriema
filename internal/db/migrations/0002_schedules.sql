CREATE TABLE schedules (
    id       uuid PRIMARY KEY DEFAULT uuidv7(),
    team_id  uuid NOT NULL REFERENCES teams ON DELETE CASCADE,
    name     text NOT NULL,
    timezone text NOT NULL,
    layers   jsonb NOT NULL
);
CREATE UNIQUE INDEX schedules_name_key ON schedules (team_id, lower(name));

CREATE TABLE overrides (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    schedule_id      uuid NOT NULL REFERENCES schedules ON DELETE CASCADE,
    kind             text NOT NULL CHECK (kind IN ('add', 'remove', 'replace')),
    user_id          uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    replaced_user_id uuid REFERENCES users ON DELETE CASCADE,
    starts_at        timestamptz NOT NULL,
    ends_at          timestamptz NOT NULL CHECK (ends_at > starts_at),
    created_by       uuid REFERENCES users ON DELETE SET NULL
);
CREATE INDEX overrides_schedule_idx ON overrides (schedule_id, ends_at);

ALTER TABLE users ADD COLUMN ical_token_hash bytea UNIQUE;
