-- name: UpsertVocabularyTerm :one
INSERT INTO vocabulary_terms (slug, term, kind)
VALUES (sqlc.arg(slug), sqlc.arg(term), sqlc.arg(kind))
ON CONFLICT (slug) DO UPDATE SET
  term = EXCLUDED.term,
  kind = EXCLUDED.kind,
  updated_at = now()
RETURNING id, slug, term, kind;

-- name: DeleteVocabularySenses :exec
DELETE FROM vocabulary_senses WHERE term_id = sqlc.arg(term_id);

-- name: InsertVocabularySense :exec
INSERT INTO vocabulary_senses (term_id, label, gloss, sense, period, disambiguation)
VALUES (
  sqlc.arg(term_id), sqlc.arg(label), sqlc.arg(gloss), sqlc.arg(sense),
  sqlc.arg(period), sqlc.arg(disambiguation)
);

-- name: DeleteVocabularyRelations :exec
DELETE FROM vocabulary_relations WHERE from_term_id = sqlc.arg(from_term_id);

-- name: InsertVocabularyRelation :exec
INSERT INTO vocabulary_relations (from_term_id, predicate, to_term_id, why)
VALUES (
  sqlc.arg(from_term_id), sqlc.arg(predicate), sqlc.arg(to_term_id), sqlc.arg(why)
)
ON CONFLICT (from_term_id, predicate, to_term_id) DO UPDATE SET
  why = EXCLUDED.why;

-- name: GetVocabularyTermBySlug :one
SELECT id, slug, term, kind FROM vocabulary_terms WHERE slug = sqlc.arg(slug);

-- name: ListVocabularyTerms :many
SELECT id, slug, term, kind FROM vocabulary_terms ORDER BY slug;

-- name: ListVocabularySenses :many
SELECT id, term_id, label, gloss, sense, period, disambiguation
FROM vocabulary_senses
ORDER BY term_id, label;

-- name: ListVocabularyRelations :many
SELECT id, from_term_id, predicate, to_term_id, why
FROM vocabulary_relations
ORDER BY id;

-- name: MatchVocabularyTerms :many
SELECT t.id, t.slug, t.term, t.kind,
  GREATEST(
    COALESCE((
      SELECT MAX(similarity(lower(t.term), token))
      FROM unnest(sqlc.arg(tokens)::text[]) AS token
    ), 0.0),
    CASE WHEN EXISTS (
      SELECT 1 FROM unnest(sqlc.arg(tokens)::text[]) AS token
      WHERE lower(t.term) = token OR lower(sqlc.arg(query)) LIKE '%' || lower(t.term) || '%'
    ) THEN 1.0 ELSE 0.0 END
  )::float8 AS score
FROM vocabulary_terms t
WHERE lower(sqlc.arg(query)) LIKE '%' || lower(t.term) || '%'
   OR EXISTS (
     SELECT 1 FROM unnest(sqlc.arg(tokens)::text[]) AS token
     WHERE similarity(lower(t.term), token) >= 0.6
   )
   OR EXISTS (
     SELECT 1 FROM vocabulary_senses s
     WHERE s.term_id = t.id
       AND EXISTS (
         SELECT 1 FROM unnest(sqlc.arg(tokens)::text[]) AS token
         WHERE lower(s.sense) LIKE '%' || token || '%'
            OR similarity(lower(s.sense), token) >= 0.6
       )
   )
ORDER BY score DESC, t.slug
LIMIT sqlc.arg(limit_count);

-- name: VocabularySensesForTerms :many
SELECT id, term_id, label, gloss, sense, period, disambiguation
FROM vocabulary_senses
WHERE term_id = ANY(sqlc.arg(term_ids)::bigint[])
ORDER BY term_id, label;

-- name: VocabularyRelationsForTerms :many
SELECT id, from_term_id, predicate, to_term_id, why
FROM vocabulary_relations
WHERE from_term_id = ANY(sqlc.arg(term_ids)::bigint[])
   OR to_term_id = ANY(sqlc.arg(term_ids)::bigint[])
ORDER BY id;
