package migrations

import (
	"io/fs"
	"strings"
	"testing"
)

// TestTuningIndexesDeclared pins the evidence-backed indexes the beta tuning
// task added: the suggestions title join, the embedding_set_id filter and the
// corpus fingerprint's max(updated_at) each had no supporting index.
func TestTuningIndexesDeclared(t *testing.T) {
	b, err := fs.ReadFile(FS, "00033_tuning_indexes.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(b), "-- +goose Down")
	if !ok {
		t.Fatal("00033_tuning_indexes.sql has no Down section")
	}
	for _, want := range []string{
		"CREATE INDEX IF NOT EXISTS documents_title_idx ON documents (title)",
		"CREATE INDEX IF NOT EXISTS chunk_embeddings_embedding_set_idx ON chunk_embeddings (embedding_set_id)",
		"CREATE INDEX IF NOT EXISTS documents_updated_at_idx ON documents (updated_at DESC)",
		"ALTER TABLE documents SET (autovacuum_vacuum_scale_factor = 0.05",
		"ALTER TABLE document_topics SET (autovacuum_vacuum_scale_factor = 0.05",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up section is missing %q", want)
		}
	}
	for _, want := range []string{
		"DROP INDEX IF EXISTS documents_updated_at_idx",
		"DROP INDEX IF EXISTS chunk_embeddings_embedding_set_idx",
		"DROP INDEX IF EXISTS documents_title_idx",
		"ALTER TABLE documents RESET (autovacuum_vacuum_scale_factor",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("Down section is missing %q", want)
		}
	}
}
