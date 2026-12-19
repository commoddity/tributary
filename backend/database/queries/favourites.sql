-- name: ListDocumentsBrowse :many
SELECT d.id,
  d.title,
  d.authors,
  d.kind,
  COALESCE(s.name, '')::text AS source_name,
  d.published_at,
  d.date_precision,
  COALESCE(d.canonical_url, '')::text AS canonical_url,
  COALESCE(d.media_url, '')::text AS media_url,
  count(*) OVER ()::bigint AS total_matched
FROM documents d
LEFT JOIN sources s ON s.id = d.source_id
WHERE d.published_at IS NOT NULL
  AND (
    sqlc.arg(q)::text = ''
    OR d.title ILIKE '%' || sqlc.arg(q)::text || '%'
    OR array_to_string(d.authors, ' ') ILIKE '%' || sqlc.arg(q)::text || '%'
    OR COALESCE(s.name, '') ILIKE '%' || sqlc.arg(q)::text || '%'
    OR EXISTS (
      SELECT 1
      FROM document_topics dt
      JOIN topics t ON t.id = dt.topic_id
      WHERE dt.document_id = d.id
        AND (t.name ILIKE '%' || sqlc.arg(q)::text || '%'
             OR t.slug ILIKE '%' || sqlc.arg(q)::text || '%')
    )
  )
  AND (COALESCE(cardinality(sqlc.arg(kinds)::text[]), 0) = 0 OR d.kind = ANY(sqlc.arg(kinds)::text[]))
ORDER BY
  CASE WHEN sqlc.arg(sort)::text = 'author' THEN lower(array_to_string(d.authors, ' ')) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'publication' THEN lower(COALESCE(s.name, '')) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'title' THEN lower(d.title) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'date_asc' THEN d.published_at END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'date_desc' THEN d.published_at END DESC NULLS LAST,
  d.published_at DESC NULLS LAST,
  d.id DESC
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: ListFavourites :many
SELECT d.id,
  d.title,
  d.authors,
  d.kind,
  COALESCE(s.name, '')::text AS source_name,
  d.published_at,
  d.date_precision,
  COALESCE(d.canonical_url, '')::text AS canonical_url,
  COALESCE(d.media_url, '')::text AS media_url,
  f.created_at AS favourited_at
FROM favourites f
JOIN documents d ON d.id = f.document_id
LEFT JOIN sources s ON s.id = d.source_id
WHERE f.owner_subject = sqlc.arg(owner_subject)::text
ORDER BY
  CASE WHEN sqlc.arg(sort)::text = 'author' THEN lower(array_to_string(d.authors, ' ')) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'publication' THEN lower(COALESCE(s.name, '')) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'title' THEN lower(d.title) END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'date_asc' THEN d.published_at END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'date_desc' THEN d.published_at END DESC NULLS LAST,
  f.created_at DESC,
  d.id DESC
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountFavourites :one
SELECT count(*)::bigint FROM favourites WHERE owner_subject = sqlc.arg(owner_subject)::text;

-- name: AddFavourite :execrows
INSERT INTO favourites (owner_subject, document_id)
VALUES (sqlc.arg(owner_subject)::text, sqlc.arg(document_id)::bigint)
ON CONFLICT (owner_subject, document_id) DO NOTHING;

-- name: RemoveFavourite :execrows
DELETE FROM favourites
WHERE owner_subject = sqlc.arg(owner_subject)::text
  AND document_id = sqlc.arg(document_id)::bigint;
