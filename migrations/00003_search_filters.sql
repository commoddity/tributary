-- +goose Up
ALTER TABLE chunks
  ADD COLUMN filter_kind text,
  ADD COLUMN filter_published_at timestamptz,
  ADD COLUMN filter_language text,
  ADD COLUMN filter_source text,
  ADD COLUMN filter_provider text,
  ADD COLUMN filter_topics text[];

ALTER TABLE chunk_embeddings
  ADD COLUMN document_id bigint,
  ADD COLUMN filter_kind text,
  ADD COLUMN filter_published_at timestamptz,
  ADD COLUMN filter_language text,
  ADD COLUMN filter_source text,
  ADD COLUMN filter_provider text,
  ADD COLUMN filter_topics text[];

UPDATE chunks c SET
  filter_kind = d.kind,
  filter_published_at = d.published_at,
  filter_language = COALESCE(d.language, ''),
  filter_source = s.external_id,
  filter_provider = p.slug,
  filter_topics = COALESCE((
    SELECT array_agg(t.slug ORDER BY t.slug)
    FROM document_topics dt
    JOIN topics t ON t.id = dt.topic_id
    WHERE dt.document_id = d.id
  ), '{}')
FROM documents d
JOIN sources s ON s.id = d.source_id
JOIN providers p ON p.id = d.provider_id
WHERE c.document_id = d.id;

UPDATE chunk_embeddings e SET
  document_id = c.document_id,
  filter_kind = c.filter_kind,
  filter_published_at = c.filter_published_at,
  filter_language = c.filter_language,
  filter_source = c.filter_source,
  filter_provider = c.filter_provider,
  filter_topics = c.filter_topics
FROM chunks c
WHERE e.chunk_id = c.id;

ALTER TABLE chunks
  ALTER COLUMN filter_kind SET NOT NULL,
  ALTER COLUMN filter_published_at SET NOT NULL,
  ALTER COLUMN filter_language SET NOT NULL,
  ALTER COLUMN filter_source SET NOT NULL,
  ALTER COLUMN filter_provider SET NOT NULL,
  ALTER COLUMN filter_topics SET NOT NULL;

ALTER TABLE chunk_embeddings
  ALTER COLUMN document_id SET NOT NULL,
  ALTER COLUMN filter_kind SET NOT NULL,
  ALTER COLUMN filter_published_at SET NOT NULL,
  ALTER COLUMN filter_language SET NOT NULL,
  ALTER COLUMN filter_source SET NOT NULL,
  ALTER COLUMN filter_provider SET NOT NULL,
  ALTER COLUMN filter_topics SET NOT NULL,
  ADD CONSTRAINT chunk_embeddings_document_id_fkey
    FOREIGN KEY (document_id) REFERENCES documents (id) ON DELETE CASCADE;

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

-- +goose Down
DROP INDEX chunks_search_idx;
CREATE INDEX chunks_search_idx ON chunks
  USING paradedb (id, (search_text::pdb.simple('stemmer=english')));

ALTER TABLE chunk_embeddings
  DROP CONSTRAINT chunk_embeddings_document_id_fkey,
  DROP COLUMN document_id,
  DROP COLUMN filter_kind,
  DROP COLUMN filter_published_at,
  DROP COLUMN filter_language,
  DROP COLUMN filter_source,
  DROP COLUMN filter_provider,
  DROP COLUMN filter_topics;

ALTER TABLE chunks
  DROP COLUMN filter_kind,
  DROP COLUMN filter_published_at,
  DROP COLUMN filter_language,
  DROP COLUMN filter_source,
  DROP COLUMN filter_provider,
  DROP COLUMN filter_topics;
