-- +goose Up
ALTER TABLE instance_branding
  ADD COLUMN indexable boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE instance_branding
  DROP COLUMN IF EXISTS indexable;
