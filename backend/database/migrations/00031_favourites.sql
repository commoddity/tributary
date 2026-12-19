-- +goose Up
CREATE TABLE favourites (
  owner_subject text NOT NULL,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (owner_subject, document_id)
);

CREATE INDEX favourites_owner_created_idx ON favourites (owner_subject, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS favourites;
