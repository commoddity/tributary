package chat

import (
	"strings"
	"testing"
)

func TestVerify(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "Alpha bravo delta."},
		{Number: 2, Text: "Second passage here."},
	}
	tests := []struct {
		name    string
		answer  string
		wantOK  int
		wantBad int
	}{
		{name: "exact", answer: `Claim [1] "Alpha bravo delta."`, wantOK: 1},
		{name: "case", answer: `See [1] "alpha bravo delta."`, wantOK: 1},
		{name: "whitespace", answer: `See [1] "Alpha   bravo   delta."`, wantOK: 1},
		{name: "quote marks", answer: `See [1] "Alpha “bravo” delta."`, wantOK: 1},
		{name: "paraphrase", answer: `See [1] "Alpha foxtrot delta."`, wantBad: 1},
		{name: "unknown number", answer: `See [9] "Alpha bravo delta."`, wantBad: 1},
		{name: "empty quote", answer: `See [1] ""`, wantBad: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, bad := Verify(tt.answer, passages)
			if len(ok) != tt.wantOK || len(bad) != tt.wantBad {
				t.Fatalf("ok=%d bad=%d want ok=%d bad=%d", len(ok), len(bad), tt.wantOK, tt.wantBad)
			}
		})
	}
}

func TestNormalizeQuote(t *testing.T) {
	got := NormalizeQuote("  Alpha   “Bravo”  ")
	want := "alpha bravo"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestParseCitations(t *testing.T) {
	cites := ParseCitations(`One [1] "x" and [2] "y" more`)
	if len(cites) != 2 || cites[0].N != 1 || cites[1].Quote != "y" {
		t.Fatalf("%+v", cites)
	}
}

func TestVerify_notInCodeFence(t *testing.T) {
	answer := strings.Join([]string{
		"```",
		"[1] \"fake\"",
		"```",
		`Real [1] "Alpha bravo delta."`,
	}, "\n")
	ok, _ := Verify(answer, []Passage{{Number: 1, Text: "Alpha bravo delta."}})
	if len(ok) != 1 {
		t.Fatalf("ok=%d", len(ok))
	}
}
