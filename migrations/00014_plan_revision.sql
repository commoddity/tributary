-- +goose Up
-- A real optimistic-concurrency token for the plan checkpoint.
--
-- The existing guard compares `plan->>'version'` against what the caller sent,
-- and that string is the plan *prompt's* metadata version (`v10`), preserved
-- across every revision by RevisePlan. Two clients therefore both hold "v10",
-- both pass the WHERE clause, and the last write wins — despite the SQL comment
-- claiming otherwise. It only ever caught "the plan was re-drafted under a
-- different prompt version", which cannot happen inside one job.
--
-- A monotonic integer does what the version string was assumed to do: an edit
-- names the revision it read, and receives the next one. A second editor holding
-- the old number is refused.
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS plan_revision integer NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE research_jobs DROP COLUMN IF EXISTS plan_revision;
