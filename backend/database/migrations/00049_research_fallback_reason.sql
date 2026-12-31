-- +goose Up
-- Why the job is pinned to the refusal hop: a question the operator marked as likely
-- to be refused, or a real refusal. Empty means the job is not pinned.
ALTER TABLE research_jobs ADD COLUMN fallback_reason text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE research_jobs DROP COLUMN IF EXISTS fallback_reason;
