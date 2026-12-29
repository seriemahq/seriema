ALTER TABLE providers DROP CONSTRAINT providers_kind_check;
ALTER TABLE providers ADD CONSTRAINT providers_kind_check
    CHECK (kind IN ('slack', 'telegram', 'smtp', 'resend', 'discord', 'rocketchat', 'teams', 'webhook'));
