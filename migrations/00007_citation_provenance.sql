-- +goose Up
-- A replayed citation must show the same author, publication and outbound link
-- as the live one. Those fields reached the SSE payload but were never stored,
-- so reopening a conversation produced a citation with no author and no link.
ALTER TABLE message_citations
  ADD COLUMN IF NOT EXISTS source_name text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS source_url text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS authors text[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS source_link text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE message_citations
  DROP COLUMN IF EXISTS source_name,
  DROP COLUMN IF EXISTS source_url,
  DROP COLUMN IF EXISTS authors,
  DROP COLUMN IF EXISTS source_link;
