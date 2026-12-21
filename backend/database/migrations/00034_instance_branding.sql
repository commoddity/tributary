-- +goose Up
CREATE TABLE instance_branding (
  id smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  full_logo bytea NOT NULL,
  full_content_type text NOT NULL,
  icon_logo bytea NOT NULL,
  icon_content_type text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS instance_branding;
