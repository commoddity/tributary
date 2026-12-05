-- +goose Up
-- A research run belongs to a conversation, so the plan, its progress and the
-- report are turns in the same thread rather than a separate screen.
ALTER TABLE research_jobs
  ADD COLUMN IF NOT EXISTS conversation_id uuid REFERENCES conversations (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS research_jobs_conversation_idx
  ON research_jobs (conversation_id, created_at DESC)
  WHERE conversation_id IS NOT NULL;

-- A message is no longer only chat prose. `kind` says what the turn is and
-- `payload` carries the structured part the chat view renders: a plan, a
-- report, or nothing for ordinary chat.
ALTER TABLE messages
  ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'chat',
  ADD COLUMN IF NOT EXISTS payload jsonb;

ALTER TABLE messages
  DROP CONSTRAINT IF EXISTS messages_kind_check;

ALTER TABLE messages
  ADD CONSTRAINT messages_kind_check
  CHECK (kind IN ('chat', 'research_plan', 'research_progress', 'research_report'));

-- +goose Down
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_kind_check;
ALTER TABLE messages DROP COLUMN IF EXISTS payload, DROP COLUMN IF EXISTS kind;
DROP INDEX IF EXISTS research_jobs_conversation_idx;
ALTER TABLE research_jobs DROP COLUMN IF EXISTS conversation_id;
