package research

import (
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

var reportedPairs = []struct {
	name  string
	first search.Work
	last  search.Work
	want  string
}{
	{
		name: "an anniversary work beside its subject",
		first: search.Work{
			Title: "MARCHETTI 150", Authors: []string{"The Lantern Institute"},
			Summary: "A centenary volume reading Marchetti's early essays.",
		},
		last: search.Work{
			Title: "Letters on the Commune", Authors: []string{"R. Marchetti"},
			Summary: "Letters written across the spring of the uprising.",
		},
		want: "anniversary work",
	},
	{
		name: "a synopsis beside the work it summarises",
		first: search.Work{
			Title: "Synopsis of the Ledger", Authors: []string{"F. Ellery"},
			Summary: "An 1868 synopsis of the ledger, arranged for new readers.",
		},
		last: search.Work{
			Title: "The Ledger - Volume II", Authors: []string{"K. Mercer"},
			Summary: "The circulation of goods across three circuits.",
		},
		want: "title overlap",
	},
	{
		name: "one author on both sides",
		first: search.Work{
			Title: "The Quiet Century", Authors: []string{"H. Vandermeer"},
			Summary: "A long peace examined year by year.",
		},
		last: search.Work{
			Title: "Notes on the Harvest", Authors: []string{"H. Vandermeer"},
			Summary: "Grain, rent and the lean seasons.",
		},
		want: "same author",
	},
}

func TestPairRejectionNamesWhyTwoWorksMustNotBeCompared(t *testing.T) {
	for _, tt := range reportedPairs {
		t.Run(tt.name, func(t *testing.T) {
			if got := pairRejection(tt.first, tt.last); got != tt.want {
				t.Fatalf("pairRejection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPairRejectionAcceptsAGenuineDisagreement(t *testing.T) {
	first := search.Work{
		Title: "Small Wars", Authors: []string{"E. Varela"},
		Summary: "Scattered skirmishes as the core of a campaign.",
	}
	last := search.Work{
		Title: "The Long Campaign", Authors: []string{"T. Okonkwo"},
		Summary: "A drawn-out war fought from rural bases.",
	}
	if got := pairRejection(first, last); got != "" {
		t.Fatalf("a genuine pair was refused as %q", got)
	}
}

func TestPairRejectionSeesACompanionByItsSummary(t *testing.T) {
	companion := search.Work{
		Title: "Reading the Masterwork", Authors: []string{"F. Ellery"},
		Summary: "A companion to the essay on rent, arranged for new readers.",
	}
	subject := search.Work{
		Title: "An Essay on Rent", Authors: []string{"K. Mercer"},
		Summary: "Ground rent examined in order.",
	}
	if got := pairRejection(companion, subject); got != "companion" {
		t.Fatalf("pairRejection = %q, want companion", got)
	}
}

func TestPairRejectionLooksAtTheSummaryNotTheAuthor(t *testing.T) {
	anniversary := search.Work{
		Title: "The Commune at 150", Authors: []string{"V. Ostrander"},
		Summary: "Seventy-two days of a city government.",
	}
	unrelated := search.Work{
		Title: "The Civil War in the Provinces", Authors: []string{"K. Mercer"},
		Summary: "An address on the uprising.",
	}
	if got := pairRejection(anniversary, unrelated); got != "" {
		t.Fatalf("an unrelated work was refused as %q", got)
	}
}

func TestPairRejectionSeesAnAnniversaryTitleBuiltOnTheAuthor(t *testing.T) {
	anniversary := search.Work{
		Title: "MARCHETTI 150", Authors: []string{"The Lantern Institute"},
		Summary: "A centenary volume on Marchetti's thought.",
	}
	subject := search.Work{
		Title: "What the Party Is For", Authors: []string{"R. Marchetti"},
		Summary: "The party as the vehicle of a movement.",
	}
	if got := pairRejection(anniversary, subject); got != "anniversary work" {
		t.Fatalf("pairRejection = %q, want anniversary work", got)
	}
}

func TestWordRootFindsTheSameRoot(t *testing.T) {
	cases := map[string]string{
		"marchettism": "marchett", "marchettist": "marchett", "mercerist": "mercer",
		"mercer": "mercer", "mercers": "mercer",
	}
	for word, want := range cases {
		if got := wordRoot(word); got != want {
			t.Fatalf("wordRoot(%q) = %q, want %q", word, got, want)
		}
	}
}
