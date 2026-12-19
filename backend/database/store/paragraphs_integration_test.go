//go:build integration

package store

import (
	"context"
	"testing"
)

func TestUpdateSectionParagraphStartsRefreshesValues(t *testing.T) {
	ctx := context.Background()
	in := textDoc("backfill-test", "paragraphs-1", "First paragraph. Second paragraph.")
	in.Doc.Sections[0].ParagraphStarts = nil
	id, err := testStore.CreateDocument(ctx, in)
	if err != nil {
		t.Fatalf("create document: %v", err)
	}
	t.Cleanup(func() { exec(t, "DELETE FROM documents WHERE id = $1", id) })

	beforeRows, err := testStore.ListReadingSections(ctx, id)
	if err != nil {
		t.Fatalf("list sections before: %v", err)
	}
	if len(beforeRows) != 1 || beforeRows[0].Text != "First paragraph. Second paragraph." {
		t.Fatalf("before rows=%+v", beforeRows)
	}
	if beforeRows[0].ParagraphStarts != nil {
		t.Fatalf("expected nil paragraph starts before update, got %v", beforeRows[0].ParagraphStarts)
	}

	beforeTextCS, beforeChunksCS, beforeEmbCS, err := testStore.SecurityChecksums(ctx)
	if err != nil {
		t.Fatalf("checksums: %v", err)
	}

	n, err := testStore.UpdateSectionParagraphStarts(ctx, id, 0, []int{0, 17})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if n != 1 {
		t.Fatalf("updated rows=%d, want 1", n)
	}

	afterRows, err := testStore.ListReadingSections(ctx, id)
	if err != nil {
		t.Fatalf("list sections after: %v", err)
	}
	if len(afterRows[0].ParagraphStarts) != 2 || afterRows[0].ParagraphStarts[0] != 0 || afterRows[0].ParagraphStarts[1] != 17 {
		t.Fatalf("paragraph starts=%v", afterRows[0].ParagraphStarts)
	}
	if afterRows[0].Text != beforeRows[0].Text {
		t.Fatalf("section text changed: %q -> %q", beforeRows[0].Text, afterRows[0].Text)
	}

	afterTextCS, afterChunksCS, afterEmbCS, err := testStore.SecurityChecksums(ctx)
	if err != nil {
		t.Fatalf("checksums after: %v", err)
	}
	if afterTextCS != beforeTextCS || afterChunksCS != beforeChunksCS || afterEmbCS != beforeEmbCS {
		t.Fatal("security checksums changed after paragraph_starts update")
	}

	n2, err := testStore.UpdateSectionParagraphStarts(ctx, id, 0, []int{0, 5, 10})
	if err != nil {
		t.Fatalf("second update: %v", err)
	}
	if n2 != 1 {
		t.Fatalf("second update rows=%d, want 1", n2)
	}
	refreshed, err := testStore.ListReadingSections(ctx, id)
	if err != nil {
		t.Fatalf("list sections refreshed: %v", err)
	}
	if len(refreshed[0].ParagraphStarts) != 3 || refreshed[0].ParagraphStarts[2] != 10 {
		t.Fatalf("refreshed paragraph starts=%v", refreshed[0].ParagraphStarts)
	}
	if _, err := testStore.UpdateSectionParagraphStarts(ctx, id, 0, []int{0, 17}); err != nil {
		t.Fatalf("restore update: %v", err)
	}

	backfillRows, err := testStore.ListDocumentSectionsForBackfill(ctx)
	if err != nil {
		t.Fatalf("list backfill: %v", err)
	}
	found := false
	for _, row := range backfillRows {
		if row.DocumentID == id {
			found = true
			if len(row.ParagraphStarts) != 2 {
				t.Fatalf("backfill row paragraph starts=%v", row.ParagraphStarts)
			}
		}
	}
	if !found {
		t.Fatal("backfill listing omitted the test document")
	}
}
