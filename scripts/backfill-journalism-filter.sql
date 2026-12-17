-- Backfill documents.is_journalism from a provider's marked export ids.
-- Usage: psql "$TRIBUTARY_DB_URL" -v provider_slug=<slug> -v marked_ids=1,2 \
--   -v dry_run=off -f scripts/backfill-journalism-filter.sql (dry run by default)

\if :{?dry_run}
\else
  \set dry_run on
\endif

\if :{?provider_slug}
\else
  \echo 'ERROR: pass -v provider_slug=<slug>'
  \quit
\endif

\if :{?marked_ids}
\else
  \echo 'ERROR: pass -v marked_ids=1,2,3'
  \quit
\endif

BEGIN;

CREATE TEMP TABLE marked (external_id text PRIMARY KEY) ON COMMIT DROP;

INSERT INTO marked (external_id)
SELECT btrim(x)
FROM unnest(string_to_array(:'marked_ids', ',')) AS x
WHERE btrim(x) <> '';

CREATE TEMP TABLE affected ON COMMIT DROP AS
SELECT d.id AS document_id
FROM documents d
JOIN providers p ON p.id = d.provider_id
JOIN marked m ON m.external_id = d.external_id
WHERE p.slug = :'provider_slug'
  AND d.is_journalism = false;

\if :dry_run
  \echo '--- dry run: nothing will be written ---'
  SELECT
    (SELECT count(*) FROM marked) AS marked_ids,
    (SELECT count(*) FROM affected) AS documents_to_mark,
    (SELECT count(*) FROM chunks c JOIN affected a ON a.document_id = c.document_id) AS chunks_to_mark,
    (SELECT count(*) FROM chunk_embeddings e
       JOIN chunks c ON c.id = e.chunk_id
       JOIN affected a ON a.document_id = c.document_id) AS embeddings_to_mark;

  SELECT d.external_id, d.title
  FROM documents d
  JOIN affected a ON a.document_id = d.id
  ORDER BY d.id
  LIMIT 15;

  ROLLBACK;
\else
  UPDATE documents d
  SET is_journalism = true
  FROM affected a
  WHERE d.id = a.document_id;

  UPDATE chunks c
  SET filter_journalism = true
  FROM affected a
  WHERE c.document_id = a.document_id;

  UPDATE chunk_embeddings e
  SET filter_journalism = true
  FROM chunks c
  JOIN affected a ON a.document_id = c.document_id
  WHERE e.chunk_id = c.id;

  SELECT
    (SELECT count(*) FROM affected) AS documents_marked,
    (SELECT count(*) FROM chunks c JOIN affected a ON a.document_id = c.document_id) AS chunks_marked,
    (SELECT count(*) FROM chunk_embeddings e
       JOIN chunks c ON c.id = e.chunk_id
       JOIN affected a ON a.document_id = c.document_id) AS embeddings_marked;

  COMMIT;
\endif
