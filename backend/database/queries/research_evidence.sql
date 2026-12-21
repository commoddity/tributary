-- name: UpsertResearchEvidence :exec
INSERT INTO research_evidence (
  job_id, sub_question_id, chunk_id, document_id, quote, note, locator,
  title, kind, source_name, authors, published_at, deep_link, source_link,
  section_path, truncated, reproduced_work, reproduced_authors
) VALUES (
  sqlc.arg(job_id), sqlc.arg(sub_question_id), sqlc.arg(chunk_id),
  sqlc.arg(document_id), sqlc.arg(quote), sqlc.arg(note),
  sqlc.arg(locator)::jsonb,
  sqlc.arg(title), sqlc.arg(kind), sqlc.arg(source_name), sqlc.arg(authors),
  sqlc.narg(published_at), sqlc.arg(deep_link), sqlc.arg(source_link),
  sqlc.arg(section_path), sqlc.arg(truncated),
  sqlc.arg(reproduced_work), sqlc.arg(reproduced_authors)
)
ON CONFLICT (job_id, sub_question_id, chunk_id) DO UPDATE SET
  quote = EXCLUDED.quote,
  note = EXCLUDED.note,
  locator = EXCLUDED.locator,
  title = EXCLUDED.title,
  kind = EXCLUDED.kind,
  source_name = EXCLUDED.source_name,
  authors = EXCLUDED.authors,
  published_at = EXCLUDED.published_at,
  deep_link = EXCLUDED.deep_link,
  source_link = EXCLUDED.source_link,
  section_path = EXCLUDED.section_path,
  truncated = EXCLUDED.truncated,
  reproduced_work = EXCLUDED.reproduced_work,
  reproduced_authors = EXCLUDED.reproduced_authors;

-- name: FinishResearchHarvest :exec
INSERT INTO research_harvests (job_id, sub_question_id, signature, kept, dropped)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (job_id, sub_question_id) DO UPDATE SET
  signature = EXCLUDED.signature,
  kept = EXCLUDED.kept,
  dropped = EXCLUDED.dropped,
  finished_at = now();

-- name: ListFinishedHarvests :many
SELECT sub_question_id, signature FROM research_harvests WHERE job_id = $1 ORDER BY sub_question_id;

-- name: CountResearchEvidence :one
SELECT count(*)::bigint AS n FROM research_evidence WHERE job_id = $1;

-- name: ListResearchEvidence :many
SELECT chunk_id, document_id, quote, note, title, kind, source_name, authors,
  published_at, deep_link, source_link, section_path, truncated, sub_question_id,
  locator, reproduced_work, reproduced_authors
FROM research_evidence
WHERE job_id = $1
ORDER BY sub_question_id, chunk_id;
