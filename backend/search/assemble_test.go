package search

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

func TestAssemble(t *testing.T) {
	start, end := 0, 11
	hits := []Hit{{
		ChunkIDs:    []int64{1},
		DocumentID:  7,
		SectionPath: []string{"Intro"},
		StartChar:   &start,
		EndChar:     &end,
	}}
	rows := []store.ChunkText{{ID: 1, DocumentID: 7, Ordinal: 0, Text: "alpha-beta"}}
	metas := map[int64]store.ReadingDoc{
		7: {Kind: contract.KindArticle, Title: "A Note", CanonicalURL: "https://example.com/a"},
	}
	got, err := Assemble(hits, rows, metas, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://example.com/a#:~:text=alpha%2Dbeta"
	if got[0].DeepLink != want {
		t.Fatalf("DeepLink = %q, want %q", got[0].DeepLink, want)
	}
	if got[0].Locator.DocumentID != 7 || got[0].Locator.StartChar == nil || *got[0].Locator.StartChar != start || *got[0].Locator.EndChar != end {
		t.Fatalf("locator = %#v", got[0].Locator)
	}
	if len(got[0].Locator.SectionPath) != 1 || got[0].Locator.SectionPath[0] != "Intro" {
		t.Fatalf("path = %#v", got[0].Locator.SectionPath)
	}
	if got[0].Citation != "" {
		t.Fatalf("article citation = %q", got[0].Citation)
	}

	_, err = Assemble(hits, nil, metas, nil, false)
	if err == nil || !strings.Contains(err.Error(), "search: chunk text:") {
		t.Fatalf("missing row err = %v", err)
	}
}
