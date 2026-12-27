-- +goose Up
ALTER TABLE instance_branding
  ADD COLUMN favicon_logo bytea,
  ADD COLUMN favicon_content_type text;

-- +goose Down
ALTER TABLE instance_branding
  DROP COLUMN IF EXISTS favicon_content_type,
  DROP COLUMN IF EXISTS favicon_logo;
