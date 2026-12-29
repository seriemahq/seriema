CREATE TABLE settings (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    single       boolean NOT NULL DEFAULT true UNIQUE CHECK (single),
    organization text NOT NULL DEFAULT 'Seriema',
    public_url   text NOT NULL DEFAULT '',
    language     text NOT NULL DEFAULT '',
    timezone     text NOT NULL DEFAULT 'UTC'
);
INSERT INTO settings DEFAULT VALUES;

CREATE TABLE providers (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    kind       text NOT NULL UNIQUE CHECK (kind IN ('slack', 'telegram', 'smtp', 'webhook')),
    enabled    boolean NOT NULL,
    config     jsonb NOT NULL,
    secret     bytea,
    tested_at  timestamptz,
    last_error text NOT NULL DEFAULT ''
);

CREATE TABLE services (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    team_id     uuid NOT NULL REFERENCES teams ON DELETE CASCADE,
    name        text NOT NULL,
    description text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX services_name_key ON services (team_id, lower(name));

CREATE TABLE api_keys (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    service_id   uuid NOT NULL REFERENCES services ON DELETE CASCADE,
    name         text NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('alertmanager', 'grafana', 'generic')),
    hash         bytea NOT NULL UNIQUE,
    last4        text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);

CREATE TABLE alerts (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    service_id  uuid NOT NULL REFERENCES services ON DELETE CASCADE,
    dedup_key   text NOT NULL,
    title       text NOT NULL,
    details     text NOT NULL DEFAULT '',
    labels      jsonb NOT NULL,
    annotations jsonb NOT NULL,
    source_url  text NOT NULL DEFAULT '',
    priority    smallint NOT NULL CHECK (priority BETWEEN 1 AND 5),
    status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acked', 'closed')),
    count       integer NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX alerts_dedup_key ON alerts (service_id, dedup_key) WHERE status <> 'closed';
CREATE INDEX alerts_status_idx ON alerts (status, created_at DESC);

CREATE TABLE alert_events (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    alert_id   uuid NOT NULL REFERENCES alerts ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('opened', 'acked', 'closed', 'resolved')),
    actor_id   uuid REFERENCES users ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX alert_events_alert_idx ON alert_events (alert_id, id);
