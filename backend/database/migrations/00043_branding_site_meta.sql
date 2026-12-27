-- +goose Up
ALTER TABLE instance_branding
  ADD COLUMN site_name text NOT NULL DEFAULT '',
  ADD COLUMN site_description text NOT NULL DEFAULT '',
  ADD COLUMN og_image bytea,
  ADD COLUMN og_content_type text;

-- +goose Down
ALTER TABLE instance_branding
  DROP COLUMN IF EXISTS og_content_type,
  DROP COLUMN IF EXISTS og_image,
  DROP COLUMN IF EXISTS site_description,
  DROP COLUMN IF EXISTS site_name;
