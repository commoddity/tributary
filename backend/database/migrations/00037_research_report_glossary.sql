-- +goose Up
ALTER TABLE research_reports
  ADD COLUMN glossary jsonb NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE research_reports
  DROP COLUMN IF EXISTS glossary;
