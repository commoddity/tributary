-- +goose Up
CREATE TABLE web_sessions (
  id text PRIMARY KEY,
  subject text NOT NULL,
  access_token text NOT NULL,
  access_token_expires_at timestamptz NOT NULL,
  refresh_nonce bytea,
  refresh_ciphertext bytea,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX web_sessions_created_at_idx ON web_sessions (created_at);

-- +goose Down
DROP TABLE IF EXISTS web_sessions;
