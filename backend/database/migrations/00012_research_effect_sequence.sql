-- The effect table was keyed on (job_id, state), which assumed a job visits
-- each state once. The review loop breaks that: reviewing -> harvesting ->
-- writing visits `writing` a second time, so the second commit collided on the
-- primary key, rolled the transition back, and the worker retried the same step
-- forever. A job could be wedged in `writing` indefinitely with only
-- "duplicate key value violates unique constraint research_effects_pkey" in the
-- log and no way to see it from the UI.
--
-- The correct idempotency key is the event sequence, which the event log
-- already computes as max+1 per job. It is monotonic, unique per transition,
-- and repeats only for a genuine replay of the same step.

-- +goose Up
ALTER TABLE research_effects ADD COLUMN IF NOT EXISTS sequence int NOT NULL DEFAULT 0;

ALTER TABLE research_effects DROP CONSTRAINT IF EXISTS research_effects_pkey;

-- Existing rows predate the column. Their true sequence is unknown, so the
-- backfill orders them by the state machine's own progression rather than
-- alphabetically: an alphabetical order put `harvesting` before `planning`,
-- which would collide with the next event a live job writes (max+1).
UPDATE research_effects e
SET sequence = b.ord
FROM (
  SELECT job_id, state,
         row_number() OVER (
           PARTITION BY job_id
           ORDER BY CASE state
             WHEN 'planning' THEN 1
             WHEN 'awaiting_review' THEN 2
             WHEN 'harvesting' THEN 3
             WHEN 'writing' THEN 4
             WHEN 'reviewing' THEN 5
             WHEN 'done' THEN 6
             WHEN 'failed' THEN 7
             WHEN 'cancelled' THEN 8
             ELSE 9
           END
         ) AS ord
  FROM research_effects
) b
WHERE e.job_id = b.job_id AND e.state = b.state;

ALTER TABLE research_effects ALTER COLUMN sequence DROP DEFAULT;

ALTER TABLE research_effects ADD PRIMARY KEY (job_id, sequence);

COMMENT ON COLUMN research_effects.sequence IS
  'The research_events.sequence this committed step wrote. One effect per transition, not per state.';

-- +goose Down
ALTER TABLE research_effects DROP CONSTRAINT IF EXISTS research_effects_pkey;
ALTER TABLE research_effects DROP COLUMN IF EXISTS sequence;
ALTER TABLE research_effects ADD PRIMARY KEY (job_id, state);
