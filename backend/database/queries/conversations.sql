-- name: InsertConversation :one
INSERT INTO conversations (id, owner_subject)
VALUES ($1, $2)
RETURNING id, owner_subject, created_at, updated_at;

-- name: TouchConversation :exec
UPDATE conversations
SET updated_at = now()
WHERE id = $1 AND owner_subject = $2;

-- name: TouchConversationForResearch :exec
-- A research step writes into a conversation it reached through the job, so it
-- has the conversation id but not the owner.
UPDATE conversations
SET updated_at = now()
WHERE id = $1;

-- name: GetConversationByID :one
SELECT id, owner_subject, created_at, updated_at
FROM conversations
WHERE id = $1 AND owner_subject = $2;

-- name: ListConversations :many
SELECT c.id, c.owner_subject, c.created_at, c.updated_at,
  (c.archived_at IS NOT NULL)::bool AS archived,
  COALESCE((
    SELECT left(regexp_replace(m.content, '[[:space:]]+', ' ', 'g'), 80)
    FROM messages m
    WHERE m.conversation_id = c.id AND m.role = 'user'
    ORDER BY m.created_at ASC, m.id ASC
    LIMIT 1
  ), '')::text AS title
FROM conversations c
WHERE c.owner_subject = $1
ORDER BY c.updated_at DESC, c.id ASC
LIMIT $2;

-- name: SetConversationArchived :one
UPDATE conversations
SET archived_at = CASE WHEN sqlc.arg(archived)::bool THEN now() ELSE NULL END
WHERE id = sqlc.arg(id) AND owner_subject = sqlc.arg(owner_subject)
RETURNING id, (archived_at IS NOT NULL)::bool AS archived;

-- name: DeleteConversation :execrows
DELETE FROM conversations
WHERE id = $1 AND owner_subject = $2;

-- name: InsertMessage :one
INSERT INTO messages (id, conversation_id, role, content, kind, payload)
VALUES ($1, $2, $3, $4, sqlc.arg(kind), sqlc.narg(payload)::jsonb)
RETURNING id, conversation_id, role, content, model, provider, prompt_version,
  input_tokens, output_tokens, reasoning_tokens, cached_input_tokens, created_at;

-- name: ListMessagesByConversation :many
SELECT id, conversation_id, role, content, model, provider, prompt_version,
  input_tokens, output_tokens, reasoning_tokens, cached_input_tokens, created_at,
  kind, payload
FROM messages
WHERE conversation_id = $1
ORDER BY created_at ASC, (role = 'user') DESC, id ASC;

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

-- name: UpdateResearchPlanTurn :execrows
-- Rewrites the plan turn a job already wrote, so an edit is visible in the card
-- and survives a reload.
--
-- The card renders the stored payload, which is written once when the plan is
-- drafted. An edit that changed the job's plan and left the turn alone showed the
-- old questions back to the reader after a reload.
-- Scoped by job id rather than message id: the caller knows which job it edited,
-- and looking the message up by that job is one statement instead of two.
UPDATE messages
SET content = sqlc.arg(content)::text,
  payload = sqlc.arg(payload)::jsonb
WHERE conversation_id = sqlc.arg(conversation_id)::uuid
  AND kind = 'research_plan'
  AND payload->>'job_id' = sqlc.arg(job_id)::text;

-- name: ResearchReportTurnForJob :one
-- The report turn's current revision and how many citations it holds. A rewrite with a
-- higher revision replaces it even when it cites fewer sources.
SELECT m.payload->>'revision' AS revision, count(c.message_id)::int AS citations
FROM messages m
LEFT JOIN message_citations c ON c.message_id = m.id
WHERE m.conversation_id = sqlc.arg(conversation_id)::uuid
  AND m.kind = 'research_report'
  AND m.payload->>'job_id' = sqlc.arg(job_id)::text
GROUP BY m.id;

-- name: UpdateResearchReportTurn :one
-- Rewrites the report turn a job already wrote, so a review round updates the
-- reader's report instead of appending a second one below it.
--
-- The thread keeps one report per job: three review rounds showed three blocks,
-- and the reader could not tell which was the answer or whether the last was
-- better than the one before it.
UPDATE messages
SET content = sqlc.arg(content)::text,
  payload = sqlc.arg(payload)::jsonb
WHERE conversation_id = sqlc.arg(conversation_id)::uuid
  AND kind = 'research_report'
  AND payload->>'job_id' = sqlc.arg(job_id)::text
RETURNING id;

-- name: HighestCitationNumberExcludingJob :one
-- The highest citation number in a conversation, ignoring the report one job wrote.
-- A revision replaces that report, so its own old numbers must not raise the offset:
-- counting them renumbered a 44-source revision to start at [31] and left the first
-- thirty unused.
SELECT COALESCE(max(c.n), 0)::int AS n
FROM message_citations c
JOIN messages m ON m.id = c.message_id
WHERE m.conversation_id = sqlc.arg(conversation_id)::uuid
  AND NOT (m.kind = 'research_report' AND m.payload->>'job_id' = sqlc.arg(job_id)::text);

-- name: DeleteMessageCitations :exec
DELETE FROM message_citations WHERE message_id = $1;

-- name: InsertMessageCitation :exec
INSERT INTO message_citations (
  message_id, n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link,
  source_name, source_url, authors, source_link, reproduced_work, reproduced_authors, claim
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
);

-- name: ListCitationsByMessage :many
SELECT message_id, n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link,
  source_name, source_url, authors, source_link, reproduced_work, reproduced_authors, claim
FROM message_citations
WHERE message_id = $1
ORDER BY n ASC;
-- name: HighestCitationNumber :one
-- The largest citation number already used anywhere in a conversation.
--
-- Numbers are per conversation, not per answer. A reader following a citation
-- expects [4] to mean one passage for as long as the chat lasts, and a second
-- answer that restarts at [1] makes every earlier marker ambiguous. A new answer
-- starts from this value plus one.
SELECT COALESCE(max(c.n), 0)::int AS n
FROM message_citations c
JOIN messages m ON m.id = c.message_id
WHERE m.conversation_id = $1;
