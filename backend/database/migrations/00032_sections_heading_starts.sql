-- +goose Up
ALTER TABLE sections
  ADD COLUMN heading_starts jsonb;

-- +goose Down
ALTER TABLE sections
  DROP COLUMN heading_starts;
