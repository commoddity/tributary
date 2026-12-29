-- +goose Up
-- One row per balance reading, so a rolling weekly figure is a delta between two
-- readings rather than a number the provider does not publish. subject is '' for an
-- instance-level account (DeepSeek), which has no per-user balance.
CREATE TABLE provider_balance_samples (
  id            bigserial PRIMARY KEY,
  provider      text NOT NULL,
  subject       text NOT NULL DEFAULT '',
  remaining_usd numeric(14, 6) NOT NULL,
  source        text NOT NULL,
  read_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT provider_balance_samples_source_check
    CHECK (source IN ('read', 'scheduled', 'save'))
);

CREATE INDEX provider_balance_samples_lookup
  ON provider_balance_samples (provider, subject, read_at DESC);

-- +goose Down
DROP TABLE IF EXISTS provider_balance_samples;
