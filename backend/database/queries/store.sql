-- name: UpsertProvider :one
INSERT INTO providers (slug) VALUES ($1)
ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug
RETURNING id;

-- name: UpsertSource :one
INSERT INTO sources (provider_id, external_id, name, url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (provider_id, external_id) DO UPDATE SET name = EXCLUDED.name, url = EXCLUDED.url
RETURNING id;

-- name: InsertDocument :one
INSERT INTO documents (
  provider_id, external_id, kind, content_kind, title, authors, source_id,
  published_at, updated_at, language, canonical_url, media_url, duration_s,
  summary, embedding_state, is_journalism, date_precision
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
)
RETURNING id;

-- name: InsertSection :exec
INSERT INTO sections (
  document_id, ordinal, path, title, text, start_char, end_char,
  reproduced_work, reproduced_authors, paragraph_starts, heading_starts
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: UpdateSectionParagraphStarts :execrows
UPDATE sections
SET paragraph_starts = sqlc.arg(starts)::jsonb
WHERE document_id = sqlc.arg(document_id) AND ordinal = sqlc.arg(ordinal)
  AND sqlc.arg(starts)::jsonb IS NOT NULL;

-- name: UpdateSectionHeadingStarts :execrows
UPDATE sections
SET heading_starts = sqlc.arg(starts)::jsonb
WHERE document_id = sqlc.arg(document_id) AND ordinal = sqlc.arg(ordinal);

-- name: ListDocumentSectionsForBackfill :many
SELECT
  d.id AS document_id,
  p.slug AS provider,
  d.external_id,
  d.kind,
  d.content_kind,
  d.canonical_url,
  d.media_url,
  s.ordinal,
  s.text,
  s.paragraph_starts,
  s.heading_starts
FROM documents d
JOIN providers p ON p.id = d.provider_id
JOIN sections s ON s.document_id = d.id
WHERE d.kind IN ('article', 'book') AND d.content_kind = 'sections'
ORDER BY d.id, s.ordinal;

-- name: ChecksumSectionText :one
SELECT coalesce(md5(string_agg(row_hash, E'\n' ORDER BY document_id, ordinal)), '')::text
FROM (
  SELECT d.id AS document_id, s.ordinal AS ordinal,
    md5(d.id::text || ':' || s.ordinal::text || ':' || s.text) AS row_hash
  FROM sections s
  JOIN documents d ON d.id = s.document_id
) t;

-- name: ChecksumChunks :one
SELECT coalesce(md5(string_agg(row_hash, E'\n' ORDER BY id)), '')::text
FROM (
  SELECT c.id AS id,
    md5(c.id::text || ':' || c.document_id::text || ':' || c.ordinal::text || ':' ||
      coalesce(c.header, '') || ':' || coalesce(c.text, '') || ':' ||
      coalesce(c.search_text, '') || ':' || c.content_hash) AS row_hash
  FROM chunks c
) t;

-- name: ChecksumChunkEmbeddings :one
SELECT coalesce(md5(string_agg(row_hash, E'\n' ORDER BY chunk_id, embedding_set_id)), '')::text
FROM (
  SELECT e.chunk_id AS chunk_id, e.embedding_set_id AS embedding_set_id,
    md5(e.chunk_id::text || ':' || e.embedding_set_id::text || ':' || e.embedding::text) AS row_hash
  FROM chunk_embeddings e
) t;

-- name: InsertSegment :exec
INSERT INTO segments (document_id, ordinal, start_ms, end_ms, speaker, text, words)
VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb);

-- name: InsertChunk :one
INSERT INTO chunks (
  document_id, ordinal, header, text, search_text, token_count, content_hash,
  chunker_version, section_path, section_index, start_char, end_char,
  start_ms, end_ms, segment_start, segment_end,
  filter_kind, filter_published_at, filter_language, filter_source, filter_provider, filter_topics,
  filter_journalism, reproduced_work, reproduced_authors
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
  $17, $18, $19, $20, $21, $22, $23, $24, $25
)
RETURNING id;

-- name: UpsertTopic :one
INSERT INTO topics (slug, name, category) VALUES ($1, $2, $3)
ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, category = EXCLUDED.category
RETURNING id;

-- name: InsertDocumentTopic :exec
INSERT INTO document_topics (document_id, topic_id) VALUES ($1, $2);

-- name: InsertEmbeddingSet :one
INSERT INTO embedding_sets (model_id, dimensions, endpoint_label)
VALUES ($1, $2, $3)
RETURNING id;

-- name: GetEmbeddingSetByModelEndpoint :one
SELECT id, model_id, dimensions, endpoint_label, created_at, active
FROM embedding_sets
WHERE model_id = $1 AND endpoint_label = $2;

-- name: GetActiveEmbeddingSet :one
SELECT id, model_id, dimensions, endpoint_label, created_at, active
FROM embedding_sets
WHERE active;

-- name: ClearActiveEmbeddingSets :exec
UPDATE embedding_sets SET active = false WHERE active;

-- name: ActivateEmbeddingSet :execrows
UPDATE embedding_sets SET active = true WHERE id = $1;

-- name: InsertChunkEmbedding :execrows
INSERT INTO chunk_embeddings (
  chunk_id, embedding_set_id, embedding, document_id,
  filter_kind, filter_published_at, filter_language,
  filter_source, filter_provider, filter_topics, filter_journalism
)
SELECT $1, $2, $3::halfvec(1024), c.document_id,
  c.filter_kind, c.filter_published_at, c.filter_language,
  c.filter_source, c.filter_provider, c.filter_topics, c.filter_journalism
FROM chunks c
WHERE c.id = $1;

-- name: InsertIngestRun :one
INSERT INTO ingest_runs (status) VALUES ($1)
RETURNING id;

-- name: InsertIngestRunItem :one
INSERT INTO ingest_run_items (ingest_run_id, provider_slug, external_id, document_id, outcome)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: DeleteDocumentsByProvider :exec
DELETE FROM documents
WHERE provider_id = (SELECT p.id FROM providers p WHERE p.slug = $1);

-- name: DeleteSourcesByProvider :exec
DELETE FROM sources
WHERE provider_id = (SELECT p.id FROM providers p WHERE p.slug = $1);

-- name: DeleteProviderBySlug :exec
DELETE FROM providers WHERE slug = $1;

-- name: FindDocument :one
SELECT d.id
FROM documents d
JOIN providers p ON p.id = d.provider_id
WHERE p.slug = $1 AND d.external_id = $2;

-- name: DeleteDocument :exec
DELETE FROM documents WHERE id = $1;

-- name: CountProvidersBySlug :one
SELECT count(*)::bigint FROM providers WHERE slug = $1;

-- name: CountSectionsByDocument :one
SELECT count(*)::bigint FROM sections WHERE document_id = $1;

-- name: CountSegmentsByDocument :one
SELECT count(*)::bigint FROM segments WHERE document_id = $1;

-- name: CountChunksByDocument :one
SELECT count(*)::bigint FROM chunks WHERE document_id = $1;

-- name: CountEmbeddingsByDocument :one
SELECT count(*)::bigint
FROM chunk_embeddings e
JOIN chunks c ON c.id = e.chunk_id
WHERE c.document_id = $1;

-- name: CountDocumentTopicsByDocument :one
SELECT count(*)::bigint FROM document_topics WHERE document_id = $1;

-- name: CountTopicsBySlug :one
SELECT count(*)::bigint FROM topics WHERE slug = $1;

-- name: GetIngestItemDocumentID :one
SELECT document_id FROM ingest_run_items WHERE id = $1;

-- name: GetEmbeddingState :one
SELECT embedding_state FROM documents WHERE id = $1;

-- name: SetEmbeddingState :exec
UPDATE documents SET embedding_state = $2 WHERE id = $1;

-- name: CountActiveEmbeddingSets :one
SELECT count(*)::bigint FROM embedding_sets WHERE active;

-- name: SearchChunksBM25 :many
SELECT id, document_id, pdb.score(id)::float8 AS score
FROM chunks
WHERE search_text ||| $1
ORDER BY pdb.score(id) DESC, id
LIMIT $2;

-- name: ListChunksByDocument :many
SELECT id, ordinal, content_hash
FROM chunks
WHERE document_id = $1
ORDER BY ordinal;

-- name: ListChunkVectorsByDocument :many
SELECT c.id, c.content_hash, e.embedding
FROM chunks c
JOIN chunk_embeddings e ON e.chunk_id = c.id AND e.embedding_set_id = $2
WHERE c.document_id = $1
ORDER BY c.ordinal;

-- name: GetDocumentMeta :one
SELECT
  d.kind, d.content_kind, d.title, d.authors, d.published_at, d.updated_at,
  d.language, d.canonical_url, d.media_url, d.duration_s, d.summary, d.embedding_state,
  d.is_journalism, d.date_precision,
  s.external_id, s.name, s.url
FROM documents d
JOIN sources s ON s.id = d.source_id
WHERE d.id = $1;

-- name: ListDocumentTopics :many
SELECT t.slug, t.name, t.category
FROM document_topics dt
JOIN topics t ON t.id = dt.topic_id
WHERE dt.document_id = $1
ORDER BY t.slug;

-- name: UpdateDocument :exec
UPDATE documents SET
  kind = $2,
  content_kind = $3,
  title = $4,
  authors = $5,
  source_id = $6,
  published_at = $7,
  updated_at = $8,
  language = $9,
  canonical_url = $10,
  media_url = $11,
  duration_s = $12,
  summary = $13,
  embedding_state = $14,
  is_journalism = $15,
  date_precision = $16
WHERE id = $1;

-- name: DeleteSectionsByDocument :exec
DELETE FROM sections WHERE document_id = $1;

-- name: DeleteSegmentsByDocument :exec
DELETE FROM segments WHERE document_id = $1;

-- name: DeleteChunksByDocument :exec
DELETE FROM chunks WHERE document_id = $1;

-- name: DeleteDocumentTopicsByDocument :exec
DELETE FROM document_topics WHERE document_id = $1;

-- name: ListExternalIDsByProvider :many
SELECT d.external_id, d.id
FROM documents d
JOIN providers p ON p.id = d.provider_id
WHERE p.slug = $1
ORDER BY d.external_id;

-- name: FinishIngestRun :exec
UPDATE ingest_runs SET status = $2, finished_at = now() WHERE id = $1;

-- name: GetIngestRun :one
SELECT id, status, started_at, finished_at
FROM ingest_runs
WHERE id = $1;

-- name: ListIngestRunItems :many
SELECT provider_slug, external_id, document_id, outcome
FROM ingest_run_items
WHERE ingest_run_id = $1
ORDER BY id;

-- name: ListChunksByIDs :many
SELECT id, document_id, ordinal, section_path, start_char, end_char, start_ms, end_ms,
  filter_provider, filter_source, reproduced_work, reproduced_authors
FROM chunks
WHERE id = ANY($1::bigint[]);

-- name: UpdateChunkFilters :exec
UPDATE chunks c SET
  filter_kind = d.kind,
  filter_published_at = d.published_at,
  filter_language = COALESCE(d.language, ''),
  filter_source = s.external_id,
  filter_provider = p.slug,
  filter_journalism = d.is_journalism,
  filter_topics = COALESCE((
    SELECT array_agg(t.slug ORDER BY t.slug)
    FROM document_topics dt
    JOIN topics t ON t.id = dt.topic_id
    WHERE dt.document_id = d.id
  ), '{}')
FROM documents d
JOIN sources s ON s.id = d.source_id
JOIN providers p ON p.id = d.provider_id
WHERE c.document_id = d.id AND d.id = $1;

-- name: UpdateEmbeddingFilters :exec
UPDATE chunk_embeddings e SET
  document_id = c.document_id,
  filter_kind = c.filter_kind,
  filter_published_at = c.filter_published_at,
  filter_language = c.filter_language,
  filter_source = c.filter_source,
  filter_provider = c.filter_provider,
  filter_topics = c.filter_topics,
  filter_journalism = c.filter_journalism
FROM chunks c
WHERE e.chunk_id = c.id AND c.document_id = $1;

-- name: SearchChunksByCosine :many
WITH r AS MATERIALIZED (
  SELECT chunk_id, (embedding <=> $1::halfvec(1024))::float8 AS distance
  FROM chunk_embeddings
  WHERE embedding_set_id = $2
  ORDER BY embedding <=> $1::halfvec(1024)
  LIMIT $3
)
SELECT chunk_id, distance FROM r ORDER BY distance + 0, chunk_id;
