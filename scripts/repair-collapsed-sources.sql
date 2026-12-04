-- Repair documents whose source row absorbed another publication.
--
-- Cause: the export sends one provider-wide `source.id` while the publication
-- lives in `source.name`. Before the importer learned to key a source by its
-- name, every document collided onto a single `sources` row, whose `name` was
-- then last-writer-wins — so thousands of documents from dozens of publications
-- display as whichever one was written last.
--
-- This resolves each affected document from evidence it carries itself: the
-- host of its `canonical_url`. It never guesses from a title, and it leaves a
-- document alone when its host matches no source row and none can be derived.
--
-- Idempotent: a second run finds nothing to do, because the documents it fixed
-- no longer point at the collapsed row.
--
-- Usage (the collapsed row's id is discovered, never hardcoded):
--   psql -v ON_ERROR_STOP=1 -f repair-collapsed-sources.sql
--   psql -v ON_ERROR_STOP=1 -v dry_run=off -f repair-collapsed-sources.sql
--
-- The dry run is the default when `dry_run` is not set. Only the explicit
-- `-v dry_run=off` writes.

\if :{?dry_run}
\else
  \set dry_run on
\endif

BEGIN;

-- 0a. The collapsed source row is found by evidence, not by size: a row is
--     collapsed when most of its documents' canonical hosts do not match its
--     own url host. Size alone is not a signal — after a repair the largest row
--     is simply a large publisher — so this guard makes the script a no-op on
--     healthy data instead of "fixing" the biggest publication.
CREATE TEMP TABLE collapsed ON COMMIT DROP AS
SELECT s.id AS source_id, s.provider_id, s.external_id, stats.total, stats.mismatched
FROM sources s
JOIN (
  SELECT
    d.source_id,
    count(*) AS total,
    count(*) FILTER (
      WHERE d.canonical_url <> ''
        AND lower(split_part(split_part(d.canonical_url, '://', 2), '/', 1))
            <> lower(split_part(split_part(s.url, '://', 2), '/', 1))
    ) AS mismatched
  FROM documents d
  JOIN sources s ON s.id = d.source_id
  GROUP BY d.source_id
) stats ON stats.source_id = s.id
WHERE stats.total >= 50
  AND stats.mismatched * 2 > stats.total
ORDER BY stats.mismatched DESC
LIMIT 1;


-- 0. What would move, resolved from the document's own canonical host.
CREATE TEMP TABLE target ON COMMIT DROP AS
SELECT
  d.id AS document_id,
  lower(split_part(split_part(d.canonical_url, '://', 2), '/', 1)) AS host,
  (
    SELECT s.id FROM sources s
    WHERE lower(split_part(split_part(s.url, '://', 2), '/', 1))
        = lower(split_part(split_part(d.canonical_url, '://', 2), '/', 1))
    ORDER BY (s.id <> (SELECT source_id FROM collapsed)), s.id
    LIMIT 1
  ) AS source_id
FROM documents d
WHERE d.source_id = (SELECT source_id FROM collapsed)
  AND d.canonical_url <> '';

\if :dry_run
  \echo '--- dry run: nothing will be written ---'
  SELECT
    count(*) FILTER (WHERE source_id IS NOT NULL) AS documents_to_repoint,
    count(*) FILTER (WHERE source_id IS NULL)     AS documents_with_no_source,
    count(DISTINCT host) FILTER (WHERE source_id IS NULL) AS hosts_missing_a_source_row
  FROM target;

  SELECT host, count(*) AS documents
  FROM target WHERE source_id IS NULL GROUP BY host ORDER BY 2 DESC LIMIT 15;

  ROLLBACK;
\else
  -- 1. One source row per host that has none yet. The id is the slug the
  --    importer itself would derive from that name, so a future import of the
  --    same publication resolves to this row rather than creating a second.
  INSERT INTO sources (provider_id, external_id, name, url)
  SELECT DISTINCT
    p.id,
    trim(both '-' from regexp_replace(lower(t.host), '[^a-z0-9]+', '-', 'g')),
    t.host,
    'https://' || t.host
  FROM target t
  JOIN providers p ON p.id = (SELECT provider_id FROM collapsed)
  WHERE t.source_id IS NULL
    AND trim(both '-' from regexp_replace(lower(t.host), '[^a-z0-9]+', '-', 'g')) <> ''
  ON CONFLICT (provider_id, external_id) DO NOTHING;

  -- 2. Re-resolve now that the missing rows exist.
  UPDATE target t
  SET source_id = (
    SELECT s.id FROM sources s
    WHERE lower(split_part(split_part(s.url, '://', 2), '/', 1)) = t.host
    ORDER BY (s.id <> (SELECT source_id FROM collapsed)), s.id
    LIMIT 1
  )
  WHERE t.source_id IS NULL;

  -- 3. Re-point the documents.
  UPDATE documents d
  SET source_id = t.source_id
  FROM target t
  WHERE d.id = t.document_id
    AND t.source_id IS NOT NULL
    AND t.source_id <> d.source_id;

  -- 4. chunks/chunk_embeddings carry a denormalised copy of the source; refresh
  --    it for the documents that moved, or a source filter still matches the
  --    wrong publication.
  UPDATE chunks c SET
    filter_kind = d.kind,
    filter_published_at = d.published_at,
    filter_language = COALESCE(d.language, ''),
    filter_source = s.external_id,
    filter_provider = p.slug,
    filter_topics = COALESCE((
      SELECT array_agg(tp.slug ORDER BY tp.slug)
      FROM document_topics dt JOIN topics tp ON tp.id = dt.topic_id
      WHERE dt.document_id = d.id
    ), '{}')
  FROM documents d
  JOIN sources s ON s.id = d.source_id
  JOIN providers p ON p.id = d.provider_id
  WHERE c.document_id = d.id
    AND d.id IN (SELECT document_id FROM target);

  UPDATE chunk_embeddings e SET
    filter_kind = c.filter_kind,
    filter_published_at = c.filter_published_at,
    filter_language = c.filter_language,
    filter_source = c.filter_source,
    filter_provider = c.filter_provider
  FROM chunks c
  WHERE e.chunk_id = c.id
    AND c.document_id IN (SELECT document_id FROM target);

  SELECT
    (SELECT count(*) FROM target WHERE source_id IS NOT NULL) AS documents_repointed,
    (SELECT count(*) FROM documents WHERE source_id = (SELECT source_id FROM collapsed)) AS remaining_under_collapsed,
    (SELECT count(*) FROM sources) AS sources_total;

  COMMIT;
\endif
