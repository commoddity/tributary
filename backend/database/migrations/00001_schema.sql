-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_search;

CREATE TABLE providers (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sources (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  provider_id bigint NOT NULL REFERENCES providers (id),
  external_id text NOT NULL,
  name text NOT NULL,
  url text NOT NULL,
  UNIQUE (provider_id, external_id)
);

CREATE TABLE documents (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  provider_id bigint NOT NULL REFERENCES providers (id),
  external_id text NOT NULL,
  kind text NOT NULL CHECK (kind IN (
    'article', 'podcast_episode', 'video', 'book', 'report', 'documentary', 'other'
  )),
  content_kind text NOT NULL CHECK (content_kind IN ('sections', 'segments')),
  title text NOT NULL,
  authors text[] NOT NULL DEFAULT '{}',
  source_id bigint NOT NULL REFERENCES sources (id),
  published_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,
  language text,
  canonical_url text,
  media_url text,
  duration_s integer,
  summary text,
  embedding_state text NOT NULL DEFAULT 'pending_embedding'
    CHECK (embedding_state IN ('pending_embedding', 'embedded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider_id, external_id)
);

CREATE TABLE sections (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  path text[] NOT NULL,
  title text NOT NULL,
  text text NOT NULL,
  start_char integer NOT NULL,
  end_char integer NOT NULL,
  UNIQUE (document_id, ordinal)
);

CREATE TABLE segments (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  start_ms bigint NOT NULL,
  end_ms bigint NOT NULL,
  speaker text,
  text text NOT NULL,
  words jsonb NOT NULL DEFAULT '[]',
  UNIQUE (document_id, ordinal),
  CHECK (start_ms < end_ms)
);

CREATE TABLE chunks (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  ordinal integer NOT NULL CHECK (ordinal >= 0),
  header text NOT NULL,
  text text NOT NULL,
  search_text text NOT NULL,
  token_count integer NOT NULL CHECK (token_count >= 0),
  content_hash text NOT NULL CHECK (content_hash ~ '^[0-9a-f]{64}$'),
  chunker_version text NOT NULL,
  section_path text[],
  section_index integer,
  start_char integer,
  end_char integer,
  start_ms bigint,
  end_ms bigint,
  segment_start integer,
  segment_end integer,
  UNIQUE (document_id, ordinal),
  CHECK (
    (
      section_index IS NOT NULL
      AND section_path IS NOT NULL
      AND start_char IS NOT NULL
      AND end_char IS NOT NULL
      AND start_ms IS NULL
      AND end_ms IS NULL
      AND segment_start IS NULL
      AND segment_end IS NULL
    )
    OR
    (
      section_index IS NULL
      AND section_path IS NULL
      AND start_char IS NULL
      AND end_char IS NULL
      AND start_ms IS NOT NULL
      AND end_ms IS NOT NULL
      AND start_ms < end_ms
      AND segment_start IS NOT NULL
      AND segment_end IS NOT NULL
      AND segment_start >= 0
      AND segment_end > segment_start
    )
  )
);

CREATE TABLE embedding_sets (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  model_id text NOT NULL,
  dimensions integer NOT NULL CHECK (dimensions = 1024),
  endpoint_label text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  active boolean NOT NULL DEFAULT false
);

CREATE UNIQUE INDEX embedding_sets_one_active ON embedding_sets (active) WHERE active;

CREATE TABLE chunk_embeddings (
  chunk_id bigint NOT NULL REFERENCES chunks (id) ON DELETE CASCADE,
  embedding_set_id bigint NOT NULL REFERENCES embedding_sets (id),
  embedding halfvec(1024) NOT NULL,
  PRIMARY KEY (chunk_id, embedding_set_id)
);

CREATE TABLE topics (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slug text NOT NULL UNIQUE,
  name text NOT NULL,
  category text NOT NULL
);

CREATE TABLE document_topics (
  document_id bigint NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  topic_id bigint NOT NULL REFERENCES topics (id),
  PRIMARY KEY (document_id, topic_id)
);

CREATE TABLE ingest_runs (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  status text NOT NULL
);

CREATE TABLE ingest_run_items (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  ingest_run_id bigint NOT NULL REFERENCES ingest_runs (id) ON DELETE CASCADE,
  provider_slug text NOT NULL,
  external_id text NOT NULL,
  document_id bigint REFERENCES documents (id) ON DELETE SET NULL,
  outcome text NOT NULL
);

-- BM25: id tiebreaker and search_text only. T12 replaces this index when it adds filters.
CREATE INDEX chunks_search_idx ON chunks
  USING paradedb (id, (search_text::pdb.simple('stemmer=english')));

-- HNSW m=16, ef_construction=64. After a bulk load, drop and rebuild with a raised
-- maintenance_work_mem. Compose shm_size must be at least that setting.
-- Filtered scans in F02 set hnsw.iterative_scan per query. This index does not.
CREATE INDEX chunk_embeddings_embedding_idx ON chunk_embeddings
  USING hnsw (embedding halfvec_cosine_ops)
  WITH (m = 16, ef_construction = 64);

-- +goose Down
DROP TABLE IF EXISTS ingest_run_items;
DROP TABLE IF EXISTS ingest_runs;
DROP TABLE IF EXISTS document_topics;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS chunk_embeddings;
DROP TABLE IF EXISTS embedding_sets;
DROP TABLE IF EXISTS chunks;
DROP TABLE IF EXISTS segments;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS sources;
DROP TABLE IF EXISTS providers;
DROP EXTENSION IF EXISTS pg_search;
DROP EXTENSION IF EXISTS vector;
