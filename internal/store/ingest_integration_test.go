//go:build integration

package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
)

func TestIngestStoreReplaceAndMeta(t *testing.T) {
	ctx := t.Context()
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	setID := newEmbeddingSet(t, "ir"+hex.EncodeToString(b))
	p := newProvider(t)

	id, err := testStore.CreateDocument(ctx, textDoc(p, "doc-a", "First body text for the harbor."))
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := testStore.ListChunks(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 {
		t.Fatalf("chunks = %d, want 1", len(chunks))
	}
	oldHash := chunks[0].ContentHash
	vec := unitVector(0)
	if err := testStore.InsertChunkEmbedding(ctx, chunks[0].ID, setID, vec); err != nil {
		t.Fatal(err)
	}

	in := textDoc(p, "doc-a", "Second body text for the harbor.")
	in.Chunks = []chunk.Chunk{{
		Ordinal: 0, Header: "article | Harbor notes", Text: "Second body text for the harbor.",
		SearchText: "article | Harbor notes\nSecond body text for the harbor.", TokenCount: 12,
		ContentHash: hashOf("Second body text for the harbor."), ChunkerVersion: chunk.Version,
		SectionPath: []string{"Intro"}, SectionIndex: ptr(0), StartChar: ptr(0),
		EndChar: ptr(len([]rune("Second body text for the harbor."))),
	}, {
		Ordinal: 1, Header: "article | Harbor notes", Text: "Kept paragraph unchanged.",
		SearchText: "article | Harbor notes\nKept paragraph unchanged.", TokenCount: 8,
		ContentHash: oldHash, ChunkerVersion: chunk.Version,
		SectionPath: []string{"Intro"}, SectionIndex: ptr(0), StartChar: ptr(0), EndChar: ptr(10),
	}}
	keep := map[string]pgvector.HalfVector{oldHash: vec}
	if err := testStore.ReplaceDocumentContent(ctx, id, in, keep, setID); err != nil {
		t.Fatal(err)
	}
	after, err := testStore.ListChunks(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 2 {
		t.Fatalf("chunks after replace = %d, want 2", len(after))
	}
	vectors, err := testStore.ListChunkVectors(ctx, id, setID)
	if err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 1 {
		t.Fatalf("vectors = %d, want 1 copied hash", len(vectors))
	}
	if vectors[0].ContentHash != oldHash {
		t.Fatalf("copied hash = %q, want %q", vectors[0].ContentHash, oldHash)
	}
}

func TestUpdateDocumentMetaKeepsChunks(t *testing.T) {
	ctx := t.Context()
	label := make([]byte, 4)
	_, _ = rand.Read(label)
	setID := newEmbeddingSet(t, "meta"+hex.EncodeToString(label))
	p := newProvider(t)
	id, err := testStore.CreateDocument(ctx, textDoc(p, "doc-m", "Body for meta update test."))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := testStore.ListChunks(ctx, id)
	if err := testStore.InsertChunkEmbedding(ctx, before[0].ID, setID, unitVector(3)); err != nil {
		t.Fatal(err)
	}
	doc := textDoc(p, "doc-m", "Body for meta update test.").Doc
	summary := "A short summary."
	doc.Summary = &summary
	doc.Kind = contract.KindBook
	if err := testStore.UpdateDocumentMeta(ctx, id, doc, "pending_embedding"); err != nil {
		t.Fatal(err)
	}
	var chunkKind, embedKind string
	if err := testStore.pool.QueryRow(ctx, "SELECT filter_kind FROM chunks WHERE document_id = $1", id).Scan(&chunkKind); err != nil {
		t.Fatal(err)
	}
	if err := testStore.pool.QueryRow(ctx, "SELECT filter_kind FROM chunk_embeddings WHERE chunk_id = $1", before[0].ID).Scan(&embedKind); err != nil {
		t.Fatal(err)
	}
	if chunkKind != string(contract.KindBook) || embedKind != string(contract.KindBook) {
		t.Fatalf("filter_kind chunk %q embedding %q, want book", chunkKind, embedKind)
	}
	after, err := testStore.ListChunks(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) || after[0].ContentHash != before[0].ContentHash {
		t.Fatalf("chunks changed: before %+v after %+v", before, after)
	}
	meta, err := testStore.GetDocumentMeta(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Summary == nil || *meta.Summary != summary {
		t.Fatalf("summary = %v, want %q", meta.Summary, summary)
	}
}

func TestListExternalIDsAndGetRun(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	id1, err := testStore.CreateDocument(ctx, textDoc(p, "ext-b", "Document b."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testStore.CreateDocument(ctx, textDoc(p, "ext-a", "Document a.")); err != nil {
		t.Fatal(err)
	}
	refs, err := testStore.ListExternalIDs(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 || refs[0].ExternalID != "ext-a" || refs[1].ExternalID != "ext-b" {
		t.Fatalf("refs = %+v", refs)
	}
	_ = id1

	runID, err := testStore.InsertRun(ctx, "running")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec(t, "DELETE FROM ingest_runs WHERE id = $1", runID) })
	if err := testStore.InsertRunItem(ctx, runID, p, "ext-a", "created", &refs[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := testStore.FinishRun(ctx, runID, "completed"); err != nil {
		t.Fatal(err)
	}
	run, err := testStore.GetRun(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "completed" || run.FinishedAt == nil || len(run.Items) != 1 {
		t.Fatalf("run = %+v", run)
	}
	if run.Items[0].DocumentID == nil || *run.Items[0].DocumentID != refs[0].ID {
		t.Fatalf("item doc id = %+v", run.Items[0].DocumentID)
	}
	if _, err := testStore.GetRun(ctx, -1); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("missing run err = %v", err)
	}
}

func TestGetDocumentMetaTopics(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	id, err := testStore.CreateDocument(ctx, textDoc(p, "doc-t", "Topics row."))
	if err != nil {
		t.Fatal(err)
	}
	meta, err := testStore.GetDocumentMeta(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Kind != contract.KindArticle || meta.Source.ID != "src-1" || len(meta.Topics) != 1 {
		t.Fatalf("meta = %+v", meta)
	}
}
