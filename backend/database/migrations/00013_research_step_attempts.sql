-- A step that fails for a deterministic reason was retried forever.

-- +goose Up
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS attempts integer NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS attempt_state text NOT NULL DEFAULT '';

ALTER TABLE research_jobs
  ADD CONSTRAINT research_jobs_attempts CHECK (attempts >= 0);

COMMENT ON COLUMN research_jobs.attempts IS
  'Consecutive failures of the current step. Reset by a successful step.';
COMMENT ON COLUMN research_jobs.attempt_state IS
  'The state `attempts` counts. Empty when the last step succeeded.';

-- +goose Down
ALTER TABLE research_jobs DROP CONSTRAINT IF EXISTS research_jobs_attempts;
ALTER TABLE research_jobs DROP COLUMN IF EXISTS attempt_state;
ALTER TABLE research_jobs DROP COLUMN IF EXISTS attempts;
