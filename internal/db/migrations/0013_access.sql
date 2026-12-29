CREATE TABLE login_providers (
    kind    text PRIMARY KEY CHECK (kind IN ('oidc', 'github')),
    enabled boolean NOT NULL DEFAULT false,
    config  jsonb NOT NULL DEFAULT '{}',
    secret  bytea
);

-- The account at the provider, so that a later change of e-mail there does not
-- hand one person's account to another.
CREATE TABLE identities (
    provider text NOT NULL,
    subject  text NOT NULL,
    user_id  uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    PRIMARY KEY (provider, subject)
);

ALTER TABLE settings ADD COLUMN disable_password boolean NOT NULL DEFAULT false;

ALTER TABLE sessions ADD COLUMN id uuid NOT NULL DEFAULT uuidv7() UNIQUE;
ALTER TABLE sessions ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE sessions ADD COLUMN last_seen_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE sessions ADD COLUMN user_agent text NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN ip text NOT NULL DEFAULT '';
