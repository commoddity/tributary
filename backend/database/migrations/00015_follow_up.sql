-- +goose Up
-- A follow-up is a continuation of a finished report, not a new investigation.
--
-- The column is what lets the state machine tell the two apart: a plain question
-- stops at the checkpoint for review, and a follow-up goes straight to harvest.
-- Storing it rather than inferring it from the conversation means a reloaded job
-- still knows what it is.
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS follow_up_of uuid REFERENCES research_jobs (id) ON DELETE SET NULL,
  -- The works the reader pinned to this turn, carried from the request to the
  -- planner. It is an input to one run, not a record: the drafted plan is the
  -- record, and this clears once the plan exists.
  ADD COLUMN IF NOT EXISTS focus_works text[] NOT NULL DEFAULT '{}';

CREATE INDEX IF NOT EXISTS research_jobs_follow_up_idx
  ON research_jobs (follow_up_of)
  WHERE follow_up_of IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS research_jobs_follow_up_idx;
ALTER TABLE research_jobs DROP COLUMN IF EXISTS focus_works;
ALTER TABLE research_jobs DROP COLUMN IF EXISTS follow_up_of;
