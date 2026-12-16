-- +goose Up
-- A publication date is a claim, so the row records how much of it the source
-- stated. Existing rows default to day, preserving their current reading.
ALTER TABLE documents
  ADD COLUMN date_precision text NOT NULL DEFAULT 'day'
    CHECK (date_precision IN ('year', 'month', 'day', 'unknown'));
ALTER TABLE documents
  ALTER COLUMN published_at DROP NOT NULL;
ALTER TABLE chunks
  ALTER COLUMN filter_published_at DROP NOT NULL;
ALTER TABLE chunk_embeddings
  ALTER COLUMN filter_published_at DROP NOT NULL;

-- +goose Down
ALTER TABLE chunk_embeddings
  ALTER COLUMN filter_published_at SET NOT NULL;
ALTER TABLE chunks
  ALTER COLUMN filter_published_at SET NOT NULL;
ALTER TABLE documents
  ALTER COLUMN published_at SET NOT NULL;
ALTER TABLE documents DROP COLUMN date_precision;
