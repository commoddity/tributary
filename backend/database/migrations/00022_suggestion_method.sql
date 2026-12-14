-- +goose Up
-- Each method gets its own pool of examples, so a reader who wants a comparison or a
-- chronology is offered questions for it rather than a survey's.
--
-- `text` with a named CHECK rather than a Postgres enum: an enum needs ALTER TYPE ADD VALUE
-- for a later method, which cannot run in the transaction that inserts its first pool.
-- The default backfills the existing hundred as survey rows without rewriting them.
ALTER TABLE research_suggestions
  ADD COLUMN method text NOT NULL DEFAULT 'literature-review',
  ADD COLUMN works text[] NOT NULL DEFAULT '{}',
  ADD CONSTRAINT research_suggestions_method
    CHECK (method IN ('literature-review', 'compare-sources', 'build-a-timeline'));

-- +goose Down
ALTER TABLE research_suggestions
  DROP CONSTRAINT research_suggestions_method,
  DROP COLUMN works,
  DROP COLUMN method;
