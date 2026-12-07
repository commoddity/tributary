-- +goose Up
-- One evidence row is one passage a sub-agent kept, with the quote it used.
-- The key is (job, sub-question, chunk) so a replayed sub-agent updates rather
-- than duplicates.
CREATE TABLE research_evidence (
  job_id uuid NOT NULL REFERENCES research_jobs (id) ON DELETE CASCADE,
  sub_question_id text NOT NULL,
  chunk_id bigint NOT NULL,
  document_id bigint NOT NULL,
  quote text NOT NULL,
  note text NOT NULL DEFAULT '',
  locator jsonb NOT NULL DEFAULT '{}'::jsonb,
  title text NOT NULL DEFAULT '',
  kind text NOT NULL DEFAULT '',
  source_name text NOT NULL DEFAULT '',
  authors text[] NOT NULL DEFAULT '{}',
  published_at timestamptz,
  deep_link text NOT NULL DEFAULT '',
  source_link text NOT NULL DEFAULT '',
  section_path text[] NOT NULL DEFAULT '{}',
  truncated boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (job_id, sub_question_id, chunk_id)
);

CREATE INDEX research_evidence_job_idx ON research_evidence (job_id, chunk_id);

-- A sub-question that has finished is not run again by a resumed harvest.
CREATE TABLE research_harvests (
  job_id uuid NOT NULL REFERENCES research_jobs (id) ON DELETE CASCADE,
  sub_question_id text NOT NULL,
  kept integer NOT NULL DEFAULT 0,
  dropped integer NOT NULL DEFAULT 0,
  finished_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (job_id, sub_question_id)
);

-- +goose Down
DROP TABLE IF EXISTS research_harvests;
DROP TABLE IF EXISTS research_evidence;
