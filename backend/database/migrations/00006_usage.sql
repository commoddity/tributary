-- +goose Up
CREATE TABLE usage_events (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  subject text NOT NULL,
  kind text NOT NULL CHECK (kind IN ('quick', 'research', 'utility', 'eval')),
  request_id uuid NOT NULL,
  conversation_id uuid,
  job_id text,
  provider text NOT NULL DEFAULT '',
  model text NOT NULL DEFAULT '',
  input_tokens integer NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
  output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
  reasoning_tokens integer NOT NULL DEFAULT 0 CHECK (reasoning_tokens >= 0),
  cached_input_tokens integer NOT NULL DEFAULT 0 CHECK (cached_input_tokens >= 0),
  cost_usd numeric(12, 6) NOT NULL DEFAULT 0 CHECK (cost_usd >= 0),
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Daily per-user counts read subject + created_at; monthly totals read created_at only.
CREATE INDEX usage_events_subject_created_idx ON usage_events (subject, created_at DESC);
CREATE INDEX usage_events_created_idx ON usage_events (created_at DESC);

CREATE TABLE usage_reservations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  subject text NOT NULL,
  kind text NOT NULL CHECK (kind IN ('quick', 'research')),
  request_id uuid NOT NULL,
  estimate_usd numeric(12, 6) NOT NULL CHECK (estimate_usd >= 0),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX usage_reservations_created_idx ON usage_reservations (created_at);
CREATE INDEX usage_reservations_request_idx ON usage_reservations (request_id);

CREATE TABLE usage_settings (
  id boolean PRIMARY KEY DEFAULT true CHECK (id),
  daily_quick integer NOT NULL CHECK (daily_quick >= 0),
  daily_research integer NOT NULL CHECK (daily_research >= 0),
  monthly_cap_usd numeric(12, 2) NOT NULL CHECK (monthly_cap_usd >= 0),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- One row, seeded from config defaults the first time the schema is applied.
INSERT INTO usage_settings (daily_quick, daily_research, monthly_cap_usd)
VALUES (20, 1, 20.00);

-- +goose Down
DROP TABLE IF EXISTS usage_settings;
DROP TABLE IF EXISTS usage_reservations;
DROP TABLE IF EXISTS usage_events;
