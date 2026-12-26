-- +goose Up
ALTER TABLE research_reports
  ADD COLUMN search_trail jsonb NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE research_reports
  DROP COLUMN IF EXISTS search_trail;
