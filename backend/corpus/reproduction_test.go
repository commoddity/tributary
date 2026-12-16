package corpus_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/corpus"
)

func prose(prefix string, n int) string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("%s%d", prefix, i)
	}
	return strings.Join(words, " ")
}

func TestDetectReproduction(t *testing.T) {
	workText := prose("harbor", 400)
	other := prose("garden", 400)

	tests := []struct {
		name   string
		text   string
		works  []corpus.CandidateWork
		wantOK bool
	}{
		{
			name:   "near copy is flagged",
			text:   workText + " " + prose("editorial", 40),
			works:  []corpus.CandidateWork{{Work: "Harbor Notes", Authors: []string{"A. Writer"}, Text: workText}},
			wantOK: true,
		},
		{
			name:   "quotation inside a longer section is not flagged",
			text:   workText + " " + prose("commentary", 400),
			works:  []corpus.CandidateWork{{Work: "Harbor Notes", Authors: []string{"A. Writer"}, Text: workText}},
			wantOK: false,
		},
		{
			name:   "short section is not flagged",
			text:   strings.Join(strings.Fields(workText)[:20], " "),
			works:  []corpus.CandidateWork{{Work: "Harbor Notes", Authors: []string{"A. Writer"}, Text: workText}},
			wantOK: false,
		},
		{
			name:   "unrelated section is not flagged",
			text:   other,
			works:  []corpus.CandidateWork{{Work: "Harbor Notes", Authors: []string{"A. Writer"}, Text: workText}},
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := corpus.DetectReproduction(tt.text, tt.works)
			if ok != tt.wantOK {
				t.Fatalf("DetectReproduction ok = %v, want %v (attribution %+v)", ok, tt.wantOK, got)
			}
			if ok && (got.Work != "Harbor Notes" || len(got.Authors) != 1 || got.Authors[0] != "A. Writer") {
				t.Fatalf("attribution = %+v", got)
			}
		})
	}
}
