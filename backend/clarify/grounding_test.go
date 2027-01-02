package clarify

import (
	"strings"
	"testing"
)

func TestSplitSentencesKeepsCitationsAndQuotesWhole(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "two sentences with trailing citations",
			text: "The rate rose [1]. It later fell [2].",
			want: []string{"The rate rose [1].", "It later fell [2]."},
		},
		{
			name: "citation marker after period stays with preceding sentence",
			text: "The rate rose. [1] It later fell.",
			want: []string{"The rate rose.[1]", "It later fell."},
		},
		{
			name: "quoted multi-sentence span is not split",
			text: `The report calls it "a turning point. A new beginning." [1].`,
			want: []string{`The report calls it "a turning point. A new beginning." [1].`},
		},
		{
			name: "abbreviation does not split",
			text: "A. Writer argued e.g. that it held [1].",
			want: []string{"A. Writer argued e.g. that it held [1]."},
		},
		{
			name: "heading stays whole",
			text: "## What the sources say",
			want: []string{"## What the sources say"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitSentences(tc.text)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d sentences %q, want %d %q", len(got), got, len(tc.want), tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("sentence %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestSentenceGroundingFlagsMissingFigureAndQuote(t *testing.T) {
	cited := []string{"The Act of 1934 raised the rate to 12.5% and banned exports."}
	cases := []struct {
		name      string
		sentence  string
		wantCount int
		wantValue string
	}{
		{
			name:      "figure and quote present pass",
			sentence:  `The Act of 1934 raised the rate to 12.5% [1], a rule that "banned exports" [1].`,
			wantCount: 0,
		},
		{
			name:      "missing year flagged",
			sentence:  "The Act of 1945 raised the rate [1].",
			wantCount: 1,
			wantValue: "1945",
		},
		{
			name:      "missing quote flagged",
			sentence:  `It said the rule "banned all imports across the colonies and every port" [1].`,
			wantCount: 1,
			wantValue: "banned all imports",
		},
		{
			name:      "citation marker digits ignored as figure",
			sentence:  "The rule applied [3887].",
			wantCount: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SentenceGrounding(tc.sentence, cited)
			if len(got) != tc.wantCount {
				t.Fatalf("got %+v, want %d findings", got, tc.wantCount)
			}
			if tc.wantValue != "" && !strings.Contains(got[0].Value, tc.wantValue) {
				t.Errorf("value = %q, want it to contain %q", got[0].Value, tc.wantValue)
			}
		})
	}
}

func TestSentenceNeedsCitationHonoursExemptions(t *testing.T) {
	cases := []struct {
		name     string
		sentence string
		resolved bool
		want     bool
	}{
		{name: "cited sentence passes", sentence: "The rate rose [1].", resolved: true},
		{name: "uncited factual sentence flagged", sentence: "The rate rose sharply.", want: true},
		{name: "question exempt", sentence: "Why did the rate rise?"},
		{name: "heading exempt", sentence: "## Findings"},
		{name: "transition exempt", sentence: "In contrast, the evidence is thin."},
		{name: "inference exempt", sentence: "Read together, these suggest a shift."},
		{name: "limiting exempt", sentence: "The sources do not settle whether the rate rose."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SentenceNeedsCitation(tc.sentence, tc.resolved); got != tc.want {
				t.Errorf("SentenceNeedsCitation(%q) = %v, want %v", tc.sentence, got, tc.want)
			}
		})
	}
}

func TestVagueContradictionSubjectAndSameEvidence(t *testing.T) {
	if !VagueContradictionSubject("The passages disagree about the cause.") {
		t.Error("vague subject not flagged")
	}
	if VagueContradictionSubject("Smith and Jones disagree about the cause.") {
		t.Error("named works were flagged as vague")
	}
	if !SameEvidenceSides([]int64{1, 2}, []int64{2, 1}) {
		t.Error("identical evidence sets not detected")
	}
	if SameEvidenceSides([]int64{1}, []int64{2}) {
		t.Error("different evidence sets reported identical")
	}
}

func TestReportedContradictionClaim(t *testing.T) {
	tests := []struct {
		name    string
		claim   string
		authors []string
		want    bool
	}{
		{name: "reports another author's view", claim: "A. Commentator reports B. Author's view that the river rose.", authors: []string{"A. Commentator"}, want: true},
		{name: "according to another author", claim: "According to B. Author, the river rose.", authors: []string{"A. Commentator"}, want: true},
		{name: "named view of someone else", claim: "In B. Author's view the river rose.", authors: []string{"A. Commentator"}, want: true},
		{name: "cited author asserts", claim: "A. Commentator argues that the river rose.", authors: []string{"A. Commentator"}, want: false},
		{name: "plain claim", claim: "The river rose.", authors: []string{"A. Commentator"}, want: false},
		{name: "cited author's own view", claim: "In A. Commentator's view the river rose.", authors: []string{"A. Commentator"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReportedContradictionClaim(tt.claim, tt.authors); got != tt.want {
				t.Fatalf("ReportedContradictionClaim(%q) = %v, want %v", tt.claim, got, tt.want)
			}
		})
	}
}

func TestFormatPassagesLabelsSiblingChunks(t *testing.T) {
	ps := []Passage{
		{Number: 1, DocumentID: 7, Title: "One", Text: "First passage."},
		{Number: 2, DocumentID: 8, Title: "Two", Text: "Elsewhere."},
		{Number: 3, DocumentID: 7, Title: "One", Text: "Second passage."},
	}
	out := formatPassages(ps)
	if !strings.Contains(out, "Same document as [1], a different passage: cite this id only for what this passage says.\nSecond passage.") {
		t.Errorf("sibling passage not labelled:\n%s", out)
	}
	if strings.Contains(out, "Same document as [8]") || strings.Contains(out, "Same document as [1], a different passage: cite this id only for what this passage says.\nElsewhere.") {
		t.Errorf("a different document was labelled as a sibling:\n%s", out)
	}
	if got := strings.Count(out, "Same document as"); got != 1 {
		t.Errorf("sibling labels = %d, want 1", got)
	}
}

func TestUngroundedNameFlagsAFabricatedSurname(t *testing.T) {
	tests := []struct {
		name    string
		sent    string
		authors []string
		texts   []string
		want    string
	}{
		{
			name:    "the passage names Hecht, the sentence invents Hechter",
			sent:    "Hechter's account adds an internal cause on top: by 1966 the bureaucracy had grown [5].",
			authors: []string{"Izaak Hecht"},
			texts:   []string{"Izaak Hecht describes the postcolonial reconstruction of Ghana."},
			want:    "Hechter",
		},
		{
			name:    "the author's own surname is grounded",
			sent:    "Hecht's account adds an internal cause on top [5].",
			authors: []string{"Izaak Hecht"},
			texts:   []string{"Izaak Hecht describes the postcolonial reconstruction of Ghana."},
		},
		{
			name:    "a name carried in the passage text is grounded",
			sent:    "Rodney argues the burden fell on the peasantry [4].",
			authors: []string{"Walter Rodney"},
			texts:   []string{"Walter Rodney argues the burden fell on the peasantry."},
		},
		{
			name:    "an ordinary capitalised word is not a name",
			sent:    "The account argues the state grew [2].",
			authors: []string{"Izaak Hecht"},
			texts:   []string{"The state grew."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UngroundedName(tt.sent, tt.authors, tt.texts); got != tt.want {
				t.Fatalf("UngroundedName = %q, want %q", got, tt.want)
			}
		})
	}
}
