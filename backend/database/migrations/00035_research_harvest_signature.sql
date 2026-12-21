-- +goose Up
-- A stopped job keeps its completed harvests so an unchanged plan resumes where
-- it left off. The signature records the sub-question text the harvest answered,
-- so an edited line is not skipped under its old answer.
ALTER TABLE research_harvests
  ADD COLUMN IF NOT EXISTS signature text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE research_harvests DROP COLUMN IF EXISTS signature;
