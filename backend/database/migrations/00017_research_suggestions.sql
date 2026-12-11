-- +goose Up
-- The pool of example questions a new chat draws from.
--
-- Generated a batch at a time rather than one per request: a new chat must not wait for
-- a model call, so the pool is written in the background and read straight from here.
-- `fingerprint` is the corpus state the pool describes; a pool whose fingerprint no longer
-- matches the corpus is stale and is replaced, which is what keeps the examples naming
-- works the library actually holds.
CREATE TABLE research_suggestions (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  question text NOT NULL,
  -- The corpus this pool was written against: document count and the newest update.
  fingerprint text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX research_suggestions_fingerprint_idx
  ON research_suggestions (fingerprint);

-- +goose Down
DROP TABLE IF EXISTS research_suggestions;
