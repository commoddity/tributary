-- A step that fails for a deterministic reason was retried forever.
--
-- A step error releases the lease and commits nothing, which is correct: the
-- state machine must not advance on a failed step. But nothing counted the
-- attempts, so the worker re-claimed the same job on its next tick and ran the
-- same doomed step again. A writer whose output budget was too small for a
-- reasoning model did exactly this and the job sat in `writing` for minutes,
-- logging the same line, indistinguishable from one that was working.
--
-- The counter is per state, not per job, because the review loop legitimately
-- re-enters `writing`: a job-wide count would spend its budget on the first pass
-- and fail the second. `attempt_state` names which state the count belongs to,
-- and a successful step resets it, so the budget is "consecutive failures in
-- this state" rather than "failures ever".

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
