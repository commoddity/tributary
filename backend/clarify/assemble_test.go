package clarify

import (
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

func TestAssemble_numbering(t *testing.T) {
	exp := []ExpandedHit{
		{Hit: search.Hit{ChunkIDs: []int64{3}}, Unit: reading.Unit{Text: "c"}},
		{Hit: search.Hit{ChunkIDs: []int64{2}}, Unit: reading.Unit{Text: "b"}},
		{Hit: search.Hit{ChunkIDs: []int64{2, 3}}, Unit: reading.Unit{Text: "dup"}},
	}
	got := Assemble(exp)
	if len(got) != 3 || got[0].Number != 1 || got[0].Text != "b" || got[2].Number != 3 {
		t.Fatalf("%+v", got)
	}
}

func TestAssemble_carriesTruncation(t *testing.T) {
	exp := []ExpandedHit{
		{Hit: search.Hit{ChunkIDs: []int64{1}}, Unit: reading.Unit{Text: "window", Truncated: true}},
		{Hit: search.Hit{ChunkIDs: []int64{2}}, Unit: reading.Unit{Text: "whole"}},
	}
	got := Assemble(exp)
	if len(got) != 2 {
		t.Fatalf("passages = %d, want 2", len(got))
	}
	if !got[0].Truncated {
		t.Fatal("a truncated unit makes a truncated passage")
	}
	if got[1].Truncated {
		t.Fatal("a whole unit makes a whole passage")
	}
}

func TestWindowedPassageCitesTheRenderedSpan(t *testing.T) {
	unitStart, unitEnd := 566_623, 567_001
	hitStart, hitEnd := 569_014, 570_829
	exp := []ExpandedHit{
		{
			Hit: search.Hit{ChunkIDs: []int64{26847}, Locator: reading.Locator{
				DocumentID: 4, SectionPath: []string{"Part Three"}, StartChar: &hitStart, EndChar: &hitEnd,
			}},
			Unit: reading.Unit{
				ChunkID: 26847, Text: "…the foco sentence…", Truncated: true,
				Locator: reading.Locator{
					DocumentID: 4, SectionPath: []string{"Part Three"}, StartChar: &unitStart, EndChar: &unitEnd,
				},
			},
		},
		{
			Hit: search.Hit{ChunkIDs: []int64{11}, Locator: reading.Locator{
				DocumentID: 4, SectionPath: []string{"Part One"}, StartChar: &hitStart, EndChar: &hitEnd,
			}},
			Unit: reading.Unit{
				ChunkID: 11, Text: "the whole section",
				Locator: reading.Locator{
					DocumentID: 4, SectionPath: []string{"Part One"}, StartChar: &unitStart, EndChar: &unitEnd,
				},
			},
		},
	}
	got := Assemble(exp)
	if len(got) != 2 {
		t.Fatalf("passages = %d, want 2", len(got))
	}
	if start := got[1].Locator.StartChar; start == nil || *start != unitStart {
		t.Fatalf("a windowed passage starts at %v, want the rendered span's %d", start, unitStart)
	}
	if start := got[0].Locator.StartChar; start == nil || *start != hitStart {
		t.Fatalf("a whole passage starts at %v, want the chunk's own %d", start, hitStart)
	}
}

func TestFormatPassages_labelsProvenance(t *testing.T) {
	published := time.Date(1894, 10, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		passage Passage
		want    []string
		absent  []string
	}{
		{
			name: "full provenance",
			passage: Passage{
				Number: 1, Title: "Capital - Volume III", Text: "Text.",
				Kind: contract.KindBook, Authors: []string{"A. Writer"},
				SourceName: "Example Archive", PublishedAt: &published,
				Locator: reading.Locator{SectionPath: []string{"Chapter 14. Counteracting Influences"}},
			},
			want: []string{
				"[1] Capital - Volume III",
				"A. Writer", "book", "Example Archive", "1894-10-01",
				"Chapter 14. Counteracting Influences", "Text.",
			},
		},
		{
			name: "truncated passage says so",
			passage: Passage{
				Number: 2, Title: "Capital - Volume III", Text: "Text.",
				Kind: contract.KindBook, Authors: []string{"A. Writer"}, Truncated: true,
			},
			want: []string{"extract from a longer section", "Text."},
		},
		{
			name:    "title without an author cites the work",
			passage: Passage{Number: 3, Title: "Untitled", Text: "Text."},
			want:    []string{"[3] Untitled\n", "Text."},
			absent:  []string{" · ", "first cite as:"},
		},
		{
			name:    "no title and no author has nothing to copy",
			passage: Passage{Number: 5, Text: "Text."},
			want:    []string{"[5] \nText."},
			absent:  []string{"first cite as:"},
		},
		{
			name: "a commentary work is labelled as what it is",
			passage: Passage{
				Number: 4, Title: "A commentary", Text: "Marx says…",
				Kind: contract.KindArticle, Authors: []string{"A. Writer"},
			},
			want: []string{"A. Writer", "article"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatPassages([]Passage{tt.passage})
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Fatalf("formatted passage missing %q:\n%s", want, got)
				}
			}
			for _, absent := range tt.absent {
				if strings.Contains(got, absent) {
					t.Fatalf("formatted passage should not contain %q:\n%s", absent, got)
				}
			}
		})
	}
}
