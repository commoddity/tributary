-- name: InsertBalanceSample :exec
INSERT INTO provider_balance_samples (provider, subject, remaining_usd, source, read_at)
VALUES (
  sqlc.arg(provider), sqlc.arg(subject), sqlc.arg(remaining_usd),
  sqlc.arg(source), sqlc.arg(read_at)
);

-- name: LatestBalanceSample :one
SELECT provider, subject, remaining_usd, source, read_at
FROM provider_balance_samples
WHERE provider = sqlc.arg(provider)
  AND subject = sqlc.arg(subject)
ORDER BY read_at DESC
LIMIT 1;

-- name: BalanceSampleAtOrBefore :one
SELECT provider, subject, remaining_usd, source, read_at
FROM provider_balance_samples
WHERE provider = sqlc.arg(provider)
  AND subject = sqlc.arg(subject)
  AND read_at <= sqlc.arg(before)
ORDER BY read_at DESC
LIMIT 1;

-- name: LatestBalanceSamples :many
SELECT DISTINCT ON (provider, subject)
  provider, subject, remaining_usd, source, read_at
FROM provider_balance_samples
WHERE provider = sqlc.arg(provider)
  AND subject = ANY(sqlc.arg(subjects)::text[])
ORDER BY provider, subject, read_at DESC;

-- name: PruneBalanceSamples :execrows
DELETE FROM provider_balance_samples
WHERE read_at < sqlc.arg(before);

-- name: KeyedSubjects :many
SELECT subject
FROM user_provider_keys
WHERE provider = sqlc.arg(provider)
ORDER BY subject;
