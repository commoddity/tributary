-- name: CorpusFingerprint :one
-- Count and newest update together: a count alone misses an edit in place, and the newest
-- update alone misses a deletion. One text value, so the caller stores and compares it
-- without decoding a timestamp.
SELECT (count(*)::bigint::text || ':' ||
  COALESCE(to_char(max(updated_at) AT TIME ZONE 'UTC', 'YYYYMMDDHH24MISS'), 'none'))::text AS fingerprint
FROM documents;

-- name: InsertResearchSuggestion :exec
INSERT INTO research_suggestions (question, fingerprint)
VALUES (sqlc.arg(question), sqlc.arg(fingerprint));

-- name: ListResearchSuggestions :many
-- The whole pool for one corpus state, in question order so a reader who reloads twice
-- sees the same list rather than a reshuffled one.
SELECT id, question
FROM research_suggestions
WHERE fingerprint = $1
ORDER BY id;

-- name: DeleteResearchSuggestions :exec
DELETE FROM research_suggestions
WHERE fingerprint <> sqlc.arg(fingerprint);
