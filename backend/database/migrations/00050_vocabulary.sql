-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS vocabulary_terms (
  id bigserial PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  term text NOT NULL,
  kind text NOT NULL CHECK (kind IN ('concept', 'period', 'actor', 'place', 'work')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS vocabulary_senses (
  id bigserial PRIMARY KEY,
  term_id bigint NOT NULL REFERENCES vocabulary_terms(id) ON DELETE CASCADE,
  label text NOT NULL,
  gloss text NOT NULL DEFAULT '',
  sense text NOT NULL DEFAULT '',
  period text NOT NULL DEFAULT '',
  disambiguation text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (term_id, label)
);

CREATE TABLE IF NOT EXISTS vocabulary_relations (
  id bigserial PRIMARY KEY,
  from_term_id bigint NOT NULL REFERENCES vocabulary_terms(id) ON DELETE CASCADE,
  predicate text NOT NULL CHECK (predicate IN ('contradicts', 'mediates', 'reproduces', 'determines', 'transforms_into', 'presupposes', 'expresses')),
  to_term_id bigint NOT NULL REFERENCES vocabulary_terms(id) ON DELETE CASCADE,
  why text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (from_term_id, predicate, to_term_id)
);

CREATE INDEX IF NOT EXISTS vocabulary_terms_term_idx ON vocabulary_terms USING gin (term gin_trgm_ops);
CREATE INDEX IF NOT EXISTS vocabulary_senses_term_idx ON vocabulary_senses (term_id);
CREATE INDEX IF NOT EXISTS vocabulary_relations_from_idx ON vocabulary_relations (from_term_id);
CREATE INDEX IF NOT EXISTS vocabulary_relations_to_idx ON vocabulary_relations (to_term_id);

-- +goose Down
DROP TABLE IF EXISTS vocabulary_relations;
DROP TABLE IF EXISTS vocabulary_senses;
DROP TABLE IF EXISTS vocabulary_terms;
