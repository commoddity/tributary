-- +goose Up
-- One rendered report per revision. The canonical Markdown is stored beside the
-- structured form so every export renders the same footnote numbers.
CREATE TABLE research_reports (
  job_id uuid NOT NULL REFERENCES research_jobs (id) ON DELETE CASCADE,
  revision integer NOT NULL,
  summary text NOT NULL DEFAULT '',
  sections jsonb NOT NULL DEFAULT '[]'::jsonb,
  synthesis jsonb NOT NULL DEFAULT '[]'::jsonb,
  contradictions jsonb NOT NULL DEFAULT '[]'::jsonb,
  open_questions jsonb NOT NULL DEFAULT '[]'::jsonb,
  sources jsonb NOT NULL DEFAULT '[]'::jsonb,
  markdown text NOT NULL DEFAULT '',
  partial boolean NOT NULL DEFAULT false,
  prompt_write text NOT NULL DEFAULT '',
  prompt_review text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (job_id, revision)
);

-- +goose Down
DROP TABLE IF EXISTS research_reports;
