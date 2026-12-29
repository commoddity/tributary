-- +goose Up
-- One key per (subject, provider), so a reader can hold a key for each provider
-- their chain names rather than one key for one hard-coded provider.
ALTER TABLE user_provider_keys DROP CONSTRAINT IF EXISTS user_provider_keys_pkey;
ALTER TABLE user_provider_keys DROP CONSTRAINT IF EXISTS user_provider_keys_provider_check;
ALTER TABLE user_provider_keys ADD PRIMARY KEY (subject, provider);

-- +goose Down
ALTER TABLE user_provider_keys DROP CONSTRAINT IF EXISTS user_provider_keys_pkey;
ALTER TABLE user_provider_keys ADD CONSTRAINT user_provider_keys_provider_check CHECK (provider IN ('deepseek'));
DELETE FROM user_provider_keys a USING user_provider_keys b
  WHERE a.subject = b.subject AND a.provider <> b.provider;
ALTER TABLE user_provider_keys ADD PRIMARY KEY (subject);
