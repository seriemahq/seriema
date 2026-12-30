-- A service without a team belongs to all of them.
ALTER TABLE services ALTER COLUMN team_id DROP NOT NULL;
DROP INDEX services_name_key;
CREATE UNIQUE INDEX services_name_key ON services (team_id, lower(name)) NULLS NOT DISTINCT;
