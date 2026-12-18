package ingest

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/embed"
)

func TestUpsertFillsMissingParagraphStartsOnUnchangedDocument(t *testing.T) {
	ctx := t.Context()
	raw := []byte(`{
  "provider": "example-press",
  "external_id": "paragraph-book",
  "kind": "article",
  "title": "Paragraph Article",
  "authors": ["Ada Lovelace"],
  "source": {"id": "example-press", "name": "Example Press", "url": "https://example.com/press"},
  "published_at": "2020-06-15T12:00:00Z",
  "language": "en-US",
  "topics": [],
  "canonical_url": "https://example.com/articles/paragraph",
  "updated_at": "2020-06-16T08:30:00Z",
  "sections": [
    {"path": ["Body"], "title": "Body", "text": "First paragraph. Second paragraph."}
  ]
}`)
	fake := embed.NewFake("")
	st := newMemStore()
	p := testPipeline(fake, st)

	res, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" {
		t.Fatalf("create status=%q reasons=%v", res.Documents[0].Status, res.Documents[0].Reasons)
	}
	if len(st.byID) != 1 {
		t.Fatalf("docs=%d", len(st.byID))
	}
	var id int64
	for docID := range st.byID {
		id = docID
	}
	st.byID[id].doc.Sections[0].ParagraphStarts = nil

	var incoming map[string]any
	if err := json.Unmarshal(raw, &incoming); err != nil {
		t.Fatal(err)
	}
	incoming["sections"] = []any{
		map[string]any{
			"path": []string{"Body"}, "title": "Body",
			"text":             "First paragraph. Second paragraph.",
			"paragraph_starts": []int{0, 17},
		},
	}
	reencoded, err := json.Marshal(incoming)
	if err != nil {
		t.Fatal(err)
	}
	calls := len(fake.Calls)
	res2, err := p.Upsert(ctx, []json.RawMessage{reencoded})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Documents[0].Status != "unchanged" {
		t.Fatalf("status=%q", res2.Documents[0].Status)
	}
	if len(fake.Calls) != calls {
		t.Fatalf("embedding calls changed: %d -> %d", calls, len(fake.Calls))
	}
	got := st.byID[id].doc.Sections[0].ParagraphStarts
	if len(got) != 2 || got[0] != 0 || got[1] != 17 {
		t.Fatalf("paragraph starts=%v", got)
	}
	if !strings.Contains(st.byID[id].doc.Sections[0].Text, "First paragraph.") {
		t.Fatalf("text changed: %q", st.byID[id].doc.Sections[0].Text)
	}
}

func TestUpsertFillsParagraphStartsWhenMetadataChanges(t *testing.T) {
	ctx := t.Context()
	raw := []byte(`{
  "provider": "example-press",
  "external_id": "meta-paragraph-book",
  "kind": "book",
  "title": "Metadata Book",
  "authors": ["Ada Lovelace"],
  "source": {"id": "example-press", "name": "Example Press", "url": "https://example.com/press"},
  "published_at": "1880-01-01T00:00:00Z",
  "language": "en-US",
  "topics": [],
  "canonical_url": "https://example.com/books/meta-paragraph",
  "updated_at": "2020-06-16T08:30:00Z",
  "sections": [
    {"path": ["Body"], "title": "Body", "text": "First paragraph. Second paragraph.", "paragraph_starts": [0, 17]}
  ]
}`)
	fake := embed.NewFake("")
	st := newMemStore()
	p := testPipeline(fake, st)

	res, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" {
		t.Fatalf("create status=%q reasons=%v", res.Documents[0].Status, res.Documents[0].Reasons)
	}
	var id int64
	for docID := range st.byID {
		id = docID
	}
	st.byID[id].doc.Sections[0].ParagraphStarts = nil

	var incoming map[string]any
	if err := json.Unmarshal(raw, &incoming); err != nil {
		t.Fatal(err)
	}
	incoming["summary"] = "Updated summary."
	reencoded, err := json.Marshal(incoming)
	if err != nil {
		t.Fatal(err)
	}
	calls := len(fake.Calls)
	res2, err := p.Upsert(ctx, []json.RawMessage{reencoded})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Documents[0].Status != "updated" {
		t.Fatalf("status=%q", res2.Documents[0].Status)
	}
	if len(fake.Calls) != calls {
		t.Fatalf("embedding calls changed: %d -> %d", calls, len(fake.Calls))
	}
	got := st.byID[id].doc.Sections[0].ParagraphStarts
	if len(got) != 2 || got[0] != 0 || got[1] != 17 {
		t.Fatalf("paragraph starts=%v", got)
	}
	if st.byID[id].doc.Summary == nil || *st.byID[id].doc.Summary != "Updated summary." {
		t.Fatalf("summary=%v", st.byID[id].doc.Summary)
	}
}

func TestUpsertDropsStaleNonProseSectionWhenChunksMatch(t *testing.T) {
	ctx := t.Context()
	base := `{
  "provider": "example-press",
  "external_id": "stale-index-book",
  "kind": "book",
  "title": "Stale Index Book",
  "authors": ["Ada Lovelace"],
  "source": {"id": "example-press", "name": "Example Press", "url": "https://example.com/press"},
  "published_at": "1880-01-01T00:00:00Z",
  "language": "en-US",
  "topics": [],
  "canonical_url": "https://example.com/books/stale-index",
  "updated_at": "2020-06-16T08:30:00Z",
  "sections": [
    {"path": ["Body"], "title": "Body", "text": "First paragraph of the chapter. Second paragraph of the chapter."},
    {"path": ["Index"], "title": "Index", "text": "Alpha 1 Beta 2 Gamma 3 Delta 4"}
  ]
}`
	fake := embed.NewFake("")
	st := newMemStore()
	p := testPipeline(fake, st)

	res, err := p.Upsert(ctx, []json.RawMessage{[]byte(base)})
	if err != nil {
		t.Fatal(err)
	}
	if res.Documents[0].Status != "created" {
		t.Fatalf("create status=%q reasons=%v", res.Documents[0].Status, res.Documents[0].Reasons)
	}
	var id int64
	for docID := range st.byID {
		id = docID
	}
	if st.byID[id].counts.Sections != 2 {
		t.Fatalf("sections=%d, want 2", st.byID[id].counts.Sections)
	}

	withoutIndex := `{
  "provider": "example-press",
  "external_id": "stale-index-book",
  "kind": "book",
  "title": "Stale Index Book",
  "authors": ["Ada Lovelace"],
  "source": {"id": "example-press", "name": "Example Press", "url": "https://example.com/press"},
  "published_at": "1880-01-01T00:00:00Z",
  "language": "en-US",
  "topics": [],
  "canonical_url": "https://example.com/books/stale-index",
  "updated_at": "2020-06-16T08:30:00Z",
  "sections": [
    {"path": ["Body"], "title": "Body", "text": "First paragraph of the chapter. Second paragraph of the chapter."}
  ]
}`
	calls := len(fake.Calls)
	res2, err := p.Upsert(ctx, []json.RawMessage{[]byte(withoutIndex)})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Documents[0].Status != "updated" {
		t.Fatalf("status=%q, want updated when a stale section remains", res2.Documents[0].Status)
	}
	if st.byID[id].counts.Sections != 1 {
		t.Fatalf("sections after update=%d, want 1", st.byID[id].counts.Sections)
	}
	if len(fake.Calls) != calls {
		t.Fatalf("embedding calls changed: %d -> %d", calls, len(fake.Calls))
	}
}
