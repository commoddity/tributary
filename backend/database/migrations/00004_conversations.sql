-- +goose Up
CREATE TABLE conversations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_subject text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE messages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
  role text NOT NULL CHECK (role IN ('user', 'assistant')),
  content text NOT NULL DEFAULT '',
  model text,
  provider text,
  prompt_version text,
  input_tokens integer NOT NULL DEFAULT 0,
  output_tokens integer NOT NULL DEFAULT 0,
  reasoning_tokens integer NOT NULL DEFAULT 0,
  cached_input_tokens integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE message_citations (
  message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
  n integer NOT NULL CHECK (n >= 1),
  chunk_id bigint NOT NULL,
  document_id bigint NOT NULL,
  title text NOT NULL,
  kind text NOT NULL,
  source text NOT NULL,
  published_at timestamptz,
  quote text NOT NULL,
  locator jsonb NOT NULL DEFAULT '{}',
  deep_link text NOT NULL DEFAULT '',
  PRIMARY KEY (message_id, n)
);

CREATE INDEX conversations_owner_updated_idx ON conversations (owner_subject, updated_at DESC);

-- +goose Down
DROP TABLE IF EXISTS message_citations;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
