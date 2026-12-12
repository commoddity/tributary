package store

import (
	"strings"
	"testing"
)

func TestFilterSQLIsBalanced(t *testing.T) {
	filters := []Filter{
		{},
		{ProseOnly: true},
		{Kinds: []string{"book"}},
		{DocumentIDs: []int64{1, 2}},
		{ProseOnly: true, DocumentIDs: []int64{781}},
		{ProseOnly: true, Kinds: []string{"book"}, Sources: []string{"pg-1"}, Language: "en"},
		{Topics: []string{"value-form"}, Provider: "pg", Sources: []string{"pg-1"}},
	}
	for i, f := range filters {
		statement, _ := bm25SQL("query", f, 10)
		if opens, closes := strings.Count(statement, "("), strings.Count(statement, ")"); opens != closes {
			t.Fatalf("bm25 filter %d: %d open, %d close\n%s", i, opens, closes, statement)
		}
	}
}

func TestProseFilterExcludesApparatusAndStubs(t *testing.T) {
	statement, args := bm25SQL("query", Filter{ProseOnly: true}, 10)
	if !strings.Contains(statement, "section_path[array_length(section_path, 1)]") {
		t.Fatalf("the prose filter does not look at the section leaf:\n%s", statement)
	}
	if !strings.Contains(statement, "~ '^section [0-9]+$'") {
		t.Fatalf("the prose filter does not exclude unread placeholder headings:\n%s", statement)
	}
	if !strings.Contains(statement, "length(text) >= $") {
		t.Fatalf("the prose filter does not exclude label-sized chunks:\n%s", statement)
	}
	if len(args) < 3 {
		t.Fatalf("args = %v, want the title list and the length floor", args)
	}
}

// TestProseFilterIsOptOut keeps a caller that wants everything, such as a
// diagnostic or the admin UI, able to ask for it.
func TestProseFilterIsOptOut(t *testing.T) {
	statement, _ := bm25SQL("query", Filter{}, 10)
	if strings.Contains(statement, "section_path") {
		t.Fatalf("a request without ProseOnly filtered on structure:\n%s", statement)
	}
}
