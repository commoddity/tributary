-- name: CorpusFingerprint :one
-- Count and newest update together: a count alone misses an edit in place, and the newest
-- update alone misses a deletion. One text value, so the caller stores and compares it
-- without decoding a timestamp.
SELECT (count(*)::bigint::text || ':' ||
  COALESCE(to_char(max(updated_at) AT TIME ZONE 'UTC', 'YYYYMMDDHH24MISS'), 'none'))::text AS fingerprint
FROM documents;

-- name: InsertResearchSuggestion :exec
INSERT INTO research_suggestions (question, claim, fingerprint, method, works)
VALUES (sqlc.arg(question), sqlc.arg(claim), sqlc.arg(fingerprint), sqlc.arg(method), sqlc.arg(works)::text[]);

-- name: ListResearchSuggestions :many
-- Every pool for one corpus state, in question order so a reader who reloads twice sees the
-- same lists rather than reshuffled ones.
--
-- A comparison's works are joined back to the catalogue here rather than stored with the
-- suggestion: the author, year and kind are document facts that an edit in place would
-- otherwise leave stale on the example. The join takes one document per title, because two
-- works can share a title and a duplicated row would print the same work twice on the card.
-- `COALESCE` keeps a survey's or timeline's empty works as `[]` rather than NULL, which json
-- unmarshalling would refuse.
SELECT rs.id,
       rs.method,
       rs.question,
       COALESCE(rs.claim, '')::text AS claim,
       COALESCE(
         json_agg(json_build_object(
           'title', w.title,
           'authors', COALESCE(d.authors, '{}'::text[]),
           'year', COALESCE(date_part('year', d.published_at)::int, 0),
           'kind', COALESCE(d.kind, '')
         ) ORDER BY w.ord) FILTER (WHERE w.title IS NOT NULL),
         '[]'
       )::text AS works
FROM research_suggestions rs
LEFT JOIN LATERAL unnest(rs.works) WITH ORDINALITY AS w(title, ord) ON true
LEFT JOIN LATERAL (
  SELECT d.authors, d.kind, d.published_at
  FROM documents d
  WHERE d.title = w.title
  ORDER BY d.id
  LIMIT 1
) d ON true
WHERE rs.fingerprint = $1
GROUP BY rs.id, rs.method, rs.question, rs.claim
ORDER BY rs.method, rs.id;

-- name: DeleteResearchSuggestions :exec
-- One method's pool, so the refresher can fill a missing method without dropping the others.
DELETE FROM research_suggestions
WHERE fingerprint = sqlc.arg(fingerprint) AND method = sqlc.arg(method);

-- name: DeleteStaleResearchSuggestions :exec
DELETE FROM research_suggestions
WHERE fingerprint <> sqlc.arg(fingerprint);
