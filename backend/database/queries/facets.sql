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

-- name: FacetWorks :many
-- The catalogue a comparison draws its two works from: every kind, not only books, because
-- this corpus holds more articles than books. Ordered by title so a prompt built from it is
-- the same on two calls for the same corpus.
SELECT title, authors, date_part('year', published_at)::int AS year, kind
FROM documents
WHERE title <> '' AND published_at IS NOT NULL
ORDER BY title
LIMIT sqlc.arg(max_works)::int;
