package cli

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestGoldWarnings_namesAbsentDocuments(t *testing.T) {
	set := evals.Set{Questions: []evals.Question{
		{ID: "q1", Gold: []evals.GoldItem{{Provider: "sample", ExternalID: "pg-missing"}}},
	}}
	got := evals.MissingGoldWarnings(set, map[string]evals.DocumentRef{})
	if len(got) != 1 || !strings.Contains(got[0], "sample/pg-missing") {
		t.Fatalf("warnings = %v, want one naming sample/pg-missing", got)
	}
	got = evals.MissingGoldWarnings(set, map[string]evals.DocumentRef{
		"sample/pg-missing": {DocumentID: 1, Provider: "sample", ExternalID: "pg-missing"},
	})
	if len(got) != 0 {
		t.Fatalf("warnings = %v, want none when every gold key resolves", got)
	}
}
