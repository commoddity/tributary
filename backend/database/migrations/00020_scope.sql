-- +goose Up
ALTER TABLE research_jobs
  ADD COLUMN include_journalism boolean NOT NULL DEFAULT true,
  ADD COLUMN kinds text[] NOT NULL DEFAULT '{}',
  ADD COLUMN published_after timestamptz,
  ADD COLUMN published_before timestamptz,
  ADD COLUMN range_stated boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE research_jobs
  DROP COLUMN include_journalism,
  DROP COLUMN kinds,
  DROP COLUMN published_after,
  DROP COLUMN published_before,
  DROP COLUMN range_stated;
