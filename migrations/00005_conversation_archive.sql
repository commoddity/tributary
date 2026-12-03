-- +goose Up
ALTER TABLE conversations ADD COLUMN archived_at timestamptz;

CREATE INDEX conversations_owner_archived_idx ON conversations (owner_subject, archived_at, updated_at DESC);

-- +goose Down
DROP INDEX IF EXISTS conversations_owner_archived_idx;

ALTER TABLE conversations DROP COLUMN IF EXISTS archived_at;
