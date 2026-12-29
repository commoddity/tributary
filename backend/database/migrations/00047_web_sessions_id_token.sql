-- +goose Up
-- The ID token carries the reader's email, which the account panel shows. It is
-- not a credential: it is only read for display, never used to call a provider.
ALTER TABLE web_sessions ADD COLUMN id_token text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE web_sessions DROP COLUMN IF EXISTS id_token;
