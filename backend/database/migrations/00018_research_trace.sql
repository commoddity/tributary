-- +goose Up
-- Every prompt, answer and search a research job saw, so a drift can be
-- explained rather than guessed at. Off unless debug.research_export is on.
--
-- `id` is the order of arrival, not a per-job sequence: a harvest runs three
-- sub-questions at once, so max(sequence)+1 per job collides under load. The
-- identity column orders a bundle the way the run actually interleaved, which
-- is what a reader needs to see two sub-questions racing.
CREATE TABLE research_trace (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  job_id uuid NOT NULL REFERENCES research_jobs (id) ON DELETE CASCADE,
  at timestamptz NOT NULL DEFAULT now(),
  -- planning, harvesting, writing or reviewing: the step that wrote the row.
  stage text NOT NULL,
  -- Empty for a prompt that is not about one sub-question.
  sub_question_id text NOT NULL DEFAULT '',
  -- The harvest turn within the sub-question; zero elsewhere.
  turn integer NOT NULL DEFAULT 0,
  kind text NOT NULL,
  payload jsonb NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX research_trace_job_idx ON research_trace (job_id, id);

-- +goose Down
DROP INDEX IF EXISTS research_trace_job_idx;
DROP TABLE IF EXISTS research_trace;
