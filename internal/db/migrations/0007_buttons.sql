ALTER TABLE providers ADD COLUMN app_secret bytea; -- Slack app-level token
ALTER TABLE notifications ADD COLUMN external_ref text NOT NULL DEFAULT '';
ALTER TABLE notifications ADD COLUMN shown_status text NOT NULL DEFAULT 'open';
ALTER TABLE notifications ADD COLUMN edit_attempts smallint NOT NULL DEFAULT 0;
ALTER TABLE notifications ADD COLUMN edit_after timestamptz;
CREATE INDEX notifications_buttons_idx ON notifications (alert_id) WHERE external_ref <> '';
