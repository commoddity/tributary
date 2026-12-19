package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestParseBaselines covers the closed set a run may compare, and the rejection
// that keeps a typo from quietly producing an empty comparison.
func TestParseBaselines(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []evals.Baseline
		wantErr string
	}{
		{
			name: "all four",
			in:   "research,grounded,plain_llm,clarification",
			want: []evals.Baseline{
				evals.BaselineClarification, evals.BaselineGrounded, evals.BaselinePlainLLM, evals.BaselineResearch,
			},
		},
		{
			name: "all three",
			in:   "research,grounded,plain_llm",
			want: []evals.Baseline{
				evals.BaselineGrounded, evals.BaselinePlainLLM, evals.BaselineResearch,
			},
		},
		{
			name: "sorted, so a report cannot vary between runs",
			in:   "research, plain_llm",
			want: []evals.Baseline{evals.BaselinePlainLLM, evals.BaselineResearch},
		},
		{
			name: "duplicates collapse",
			in:   "research,research, research",
			want: []evals.Baseline{evals.BaselineResearch},
		},
		{
			name: "empty means none",
			in:   "",
			want: nil,
		},
		{
			name: "spaces and blank entries are ignored",
			in:   " , research , ",
			want: []evals.Baseline{evals.BaselineResearch},
		},
		{
			name:    "an unknown name is named in the error",
			in:      "research,quick",
			wantErr: `quick`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evals.ParseBaselines(tt.in)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error for %q", tt.in)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not name %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseBaselines: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("baselines = %v, want %v", got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("baselines = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestParseBaselines_clarificationScoresAnswersNotRetrieval(t *testing.T) {
	b := evals.BaselineClarification
	if !b.ScoresAnswers() {
		t.Fatal("clarification must produce a judged answer")
	}
	if b.ScoresRetrieval() {
		t.Fatal("clarification searches only a report's cited documents, so it has no gold retrieval score")
	}
}

func TestParseBaselines_rejectsTheRetiredNames(t *testing.T) {
	for _, name := range []string{"quick", "external_search"} {
		if _, err := evals.ParseBaselines(name); err == nil {
			t.Fatalf("the retired %q name must be rejected, not aliased", name)
		}
	}
}

// TestBaselines_stayInsideThisInstance is the agnosticism rule, asserted.
func TestBaselines_stayInsideThisInstance(t *testing.T) {
	known := evals.KnownBaselines()
	want := []string{"clarification", "grounded", "plain_llm", "research"}
	if len(known) != len(want) {
		t.Fatalf("baselines = %v, want exactly %v", known, want)
	}
	for i := range want {
		if known[i] != want[i] {
			t.Fatalf("baselines = %v, want %v", known, want)
		}
	}
}
