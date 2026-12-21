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
WHERE published_at IS NOT NULL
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
-- Every work a comparison could name, with its topics, summary and the section
-- headings it is actually organised around. The whole catalogue rather than a capped
-- page: the caller samples across kinds, and a SQL LIMIT ordered by title is what
-- silently made this the 'A' section of the shelf, where 87 titles begin with "A ".
SELECT d.id,
       d.title,
       d.authors,
       COALESCE(string_agg(DISTINCT t.slug, ',' ORDER BY t.slug), '')::text AS topics,
       left(coalesce(d.summary, ''), 120)::text AS summary,
       date_part('year', d.published_at)::int AS year,
       d.kind,
       COALESCE((
           SELECT string_agg(DISTINCT sp, '|')
           FROM (
               SELECT array_to_string(c.section_path, ' › ') AS sp
               FROM chunks c
               WHERE c.document_id = d.id
                 AND coalesce(array_length(c.section_path, 1), 0) > 0
               ORDER BY c.ordinal
               LIMIT 8
           ) sections
       ), '')::text AS sections
FROM documents d
LEFT JOIN document_topics dt ON dt.document_id = d.id
LEFT JOIN topics t ON t.id = dt.topic_id
WHERE d.title <> '' AND d.published_at IS NOT NULL
GROUP BY d.id, d.title, d.authors, d.summary, d.published_at, d.kind
ORDER BY d.kind, d.title, d.id;

-- name: CountChunks :one
SELECT count(*)::bigint FROM chunks;

-- name: CountEmbeddedChunks :one
SELECT count(*)::bigint
FROM chunk_embeddings e
JOIN embedding_sets s ON s.id = e.embedding_set_id
WHERE s.active;

-- name: CountPendingEmbeddingDocuments :one
SELECT count(*)::bigint FROM documents WHERE embedding_state = 'pending_embedding';

-- name: DatabaseSizeBytes :one
SELECT pg_database_size(current_database())::bigint;

-- name: CountJournalismDocuments :one
SELECT count(*)::bigint FROM documents WHERE is_journalism;
