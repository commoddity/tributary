package clarify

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
		{name: "bare marker", answer: `The method is the point [1].`, wantOK: 1},
		{name: "bare marker unknown passage", answer: `See [9].`, wantBad: 1},
		{name: "bare marker twice", answer: `First [1], then again [1].`, wantOK: 2},
		{name: "quote before marker", answer: `See "Alpha bravo delta." [1]`, wantOK: 1},
		{name: "curly quote before marker", answer: `See “Alpha bravo delta.” [1]`, wantOK: 1},
		{name: "quote before marker unknown", answer: `See “Alpha bravo delta.” [9]`, wantBad: 1},
		{name: "quote before marker paraphrase", answer: `See “Alpha foxtrot delta.” [1]`, wantBad: 1},
		{name: "mixed orders", answer: `“Alpha bravo delta.” [1] and [2] "Second passage here."`, wantOK: 2},
		{name: "prose with one quote and bare markers", answer: `Both passages agree [1] "Alpha bravo delta." The second extends it [2].`, wantOK: 2},
		{name: "named author then bare marker", answer: `Ford argues that the collective worker is capital's own product [1].`, wantOK: 1},
		{name: "named author then full-sentence quote", answer: `Ford writes, "Alpha bravo delta." [1]`, wantOK: 1},
		{name: "named author then quote then marker, no comma", answer: `As Ford puts it "Alpha bravo delta" [1].`, wantOK: 1},
		{name: "two named citations in one sentence", answer: `Ford claims one thing [1] and the second passage another [2].`, wantOK: 2},
		{name: "attribution of a commentary quoting a primary text", answer: `Ford, quoting Marx, reports that "Alpha bravo delta." [1]`, wantOK: 1},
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

func TestDenseCitationsSkipNoNumber(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "Alpha."},
		{Number: 2, Text: "Bravo."},
		{Number: 3, Text: "Charlie."},
		{Number: 4, Text: "Delta."},
		{Number: 5, Text: "Echo."},
		{Number: 6, Text: "Foxtrot."},
	}
	draft := "First claim [1]. Second claim [3]. Third claim [4]. Fourth claim [6]."
	ok, _ := Verify(draft, passages)
	out, dense := denseCitations(draft, passages, ok)
	if out != "First claim [1]. Second claim [2]. Third claim [3]. Fourth claim [4]." {
		t.Fatalf("answer = %q", out)
	}
	if dense[1] != 1 || dense[3] != 2 || dense[4] != 3 || dense[6] != 4 {
		t.Fatalf("map = %+v", dense)
	}
}

func TestDenseCitationsRemoveAnUnverifiedMarker(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "Alpha."},
		{Number: 2, Text: "Bravo."},
	}
	draft := `Real claim [1]. Invented claim [2] "words that are not there."`
	ok, bad := Verify(draft, passages)
	if len(bad) != 1 {
		t.Fatalf("bad = %+v", bad)
	}
	out, dense := denseCitations(draft, passages, ok)
	if strings.Contains(out, "[2]") {
		t.Fatalf("an unverified marker survived: %q", out)
	}
	if !strings.Contains(out, "Invented claim") {
		t.Fatalf("the claim itself must stay, only its marker goes: %q", out)
	}
	if dense[2] != 0 {
		t.Fatalf("a dropped marker got a number: %+v", dense)
	}
}

// TestDenseCitationsRepeatTheSameNumber keeps a passage cited twice on the same
// number: the second mention is the same source, not a new one.
func TestDenseCitationsRepeatTheSameNumber(t *testing.T) {
	passages := []Passage{{Number: 4, Text: "Delta."}}
	draft := "One point [4]. The same point again [4]."
	ok, _ := Verify(draft, passages)
	out, _ := denseCitations(draft, passages, ok)
	if out != "One point [1]. The same point again [1]." {
		t.Fatalf("answer = %q", out)
	}
}
