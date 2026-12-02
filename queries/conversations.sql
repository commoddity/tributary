-- name: InsertConversation :one
INSERT INTO conversations (id, owner_subject)
VALUES ($1, $2)
RETURNING id, owner_subject, created_at, updated_at;

-- name: TouchConversation :exec
UPDATE conversations
SET updated_at = now()
WHERE id = $1 AND owner_subject = $2;

-- name: GetConversationByID :one
SELECT id, owner_subject, created_at, updated_at
FROM conversations
WHERE id = $1 AND owner_subject = $2;

-- name: ListConversations :many
SELECT id, owner_subject, created_at, updated_at
FROM conversations
WHERE owner_subject = $1
ORDER BY updated_at DESC, id ASC
LIMIT $2;

-- name: InsertMessage :one
INSERT INTO messages (id, conversation_id, role, content)
VALUES ($1, $2, $3, $4)
RETURNING id, conversation_id, role, content, model, provider, prompt_version,
  input_tokens, output_tokens, reasoning_tokens, cached_input_tokens, created_at;

-- name: UpdateAssistantMessage :exec
UPDATE messages
SET content = $2,
  model = $3,
  provider = $4,
  prompt_version = $5,
  input_tokens = $6,
  output_tokens = $7,
  reasoning_tokens = $8,
  cached_input_tokens = $9
WHERE id = $1;

-- name: DeleteMessageCitations :exec
DELETE FROM message_citations WHERE message_id = $1;

-- name: InsertMessageCitation :exec
INSERT INTO message_citations (
  message_id, n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
);

-- name: ListMessagesByConversation :many
SELECT id, conversation_id, role, content, model, provider, prompt_version,
  input_tokens, output_tokens, reasoning_tokens, cached_input_tokens, created_at
FROM messages
WHERE conversation_id = $1
ORDER BY created_at ASC, id ASC;

-- name: ListCitationsByMessage :many
SELECT message_id, n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link
FROM message_citations
WHERE message_id = $1
ORDER BY n ASC;