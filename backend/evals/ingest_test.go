package evals

import (
	"testing"

	"github.com/commoddity/tributary/backend/corpus"
)

func bodyWith(paths ...string) corpus.Body {
	var secs []corpus.Section
	for i, p := range paths {
		secs = append(secs, corpus.Section{
			Path: []string{p}, Title: p,
			Text: "A paragraph of prose that is long enough to be a real section body. " + string(rune('a'+i%26)),
		})
	}
	return corpus.Body{Sections: secs}
}

func TestIngestEval_failsOnBarePaths(t *testing.T) {
	score := ScoreIngest(bodyWith("Section 1", "Section 2"))
	if score.BarePaths != 2 {
		t.Fatalf("bare paths = %d, want 2", score.BarePaths)
	}
	if !SurveyGateFails(score) {
		t.Fatal("gate should fail on bare Section N paths")
	}
}

func TestIngestEval_countsNamedSections(t *testing.T) {
	score := ScoreIngest(bodyWith("Introduction", "Chapter One: The Orchard", "Notes"))
	if score.BarePaths != 0 {
		t.Fatalf("bare paths = %d, want 0", score.BarePaths)
	}
	if score.ChaptersFound != 3 {
		t.Fatalf("chapters = %d, want 3", score.ChaptersFound)
	}
	if !score.NamedReachable {
		t.Fatal("named chapter should be reachable")
	}
	if SurveyGateFails(score) {
		t.Fatal("named sections should pass the gate")
	}
}

func TestIngestEval_apparatusShare(t *testing.T) {
	score := ScoreIngest(bodyWith("Introduction", "Contents", "Notes", "Chapter Two"))
	if score.Apparatus != 2 {
		t.Fatalf("apparatus = %d, want 2", score.Apparatus)
	}
	if score.ApparatusShare < 0.49 || score.ApparatusShare > 0.51 {
		t.Fatalf("apparatus share = %.2f, want 0.5", score.ApparatusShare)
	}
}

func TestIngestEval_distinctPaths(t *testing.T) {
	b := bodyWith("Chapter One", "Chapter One", "Chapter Two")
	score := ScoreIngest(b)
	if score.DistinctPaths != 2 {
		t.Fatalf("distinct = %d, want 2", score.DistinctPaths)
	}
}

func TestIngestEval_cells(t *testing.T) {
	tests := []struct {
		name string
		body corpus.Body
		want []string
	}{
		{
			name: "page per file",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Section 1"}, Title: "Section 1", Text: "Page 1\nSome text."},
				{Path: []string{"Section 2"}, Title: "Section 2", Text: "Page 2\nMore text."},
			}},
			want: []string{"page-per-file", "bare-paths", "bare-labels"},
		},
		{
			name: "nav in spine",
			body: bodyWith("Contents", "Chapter One"),
			want: []string{"nav-in-spine", "apparatus"},
		},
		{
			name: "one document one section",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Section 1"}, Title: "Section 1", Text: "The whole book."},
			}},
			want: []string{"one-document", "bare-paths", "bare-labels", "one-section-no-signal"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShapeFlags(ScoreIngest(tt.body))
			for _, w := range tt.want {
				found := false
				for _, g := range got {
					if g == w {
						found = true
					}
				}
				if !found {
					t.Fatalf("shapes = %v, missing %q", got, w)
				}
			}
		})
	}
}

func TestSurveyExitCodeIgnoresOneSectionBook(t *testing.T) {
	score := ScoreIngest(corpus.Body{Sections: []corpus.Section{
		{Path: []string{"Section 1"}, Title: "Section 1", Text: "A genuinely one-section pamphlet."},
	}})
	if SurveyGateFails(score) {
		t.Fatal("a one-section book must not fail the survey gate")
	}
}

func TestSurveyReportsPagePerFile(t *testing.T) {
	b := corpus.Body{}
	for i := 0; i < 5; i++ {
		title := "Section " + string(rune('1'+i))
		b.Sections = append(b.Sections, corpus.Section{
			Path: []string{title}, Title: title,
			Text: "Page " + string(rune('1'+i)) + "\nPage body text.",
		})
	}
	score := ScoreIngest(b)
	if score.PagePerFileShare < 0.99 {
		t.Fatalf("page per file share = %.2f, want 1", score.PagePerFileShare)
	}
	if SurveyGateFails(score) {
		t.Fatal("a labelled page-per-file book must pass the gate")
	}
}

func TestSurveyReportsNavInSpine(t *testing.T) {
	score := ScoreIngest(bodyWith("Contents", "Chapter One"))
	if !score.NavInSpine {
		t.Fatal("nav in spine not reported")
	}
}

func TestSurveyReportsBareLabels(t *testing.T) {
	score := ScoreIngest(bodyWith("Chapter", "Part", "Section 4"))
	if score.BareLabels != 3 {
		t.Fatalf("bare labels = %d, want 3", score.BareLabels)
	}
}

func TestSurveyReportsPagePerFileFromShape(t *testing.T) {
	b := corpus.Body{Meta: corpus.ArtifactMeta{Shape: corpus.ShapePagePerFile}}
	for i := 0; i < 5; i++ {
		title := "Section " + string(rune('1'+i))
		b.Sections = append(b.Sections, corpus.Section{
			Path: []string{title}, Title: title,
			Text: "Page body text without a running head.",
		})
	}
	score := ScoreIngest(b)
	if score.PagePerFileShare < 0.99 {
		t.Fatalf("page per file share = %.2f, want 1 from the declared shape", score.PagePerFileShare)
	}
	if SurveyGateFails(score) {
		t.Fatal("a page-per-file book is labelled as that shape and must pass the gate")
	}
}
