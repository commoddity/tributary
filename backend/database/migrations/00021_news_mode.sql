-- +goose Up
-- The reader's news choice has three answers, not two: every outlet, only
-- outlets marked as journalism, or neither. include_journalism can express the
-- first and the third only, so the mode is the column and the boolean is left in
-- place until a later migration drops it.
ALTER TABLE research_jobs
  ADD COLUMN news_mode text NOT NULL DEFAULT 'all'
  CHECK (news_mode IN ('all', 'only', 'exclude'));

UPDATE research_jobs SET news_mode = 'exclude' WHERE NOT include_journalism;

-- +goose Down
ALTER TABLE research_jobs DROP COLUMN news_mode;
