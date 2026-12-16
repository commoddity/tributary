-- +goose Up
CREATE TABLE user_provider_keys (
  subject text PRIMARY KEY,
  provider text NOT NULL CHECK (provider IN ('deepseek')),
  label text NOT NULL DEFAULT '',
  last4 text NOT NULL,
  key_hash bytea NOT NULL,
  nonce bytea NOT NULL,
  ciphertext bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS user_provider_keys;
