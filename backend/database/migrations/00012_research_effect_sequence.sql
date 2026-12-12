
-- +goose Up
ALTER TABLE research_effects ADD COLUMN IF NOT EXISTS sequence int NOT NULL DEFAULT 0;

ALTER TABLE research_effects DROP CONSTRAINT IF EXISTS research_effects_pkey;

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
