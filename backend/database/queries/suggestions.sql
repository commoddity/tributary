-- name: CorpusFingerprint :one
-- Count and newest update together: a count alone misses an edit in place, and the newest
-- update alone misses a deletion. One text value, so the caller stores and compares it
-- without decoding a timestamp.
SELECT (count(*)::bigint::text || ':' ||
  COALESCE(to_char(max(updated_at) AT TIME ZONE 'UTC', 'YYYYMMDDHH24MISS'), 'none'))::text AS fingerprint
FROM documents;

-- name: InsertResearchSuggestion :exec
INSERT INTO research_suggestions (question, fingerprint, method, works)
VALUES (sqlc.arg(question), sqlc.arg(fingerprint), sqlc.arg(method), sqlc.arg(works)::text[]);

-- name: ListResearchSuggestions :many
-- Every pool for one corpus state, in question order so a reader who reloads twice sees the
-- same lists rather than reshuffled ones.
SELECT id, method, question, works
FROM research_suggestions
WHERE fingerprint = $1
ORDER BY method, id;

-- name: DeleteResearchSuggestions :exec
-- One method's pool, so the refresher can fill a missing method without dropping the others.
DELETE FROM research_suggestions
WHERE fingerprint = sqlc.arg(fingerprint) AND method = sqlc.arg(method);

-- name: DeleteStaleResearchSuggestions :exec
DELETE FROM research_suggestions
WHERE fingerprint <> sqlc.arg(fingerprint);
