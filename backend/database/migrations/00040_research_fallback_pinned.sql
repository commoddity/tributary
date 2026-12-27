-- +goose Up
-- After a sensitive refusal, later calls on the same job start on the fallback
-- hop while the question's terms remain in the prompt.
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS fallback_pinned boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE research_jobs DROP COLUMN IF EXISTS fallback_pinned;
