-- +goose Up
ALTER TABLE documents
  ADD COLUMN is_journalism boolean NOT NULL DEFAULT false;

ALTER TABLE chunks
  ADD COLUMN filter_journalism boolean NOT NULL DEFAULT false;

ALTER TABLE chunk_embeddings
  ADD COLUMN filter_journalism boolean NOT NULL DEFAULT false;

UPDATE chunks c SET filter_journalism = d.is_journalism
FROM documents d
WHERE c.document_id = d.id;

UPDATE chunk_embeddings e SET filter_journalism = c.filter_journalism
FROM chunks c
WHERE e.chunk_id = c.id;

DROP INDEX chunks_search_idx;
CREATE INDEX chunks_search_idx ON chunks USING paradedb (
  id,
  document_id,
  (search_text::pdb.simple('stemmer=english')),
  (filter_kind::pdb.literal),
  filter_published_at,
  (filter_language::pdb.literal),
  (filter_source::pdb.literal),
  (filter_provider::pdb.literal),
  (filter_topics::pdb.literal),
  filter_journalism
);

-- +goose Down
DROP INDEX chunks_search_idx;
CREATE INDEX chunks_search_idx ON chunks USING paradedb (
  id,
  document_id,
  (search_text::pdb.simple('stemmer=english')),
  (filter_kind::pdb.literal),
  filter_published_at,
  (filter_language::pdb.literal),
  (filter_source::pdb.literal),
  (filter_provider::pdb.literal),
  (filter_topics::pdb.literal)
);

ALTER TABLE chunk_embeddings DROP COLUMN filter_journalism;
ALTER TABLE chunks DROP COLUMN filter_journalism;
ALTER TABLE documents DROP COLUMN is_journalism;
