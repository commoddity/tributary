-- name: UpsertProviderKey :exec
INSERT INTO user_provider_keys (
  subject, provider, label, last4, key_hash, nonce, ciphertext
) VALUES (
  sqlc.arg(subject), sqlc.arg(provider), sqlc.arg(label), sqlc.arg(last4),
  sqlc.arg(key_hash), sqlc.arg(nonce), sqlc.arg(ciphertext)
)
ON CONFLICT (subject, provider) DO UPDATE SET
  provider = EXCLUDED.provider,
  label = EXCLUDED.label,
  last4 = EXCLUDED.last4,
  key_hash = EXCLUDED.key_hash,
  nonce = EXCLUDED.nonce,
  ciphertext = EXCLUDED.ciphertext,
  updated_at = now();

-- name: GetProviderKey :one
SELECT subject, provider, label, last4, key_hash, nonce, ciphertext, created_at, updated_at
FROM user_provider_keys
WHERE subject = sqlc.arg(subject)
  AND provider = sqlc.arg(provider);

-- name: GetProviderKeyMeta :one
SELECT provider, label, last4
FROM user_provider_keys
WHERE subject = sqlc.arg(subject)
  AND provider = sqlc.arg(provider);

-- name: ListProviderKeyMetas :many
SELECT subject, provider, label, last4
FROM user_provider_keys
WHERE subject = ANY(sqlc.arg(subjects)::text[]);

-- name: DeleteProviderKey :exec
DELETE FROM user_provider_keys
WHERE subject = sqlc.arg(subject)
  AND provider = sqlc.arg(provider);
