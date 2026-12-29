CREATE TABLE schedules (
    id       bigserial PRIMARY KEY,
    team_id  bigint NOT NULL REFERENCES teams ON DELETE CASCADE,
    name     text NOT NULL,
    timezone text NOT NULL,
    layers   jsonb NOT NULL
);
CREATE UNIQUE INDEX schedules_name_key ON schedules (team_id, lower(name));

CREATE TABLE overrides (
    id               bigserial PRIMARY KEY,
    schedule_id      bigint NOT NULL REFERENCES schedules ON DELETE CASCADE,
    kind             text NOT NULL CHECK (kind IN ('add', 'remove', 'replace')),
    user_id          bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    replaced_user_id bigint REFERENCES users ON DELETE CASCADE,
    starts_at        timestamptz NOT NULL,
    ends_at          timestamptz NOT NULL CHECK (ends_at > starts_at),
    created_by       bigint REFERENCES users ON DELETE SET NULL
);
CREATE INDEX overrides_schedule_idx ON overrides (schedule_id, ends_at);

ALTER TABLE users ADD COLUMN ical_token_hash bytea UNIQUE;
