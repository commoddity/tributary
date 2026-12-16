-- +goose Up
-- A citation card names the claim the passage was quoted for, built on the
-- server from the evidence note or the verified sentence around the marker.
ALTER TABLE message_citations
  ADD COLUMN claim text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE message_citations
  DROP COLUMN claim;
