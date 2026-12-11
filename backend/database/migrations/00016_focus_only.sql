-- +goose Up
-- Whether the reader asked for the narrower question: search only the named works
-- rather than those works as well as the corpus.
--
-- It lives on the job because the plan is drafted in a worker from the job row, and a
-- follow-up has no checkpoint where the flag could otherwise be set. Defaulting to false
-- keeps every existing job's behaviour: a work a reader added is read in addition.
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS focus_only boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE research_jobs DROP COLUMN IF EXISTS focus_only;
