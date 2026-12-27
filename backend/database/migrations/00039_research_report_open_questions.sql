-- +goose Up
ALTER TABLE research_reports
  ADD COLUMN open_questions_edited jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN open_questions_dismissed jsonb NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE research_reports
  DROP COLUMN IF EXISTS open_questions_edited,
  DROP COLUMN IF EXISTS open_questions_dismissed;
