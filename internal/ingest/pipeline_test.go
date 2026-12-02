package ingest

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/embed"
)

func readBook(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "contract", "testdata", "accept", "book.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testPipeline(fake *embed.Fake, st *memStore) *Pipeline {
	return &Pipeline{
		Store: st, Embedder: fake, MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: "test-model", EmbedEndpointLabel: "local",
	}
}

func TestUpsert(t *testing.T) {
	ctx := t.Context()
	book := readBook(t)
	fake := embed.NewFake("")
	st := newMemStore()

	p := testPipeline(fake, st)
	res, err := p.Upsert(ctx, []json.RawMessage{book})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" || len(fake.Calls) != 1 {
		t.Fatalf("create status=%q calls=%d", res.Documents[0].Status, len(fake.Calls))
	}

	res2, err := p.Upsert(ctx, []json.RawMessage{book})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Documents[0].Status != "unchanged" || len(fake.Calls) != 1 {
		t.Fatalf("unchanged status=%q calls=%d", res2.Documents[0].Status, len(fake.Calls))
	}

	// Summary-only change: zero embed calls (vectors still cover all chunks).
	var doc map[string]any
	if err := json.Unmarshal(book, &doc); err != nil {
		t.Fatal(err)
	}
	doc["summary"] = "Updated summary only."
	rawSummary, _ := json.Marshal(doc)
	beforeCalls := len(fake.Calls)
	res3, err := p.Upsert(ctx, []json.RawMessage{rawSummary})
	if err != nil {
		t.Fatal(err)
	}
	if res3.Documents[0].Status != "updated" || len(fake.Calls) != beforeCalls {
		t.Fatalf("summary update status=%q calls=%d", res3.Documents[0].Status, len(fake.Calls))
	}

	// Batch with invalid sibling on a fresh store.
	t.Run("batch reject", func(t *testing.T) {
		stB := newMemStore()
		fakeB := embed.NewFake("")
		pB := testPipeline(fakeB, stB)
		bad := []byte(`{}`)
		resBatch, err := pB.Upsert(ctx, []json.RawMessage{book, bad})
		if err != nil {
			t.Fatal(err)
		}
		if resBatch.Documents[0].Status != "created" || resBatch.Documents[1].Status != "rejected" {
			t.Fatalf("batch %+v", resBatch.Documents)
		}
		if stB.docCount() != 1 {
			t.Fatalf("docs after batch = %d", stB.docCount())
		}
	})

	// Chapter 2 text change embeds only that chunk.
	doc["sections"] = []any{
		map[string]any{"path": []string{"Part I", "Chapter 1"}, "title": "Departure", "text": "The ship left the harbor."},
		map[string]any{"path": []string{"Part I", "Chapter 2"}, "title": "Open water", "text": "The sea was rough."},
	}
	rawEdit, _ := json.Marshal(doc)
	d, verr := contract.Validate(rawEdit, 10_000_000)
	if verr != nil {
		t.Fatal(verr)
	}
	d = contract.Normalize(d)
	chunks, err := chunk.Split(d, chunk.Config{MaxTokens: 400, Window: 90 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunks=%d", len(chunks))
	}
	wantCh2 := chunks[1].SearchText
	before := len(fake.Calls)
	res4, err := p.Upsert(ctx, []json.RawMessage{rawEdit})
	if err != nil {
		t.Fatal(err)
	}
	if res4.Documents[0].Status != "updated" || len(fake.Calls) != before+1 {
		t.Fatalf("content edit status=%q calls=%d", res4.Documents[0].Status, len(fake.Calls))
	}
	last := fake.Calls[len(fake.Calls)-1]
	if len(last) != 1 || last[0] != wantCh2 {
		t.Fatalf("embed texts=%v want %q", last, wantCh2)
	}
	for _, c := range last {
		if c == chunks[0].SearchText {
			t.Fatal("chapter 1 re-embedded")
		}
	}

	t.Run("embed retry", func(t *testing.T) {
		st2 := newMemStore()
		fake2 := embed.NewFake("")
		fake2.Err = errors.New("embedding failed")
		p2 := testPipeline(fake2, st2)
		res, err := p2.Upsert(ctx, []json.RawMessage{book})
		if err != nil {
			t.Fatal(err)
		}
		if res.Documents[0].Status != "created" || res.Documents[0].EmbeddingState != "pending_embedding" {
			t.Fatalf("failed embed status=%q state=%q", res.Documents[0].Status, res.Documents[0].EmbeddingState)
		}
		if len(res.Documents[0].Reasons) != 1 || res.Documents[0].Reasons[0].Code != "embed_failed" {
			t.Fatalf("reasons=%+v", res.Documents[0].Reasons)
		}
		fake2.Err = nil
		res2, err := p2.Upsert(ctx, []json.RawMessage{book})
		if err != nil {
			t.Fatal(err)
		}
		if res2.Documents[0].EmbeddingState != "embedded" {
			t.Fatalf("state=%q", res2.Documents[0].EmbeddingState)
		}
		res3, err := p2.Upsert(ctx, []json.RawMessage{book})
		if err != nil {
			t.Fatal(err)
		}
		if res3.Documents[0].Status != "unchanged" || len(fake2.Calls) != 2 {
			t.Fatalf("third status=%q calls=%d", res3.Documents[0].Status, len(fake2.Calls))
		}
	})
}

func TestDelete(t *testing.T) {
	ctx := t.Context()
	book := readBook(t)
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	res, _ := p.Upsert(ctx, []json.RawMessage{book})
	refs := []DeleteRef{{Provider: "example-press", ExternalID: "book-1"}}
	del, err := p.Delete(ctx, refs)
	if err != nil || del.Documents[0].Status != "deleted" {
		t.Fatalf("delete %+v err=%v", del, err)
	}
	del2, _ := p.Delete(ctx, refs)
	if del2.Documents[0].Status != "not_found" {
		t.Fatalf("second delete %+v", del2)
	}
	bad, _ := p.Delete(ctx, []DeleteRef{{Provider: "Bad Provider", ExternalID: "x"}})
	if bad.Documents[0].Status != "rejected" || st.docCount() != 0 {
		t.Fatalf("bad provider %+v count=%d", bad, st.docCount())
	}
	_ = res
}

func TestReconcile(t *testing.T) {
	ctx := t.Context()
	st := newMemStore()
	p := testPipeline(embed.NewFake(""), st)
	book := readBook(t)
	var doc map[string]any
	_ = json.Unmarshal(book, &doc)
	doc["external_id"] = "keep-me"
	raw1, _ := json.Marshal(doc)
	doc["external_id"] = "drop-me"
	raw2, _ := json.Marshal(doc)
	_, _ = p.Upsert(ctx, []json.RawMessage{raw1, raw2})
	rec, err := p.Reconcile(ctx, "example-press", []string{"keep-me"}, false)
	if err != nil || len(rec.Removed) != 1 || rec.Removed[0].ExternalID != "drop-me" {
		t.Fatalf("reconcile %+v err=%v", rec, err)
	}
	_, err = p.Reconcile(ctx, "example-press", nil, false)
	if !errors.Is(err, ErrEmptyReconcile) {
		t.Fatalf("empty err=%v", err)
	}
	rec2, err := p.Reconcile(ctx, "example-press", nil, true)
	if err != nil || len(rec2.Removed) != 1 {
		t.Fatalf("allow empty %+v err=%v", rec2, err)
	}
}
