-- +goose Up
-- A research job outlives the process. Workers claim a runnable row with a
-- short lease; the human holds awaiting_review, which is not claimable.
CREATE TABLE research_jobs (
  id uuid PRIMARY KEY,
  owner_subject text NOT NULL,
  question text NOT NULL,
  state text NOT NULL,
  plan jsonb NOT NULL DEFAULT '{}'::jsonb,
  method text NOT NULL DEFAULT '',
  budget_usd numeric(12, 6) NOT NULL,
  spend_usd numeric(12, 6) NOT NULL DEFAULT 0,
  review_rounds integer NOT NULL DEFAULT 0,
  evidence_count integer NOT NULL DEFAULT 0,
  error text NOT NULL DEFAULT '',
  request_id uuid NOT NULL,
  lease_until timestamptz,
  leased_by text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT research_jobs_state CHECK (state IN (
    'planning', 'awaiting_review', 'harvesting', 'writing', 'reviewing', 'done', 'failed', 'cancelled'
  )),
  CONSTRAINT research_jobs_budget CHECK (budget_usd > 0),
  CONSTRAINT research_jobs_spend CHECK (spend_usd >= 0),
  CONSTRAINT research_jobs_rounds CHECK (review_rounds >= 0),
  CONSTRAINT research_jobs_evidence CHECK (evidence_count >= 0)
);

CREATE INDEX research_jobs_owner_created_idx ON research_jobs (owner_subject, created_at DESC);
CREATE INDEX research_jobs_runnable_idx ON research_jobs (created_at, id)
  WHERE state IN ('planning', 'harvesting', 'writing', 'reviewing');

CREATE TABLE research_events (
  job_id uuid NOT NULL REFERENCES research_jobs (id),
  sequence integer NOT NULL,
  from_state text NOT NULL,
  to_state text NOT NULL,
  actor text NOT NULL,
  at timestamptz NOT NULL DEFAULT now(),
  details jsonb NOT NULL DEFAULT '{}'::jsonb,
  PRIMARY KEY (job_id, sequence)
);

-- One row per state a job has finished. A replay of an uncommitted step
-- finds nothing here; a second commit of the same state fails the key.
CREATE TABLE research_effects (
  job_id uuid NOT NULL REFERENCES research_jobs (id),
  state text NOT NULL,
  PRIMARY KEY (job_id, state)
);

-- +goose Down
DROP TABLE IF EXISTS research_effects;
DROP TABLE IF EXISTS research_events;
DROP TABLE IF EXISTS research_jobs;
