-- name: UpsertWebSession :exec
INSERT INTO web_sessions (
  id, subject, access_token, access_token_expires_at,
  refresh_nonce, refresh_ciphertext, created_at, id_token
) VALUES (
  sqlc.arg(id), sqlc.arg(subject), sqlc.arg(access_token),
  sqlc.arg(access_token_expires_at), sqlc.arg(refresh_nonce),
  sqlc.arg(refresh_ciphertext), sqlc.arg(created_at), sqlc.arg(id_token)
)
ON CONFLICT (id) DO UPDATE SET
  access_token = EXCLUDED.access_token,
  access_token_expires_at = EXCLUDED.access_token_expires_at,
  refresh_nonce = EXCLUDED.refresh_nonce,
  refresh_ciphertext = EXCLUDED.refresh_ciphertext,
  id_token = CASE WHEN EXCLUDED.id_token = '' THEN web_sessions.id_token ELSE EXCLUDED.id_token END;

-- name: GetWebSession :one
SELECT id, subject, access_token, access_token_expires_at,
       refresh_nonce, refresh_ciphertext, created_at, id_token
FROM web_sessions
WHERE id = sqlc.arg(id);

-- name: DeleteWebSession :exec
DELETE FROM web_sessions WHERE id = sqlc.arg(id);

-- name: DeleteExpiredWebSessions :execrows
DELETE FROM web_sessions
WHERE created_at <= sqlc.arg(cutoff);
