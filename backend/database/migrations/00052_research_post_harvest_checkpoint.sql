-- +goose Up
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS checkpoint text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE research_jobs
  DROP COLUMN IF EXISTS checkpoint;
