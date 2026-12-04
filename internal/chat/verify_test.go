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
		// A bare marker is a claim in the model's own words pointing at a
		// passage it was given. Requiring a verbatim span instead is what made
		// every sentence a quotation with no prose between them.
		{name: "bare marker", answer: `The method is the point [1].`, wantOK: 1},
		{name: "bare marker unknown passage", answer: `See [9].`, wantBad: 1},
		{name: "bare marker twice", answer: `First [1], then again [1].`, wantOK: 2},
		// The model writes the span before the marker just as often. Both
		// orders are one citation of the same passage, and a real answer mixed
		// them freely: a synthesis that wrote only `"span" [n]` verified zero
		// citations out of 57 markers, so the whole answer rendered with grey
		// unlinked markers.
		{name: "quote before marker", answer: `See "Alpha bravo delta." [1]`, wantOK: 1},
		{name: "curly quote before marker", answer: `See “Alpha bravo delta.” [1]`, wantOK: 1},
		{name: "quote before marker unknown", answer: `See “Alpha bravo delta.” [9]`, wantBad: 1},
		{name: "quote before marker paraphrase", answer: `See “Alpha foxtrot delta.” [1]`, wantBad: 1},
		{name: "mixed orders", answer: `“Alpha bravo delta.” [1] and [2] "Second passage here."`, wantOK: 2},
		// Prose with one quotation and several bare pointers, which is the
		// shape a synthesised answer takes.
		{name: "prose with one quote and bare markers", answer: `Both passages agree [1] "Alpha bravo delta." The second extends it [2].`, wantOK: 2},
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

// A bare marker sitting inside a quoted span is part of the quotation, not a
// second citation, and a markdown link that happens to start with a bracketed
// number is not a citation at all.
func TestParseCitations_mixedForms(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		wantN []int
	}{
		{name: "bare marker", line: `The method is the point [3].`, wantN: []int{3}},
		{name: "marker inside quote is not a citation", line: `He wrote [1] "see [2] for detail"`, wantN: []int{1}},
		{name: "markdown link is not a citation", line: `See [4](https://example.test/x)`, wantN: nil},
		{name: "quote then bare marker", line: `“a span” [1] and more [2]`, wantN: []int{1, 2}},
		{name: "no citations", line: `Nothing here.`, wantN: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cites := ParseCitations(tt.line)
			got := make([]int, len(cites))
			for i, c := range cites {
				got[i] = c.N
			}
			if len(got) != len(tt.wantN) {
				t.Fatalf("got %v want %v", got, tt.wantN)
			}
			for i := range got {
				if got[i] != tt.wantN[i] {
					t.Fatalf("got %v want %v", got, tt.wantN)
				}
			}
		})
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
