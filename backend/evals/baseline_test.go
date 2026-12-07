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
			in:   "research,grounded,plain_llm,external_search",
			want: []evals.Baseline{
				evals.BaselineExternalSearch, evals.BaselineGrounded,
				evals.BaselinePlainLLM, evals.BaselineResearch,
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

// TestParseBaselines_rejectsTheRetiredName records that `quick` named a UI path
// the product removed. Accepting it would make an old command line silently
// compare nothing.
func TestParseBaselines_rejectsTheRetiredName(t *testing.T) {
	if _, err := evals.ParseBaselines("quick"); err == nil {
		t.Fatal("the retired `quick` name must be rejected, not aliased")
	}
}
