//go:build integration

package search

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/reading"
)

func TestExpandMatchesSelect(t *testing.T) {
	st, provider := openSearchDB(t)
	articleRaw, article, articleChunks := loadSample(t, "articles/pg-6842.json", provider)
	bookRaw, book, bookChunks := loadSample(t, "books/pg-549.json", provider)
	podRaw, podcast, podChunks := podcastSample(t, provider)
	upsertDocuments(t, st, []json.RawMessage{articleRaw, bookRaw, podRaw})

	svc := New(st, embed.NewFake(queryInstruction), nil, Settings{TranscriptPad: 120 * time.Second})
	assertExpanded(t, svc, st, provider, article, articleChunks)
	assertExpanded(t, svc, st, provider, book, bookChunks)
	assertExpanded(t, svc, st, provider, podcast, podChunks)

	_, err := svc.Expand(t.Context(), 0)
	if !errors.Is(err, reading.ErrNotFound) {
		t.Fatalf("missing chunk: %v", err)
	}
}

func podcastSample(t *testing.T, provider string) (json.RawMessage, contract.Document, []chunk.Chunk) {
	t.Helper()
	body := map[string]any{
		"provider": provider, "external_id": "episode-window", "kind": "podcast_episode",
		"title": "Window Episode", "authors": []string{},
		"source":       map[string]string{"id": "example-radio", "name": "Example Radio", "url": "https://example.com/radio"},
		"published_at": "2021-03-04T15:04:05Z", "updated_at": "2021-03-04T16:00:00Z",
		"topics": []any{},
		// T42 made canonical_url required for every kind except other, so a
		// transcript-only fixture must still name its episode page.
		"canonical_url": "https://example.com/radio/episode-window",
		"media_url":     "https://example.com/audio/episode-window.mp3",
		"segments": []map[string]any{
			{"start_ms": 0, "end_ms": 30_000, "text": "Alpha sentence about the river."},
			{"start_ms": 100_000, "end_ms": 130_000, "text": "Bravo sentence about the boat."},
			{"start_ms": 200_000, "end_ms": 230_000, "text": "Charlie sentence about the bridge."},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	doc, verr := contract.Validate(raw, 10_000_000)
	if verr != nil {
		t.Fatal(verr)
	}
	doc = contract.Normalize(doc)
	chunks, err := chunk.Split(doc, chunk.Config{MaxTokens: 400, Window: 90 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return raw, doc, chunks
}

func upsertDocuments(t *testing.T, st *store.Store, raws []json.RawMessage) {
	t.Helper()
	active, err := st.ActiveEmbeddingSet(t.Context())
	model, label := "search-sample", "search-sample"
	if err == nil {
		model, label = active.ModelID, active.EndpointLabel
	} else if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	res, err := p.Upsert(t.Context(), raws)
	if err != nil {
		t.Fatal(err)
	}
	for i, doc := range res.Documents {
		if doc.Status != "created" || doc.EmbeddingState != "embedded" {
			t.Fatalf("document %d: %+v", i, doc)
		}
	}
}

func assertExpanded(t *testing.T, svc *Service, st *store.Store, provider string, doc contract.Document, chunks []chunk.Chunk) {
	t.Helper()
	if len(chunks) == 0 {
		t.Fatal("no chunks")
	}
	docID, err := st.FindDocument(t.Context(), provider, doc.ExternalID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := st.ListChunks(t.Context(), docID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != len(chunks) {
		t.Fatalf("%s stored %d chunks, split %d", doc.ExternalID, len(stored), len(chunks))
	}
	indexes := []int{0, len(chunks) / 2}
	seen := map[int]bool{}
	for _, i := range indexes {
		if seen[i] {
			continue
		}
		seen[i] = true
		if int(stored[i].Ordinal) != chunks[i].Ordinal {
			t.Fatalf("%s chunk %d ordinal stored %d split %d", doc.ExternalID, i, stored[i].Ordinal, chunks[i].Ordinal)
		}
		unit, err := svc.Expand(t.Context(), stored[i].ID)
		if err != nil {
			t.Fatalf("Expand %s chunk %d: %v", doc.ExternalID, i, err)
		}
		text, span, _, err := reading.Select(doc, chunks[i], 120*time.Second, nil)
		if err != nil {
			t.Fatal(err)
		}
		if unit.Text != text {
			t.Fatalf("%s chunk %d text mismatch", doc.ExternalID, i)
		}
		want := reading.LocatorFrom(docID, span)
		if !sameLocator(unit.Locator, want) {
			t.Fatalf("%s chunk %d locator %#v, want %#v", doc.ExternalID, i, unit.Locator, want)
		}
		links := reading.Link(linkInput(doc, docID, stored[i].ID, chunks[i].Text, span))
		if unit.DeepLink != links.DeepLink || unit.Citation != links.Citation {
			t.Fatalf("%s chunk %d link %q cite %q, want %q %q", doc.ExternalID, i, unit.DeepLink, unit.Citation, links.DeepLink, links.Citation)
		}
		if unit.ChunkID != stored[i].ID || unit.Kind != doc.Kind || unit.Title != doc.Title {
			t.Fatalf("%s chunk %d unit identity", doc.ExternalID, i)
		}
	}
}

func linkInput(doc contract.Document, id, chunkID int64, passage string, span reading.Span) reading.LinkInput {
	return reading.LinkInput{
		Kind: doc.Kind, Title: doc.Title,
		CanonicalURL: deref(doc.CanonicalURL), MediaURL: deref(doc.MediaURL),
		DocumentID: id, ChunkID: chunkID, SectionPath: span.SectionPath, Passage: passage,
		StartChar: span.StartChar, EndChar: span.EndChar, StartMs: span.StartMs, EndMs: span.EndMs,
	}
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func sameLocator(got, want reading.Locator) bool {
	if got.DocumentID != want.DocumentID || !sameStrings(got.SectionPath, want.SectionPath) {
		return false
	}
	return sameInt(got.StartChar, want.StartChar) && sameInt(got.EndChar, want.EndChar) &&
		sameInt64(got.StartMs, want.StartMs) && sameInt64(got.EndMs, want.EndMs)
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameInt64(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
