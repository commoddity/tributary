-- name: GetReadingChunk :one
SELECT
  c.id,
  c.document_id,
  c.ordinal,
  c.text,
  c.token_count,
  c.section_path,
  c.section_index,
  c.start_char,
  c.end_char,
  c.start_ms,
  c.end_ms,
  c.segment_start,
  c.segment_end,
  c.reproduced_work,
  c.reproduced_authors,
  d.kind,
  d.content_kind,
  d.title,
  d.authors,
  d.published_at,
  d.date_precision,
  d.canonical_url,
  d.media_url,
  s.name AS source_name,
  s.url AS source_url,
  d.summary
FROM chunks c
JOIN documents d ON d.id = c.document_id
LEFT JOIN sources s ON s.id = d.source_id
WHERE c.id = $1;

-- name: ListReadingSections :many
SELECT ordinal, path, title, text, start_char, end_char, reproduced_work, reproduced_authors, paragraph_starts, heading_starts
FROM sections
WHERE document_id = $1
ORDER BY ordinal;

-- name: ListReadingSectionTitles :many
SELECT ordinal, path, title
FROM sections
WHERE document_id = $1
ORDER BY ordinal;

-- name: ListReadingSegments :many
SELECT ordinal, start_ms, end_ms, text
FROM segments
WHERE document_id = $1
ORDER BY ordinal;

-- name: ListChunkTexts :many
SELECT id, ordinal, text, document_id, reproduced_work, reproduced_authors
FROM chunks
WHERE id = ANY($1::bigint[]);
