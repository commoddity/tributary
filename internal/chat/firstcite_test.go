package chat

import (
	"testing"

	"github.com/commoddity/tributary/internal/contract"
)

// TestFirstCite is the mechanical half of the citation-naming rule: the model is
// given the exact wording rather than asked to compose it, because asking
// produced "Marx" where "Karl Marx, *Capital - Volume III*" was required.
func TestFirstCite(t *testing.T) {
	tests := []struct {
		name    string
		passage Passage
		want    string
	}{
		{
			name:    "one author",
			passage: Passage{Title: "Capital - Volume III", Authors: []string{"Karl Marx"}},
			want:    "Karl Marx, *Capital - Volume III*",
		},
		{
			name:    "two authors",
			passage: Passage{Title: "The World in Economic Depression", Authors: []string{"E. Ahmet Tonak", "Sungur Savran"}},
			want:    "E. Ahmet Tonak and Sungur Savran, *The World in Economic Depression*",
		},
		{
			name:    "three authors",
			passage: Passage{Title: "A Work", Authors: []string{"A. One", "B. Two", "C. Three"}},
			want:    "A. One, B. Two and C. Three, *A Work*",
		},
		{
			name:    "no author cites the work",
			passage: Passage{Title: "Anonymous Pamphlet"},
			want:    "*Anonymous Pamphlet*",
		},
		{
			name:    "no author and no title yields nothing",
			passage: Passage{Kind: contract.KindArticle},
			want:    "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.passage.FirstCite(); got != tt.want {
				t.Fatalf("FirstCite = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFormatPassages_firstCiteLine checks the line reaches the block the model
// reads, since a correct helper the prompt never sees changes nothing.
func TestFormatPassages_firstCiteLine(t *testing.T) {
	got := formatPassages([]Passage{{
		Number: 9, Title: "Capital - Volume III", Authors: []string{"Karl Marx"},
		Kind: contract.KindBook, Text: "The rate of profit does not fall because…",
	}})
	want := "first cite as: Karl Marx, *Capital - Volume III*"
	if !contains(got, want) {
		t.Fatalf("block missing %q:\n%s", want, got)
	}
}
