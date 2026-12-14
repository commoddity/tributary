-- name: CountDocuments :one
SELECT count(*)::bigint FROM documents;

-- name: CountDocumentsByProvider :one
SELECT count(*)::bigint
FROM documents d
JOIN providers p ON p.id = d.provider_id
WHERE p.slug = $1;

-- name: FacetTopics :many
SELECT t.slug, t.name, t.category, count(DISTINCT d.id)::bigint AS document_count
FROM topics t
JOIN document_topics dt ON dt.topic_id = t.id
JOIN documents d ON d.id = dt.document_id
GROUP BY t.slug, t.id, t.name, t.category
ORDER BY t.slug, t.id;

-- name: FacetSources :many
SELECT s.external_id, s.name, count(DISTINCT d.id)::bigint AS document_count
FROM sources s
JOIN documents d ON d.source_id = s.id
GROUP BY s.external_id, s.id, s.name
ORDER BY s.external_id, s.id;

-- name: FacetKinds :many
SELECT kind, count(*)::bigint AS document_count
FROM documents
GROUP BY kind
ORDER BY kind;

-- name: FacetMonths :many
SELECT to_char(date_trunc('month', published_at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month,
       count(*)::bigint AS document_count
FROM documents
GROUP BY to_char(date_trunc('month', published_at AT TIME ZONE 'UTC'), 'YYYY-MM')
ORDER BY month;

-- name: FacetAuthors :many
-- The people behind the corpus, most prolific first.
--
-- `::text` is load-bearing: without it sqlc types the unnested column as `interface{}`.
SELECT author::text AS name, count(*)::bigint AS document_count
FROM documents, unnest(authors) AS author
WHERE author <> ''
GROUP BY author
ORDER BY document_count DESC, author;

-- name: FacetFoundational :many
-- The oldest works, with who wrote them. Age is the only selection: naming a canon in the
-- source would pin it, and a different corpus has a different set of old books.
SELECT title, authors, date_part('year', published_at)::int AS year
FROM documents
WHERE kind = 'book' AND title <> '' AND published_at IS NOT NULL
ORDER BY published_at ASC;

-- name: FacetWorkCatalogue :many
-- Every work a comparison could name, with its one-line summary where the corpus records
-- one. The whole catalogue rather than a capped page: the caller samples across kinds, and a
-- SQL LIMIT ordered by title is what silently made this the 'A' section of the shelf, where
-- 87 titles begin with "A ". A work with no summary stays nameable; the writer simply has
-- less to judge it by.
SELECT title,
       authors,
       left(coalesce(summary, ''), 120)::text AS summary,
       date_part('year', published_at)::int AS year,
       kind
FROM documents
WHERE title <> '' AND published_at IS NOT NULL
ORDER BY kind, title, id;
