-- +goose Up
ALTER TABLE sections
  ADD COLUMN paragraph_starts jsonb;

-- +goose Down
ALTER TABLE sections
  DROP COLUMN paragraph_starts;
