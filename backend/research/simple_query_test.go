package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

const stagedOpenQuestions = "Please address these open questions:\n- Does framing shape belief?\n- Did wartime cues dominate?\n"

const stagedDisagreements = "Resolve these disagreements from the earlier report:\n- Whether the effect is framing or prior belief\n- Which evidence settles it\n"

func TestSimpleAskableQuestionTurnsGapStatementsIntoQuestions(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "they do not compare",
			in:   "They do not compare gendered effects of flood displacement on river towns.",
			want: "What are the gendered effects of flood displacement on river towns?",
		},
		{
			name: "passages do not quantify",
			in:   "The passages do not quantify household income after the flood.",
			want: "What is the scale of household income after the flood?",
		},
		{
			name: "they do not establish whether",
			in:   "They do not establish whether compensation can alter the outcomes described.",
			want: "Can compensation alter the outcomes described?",
		},
		{
			name: "a plain question is untouched",
			in:   "Does framing shape belief?",
			want: "Does framing shape belief?",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := simpleAskableQuestion(tt.in); got != tt.want {
				t.Fatalf("simpleAskableQuestion(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanSimpleQuestionStripsTheStagingBoilerplate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "open questions block",
			in:   stagedOpenQuestions,
			want: "Does framing shape belief? Did wartime cues dominate?",
		},
		{
			name: "disagreement block",
			in:   stagedDisagreements,
			want: "Whether the effect is framing or prior belief Which evidence settles it",
		},
		{
			name: "both blocks",
			in:   stagedOpenQuestions + "\n" + stagedDisagreements,
			want: "Does framing shape belief? Did wartime cues dominate? Whether the effect is framing or prior belief Which evidence settles it",
		},
		{
			name: "a plain question is untouched",
			in:   "What does the corpus say about unequal exchange?",
			want: "What does the corpus say about unequal exchange?",
		},
		{
			name: "a header with no bullets",
			in:   "Please address these open questions:",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanSimpleQuestion(tt.in); got != tt.want {
				t.Fatalf("cleanSimpleQuestion(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

type rewriteModel struct {
	response string
	prompts  []string
}

func (m *rewriteModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	if len(req.Messages) > 0 {
		m.prompts = append(m.prompts, req.Messages[0].Content)
	}
	return model.GenerateResponse{Text: m.response, Provider: "fake", Model: "fake"}, nil
}

func (m *rewriteModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestRewriteSimpleQueriesAsksForFocusedQueries(t *testing.T) {
	m := &rewriteModel{response: `{"queries":["framing effects on belief","prior beliefs wartime cues","experimental evidence framing"]}`}
	queries, err := rewriteSimpleQueries(context.Background(), m, prompts.Loader{}, "Does framing shape belief?", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 3 {
		t.Fatalf("queries = %v, want three", queries)
	}
	if len(m.prompts) != 1 || !strings.Contains(m.prompts[0], simpleQueryRewriteMarker) {
		t.Fatalf("the rewrite prompt does not carry its marker: %q", m.prompts)
	}
	if strings.Contains(strings.Join(queries, " "), "Does framing shape belief") {
		t.Fatalf("the raw question was used as a query: %v", queries)
	}
}

func TestRewriteSimpleQueriesDropsNegationAndFraming(t *testing.T) {
	m := &rewriteModel{response: `{"queries":["framing effects on belief","the corpus does not cover framing","Please address these open questions about framing","prior beliefs and wartime cues"]}`}
	queries, err := rewriteSimpleQueries(context.Background(), m, prompts.Loader{}, "Does framing shape belief?", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range queries {
		lower := strings.ToLower(query)
		for _, banned := range []string{"does not cover", "please address", "the corpus does not"} {
			if strings.Contains(lower, banned) {
				t.Fatalf("query %q still carries %q", query, banned)
			}
		}
	}
	if len(queries) != 2 {
		t.Fatalf("queries = %v, want the two usable ones", queries)
	}
}

func TestRewriteSimpleQueriesFallsBackToTheCleanedQuestion(t *testing.T) {
	m := &rewriteModel{response: `{"queries":[]}`}
	queries, err := rewriteSimpleQueries(context.Background(), m, prompts.Loader{}, "Does framing shape belief?", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 1 || queries[0] != "Does framing shape belief?" {
		t.Fatalf("queries = %v, want the cleaned question", queries)
	}
}

func TestRewriteSimpleQueriesCarriesTheParentContinuation(t *testing.T) {
	m := &rewriteModel{response: `{"queries":["gendered flood displacement","women after the flood"]}`}
	continuation := "\n\nThis turn continues a finished simple-retrieval answer on: How does flooding reshape river towns?"
	queries, err := rewriteSimpleQueries(context.Background(), m, prompts.Loader{},
		"They do not compare gendered effects of flood displacement on river towns.", continuation)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.prompts) != 1 {
		t.Fatalf("rewrite prompts = %d, want 1", len(m.prompts))
	}
	if !strings.Contains(m.prompts[0], "How does flooding reshape river towns?") {
		t.Fatalf("rewrite prompt omitted the parent question: %q", m.prompts[0])
	}
	if !strings.Contains(m.prompts[0], "What are the gendered effects of flood displacement on river towns?") {
		t.Fatalf("rewrite prompt still asked the gap statement: %q", m.prompts[0])
	}
	if strings.Contains(strings.ToLower(strings.Join(queries, " ")), "they do not") {
		t.Fatalf("queries = %v, want the gap statement rewritten", queries)
	}
}

func TestRewriteSimpleQueriesCapsAtThree(t *testing.T) {
	m := &rewriteModel{response: `{"queries":["a","b","c","d","e"]}`}
	queries, err := rewriteSimpleQueries(context.Background(), m, prompts.Loader{}, "q", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 3 {
		t.Fatalf("queries = %v, want three", queries)
	}
}

func TestSimpleNotCoveredFromNamesTheQueriesTried(t *testing.T) {
	trail := []searchTrailEntry{
		{Query: "framing effects on belief", Hits: 4, Kept: 0, Source: "rewrite"},
		{Query: "prior beliefs wartime cues", Hits: 2, Kept: 0, Source: "retry"},
	}
	got := simpleNotCoveredFrom(trail)
	for _, want := range []string{"framing effects on belief", "prior beliefs wartime cues"} {
		if !strings.Contains(got, want) {
			t.Fatalf("no-answer sentence %q does not name %q", got, want)
		}
	}
	if strings.Contains(got, "does not cover this question") {
		t.Fatalf("the flat sentence survived a searched trail: %q", got)
	}
}

func TestSimpleNotCoveredFromKeepsTheFlatSentenceForAnEmptyTrail(t *testing.T) {
	if got := simpleNotCoveredFrom(nil); got != simpleNotCovered {
		t.Fatalf("empty trail = %q, want %q", got, simpleNotCovered)
	}
}

func TestDedupeAdjacentMarkersDropsARepeatedSentenceMarker(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "the same marker on two consecutive sentences keeps one",
			in:   "The mechanism is unequal exchange [1]. It runs through prices [1].",
			want: "The mechanism is unequal exchange [1]. It runs through prices.",
		},
		{
			name: "distinct markers both survive",
			in:   "The mechanism is unequal exchange [1]. It runs through prices [2].",
			want: "The mechanism is unequal exchange [1]. It runs through prices [2].",
		},
		{
			name: "a marker followed by two keeps both",
			in:   "It is a different claim [1][2]. It runs through prices [2].",
			want: "It is a different claim [1][2]. It runs through prices [2].",
		},
		{
			name: "a single sentence is untouched",
			in:   "One point, cited once [1].",
			want: "One point, cited once [1].",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dedupeAdjacentMarkers(tt.in); got != tt.want {
				t.Fatalf("dedupeAdjacentMarkers(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
