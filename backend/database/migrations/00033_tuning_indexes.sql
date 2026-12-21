-- +goose Up
-- Indexes for the measured production workload: the suggestions join matches
-- documents by exact title, filtered vector queries filter on embedding_set_id
-- alone, and the corpus fingerprint reads max(updated_at). The autovacuum
-- scale factors address dead-tuple accumulation on the largest tables.
CREATE INDEX IF NOT EXISTS documents_title_idx ON documents (title);
CREATE INDEX IF NOT EXISTS chunk_embeddings_embedding_set_idx ON chunk_embeddings (embedding_set_id);
CREATE INDEX IF NOT EXISTS documents_updated_at_idx ON documents (updated_at DESC);

ALTER TABLE documents SET (autovacuum_vacuum_scale_factor = 0.05, autovacuum_analyze_scale_factor = 0.05);
ALTER TABLE document_topics SET (autovacuum_vacuum_scale_factor = 0.05, autovacuum_analyze_scale_factor = 0.05);

-- +goose Down
ALTER TABLE document_topics RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);
ALTER TABLE documents RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);
DROP INDEX IF EXISTS documents_updated_at_idx;
DROP INDEX IF EXISTS chunk_embeddings_embedding_set_idx;
DROP INDEX IF EXISTS documents_title_idx;
