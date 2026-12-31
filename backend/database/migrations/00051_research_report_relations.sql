-- +goose Up
ALTER TABLE research_reports
  ADD COLUMN IF NOT EXISTS relation_dispositions jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN IF NOT EXISTS relations_omitted integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE research_reports
  DROP COLUMN IF EXISTS relations_omitted,
  DROP COLUMN IF EXISTS relation_dispositions;
