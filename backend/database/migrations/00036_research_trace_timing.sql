-- +goose Up
ALTER TABLE research_trace
  ADD COLUMN started_at timestamptz,
  ADD COLUMN finished_at timestamptz,
  ADD COLUMN duration_ms bigint;

UPDATE research_trace
SET started_at = at, finished_at = at, duration_ms = 0
WHERE started_at IS NULL;

ALTER TABLE research_trace
  ALTER COLUMN started_at SET DEFAULT now(),
  ALTER COLUMN started_at SET NOT NULL,
  ALTER COLUMN duration_ms SET DEFAULT 0,
  ALTER COLUMN duration_ms SET NOT NULL;

-- +goose Down
ALTER TABLE research_trace
  DROP COLUMN IF EXISTS duration_ms,
  DROP COLUMN IF EXISTS finished_at,
  DROP COLUMN IF EXISTS started_at;
