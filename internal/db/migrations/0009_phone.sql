ALTER TABLE providers DROP CONSTRAINT providers_kind_check;
ALTER TABLE providers ADD CONSTRAINT providers_kind_check
    CHECK (kind IN ('slack', 'telegram', 'smtp', 'resend', 'discord', 'rocketchat', 'teams', 'webhook', 'twilio'));

ALTER TABLE contact_methods DROP CONSTRAINT contact_methods_kind_check;
ALTER TABLE contact_methods ADD CONSTRAINT contact_methods_kind_check
    CHECK (kind IN ('email', 'telegram', 'slack', 'sms', 'voice'));
-- Set when the person replies STOP; nothing is sent until they verify again.
ALTER TABLE contact_methods ADD COLUMN stopped_at timestamptz;

-- The number quoted back in an SMS reply.
ALTER TABLE notifications ADD COLUMN code integer GENERATED ALWAYS AS IDENTITY;
