package store

import (
	"strings"
	"testing"

	"github.com/pgvector/pgvector-go"
)

func TestFilterSQLIsBalanced(t *testing.T) {
	filters := []Filter{
		{},
		{ProseOnly: true},
		{Kinds: []string{"book"}},
		{DocumentIDs: []int64{1, 2}},
		{ExcludeDocumentIDs: []int64{9, 10}},
		{ProseOnly: true, DocumentIDs: []int64{781}},
		{ProseOnly: true, ExcludeDocumentIDs: []int64{781}},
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
	if strings.Contains(statement, "~ '^section [0-9]+$'") {
		t.Fatalf("the prose filter must keep a bare Section N path, which page-per-file books carry in every section:\n%s", statement)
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

func TestExcludeDocumentIDsFilter(t *testing.T) {
	statement, args := bm25SQL("query", Filter{ExcludeDocumentIDs: []int64{9, 10}}, 10)
	if !strings.Contains(statement, "AND NOT (document_id = ANY($2::bigint[]))") {
		t.Fatalf("bm25 ExcludeDocumentIDs did not add the predicate:\n%s", statement)
	}
	ids, ok := args[1].([]int64)
	if !ok || len(ids) != 2 || ids[0] != 9 || ids[1] != 10 {
		t.Fatalf("args[1] = %#v, want [9 10]", args[1])
	}
	vector, vectorArgs := vectorSQL(pgvector.HalfVector{}, 1, Filter{ExcludeDocumentIDs: []int64{9}}, 10)
	if !strings.Contains(vector, "AND NOT (document_id = ANY($3::bigint[]))") {
		t.Fatalf("vector ExcludeDocumentIDs did not add the predicate:\n%s", vector)
	}
	if len(vectorArgs) < 4 {
		t.Fatalf("vector args = %v, want the excluded id", vectorArgs)
	}
	joined, _ := vectorSQL(pgvector.HalfVector{}, 1, Filter{ExcludeDocumentIDs: []int64{9}, ProseOnly: true}, 10)
	if !strings.Contains(joined, "AND NOT (e.document_id = ANY($3::bigint[]))") {
		t.Fatalf("joined vector query did not qualify the predicate:\n%s", joined)
	}
}

func TestNewsFilterIsOptIn(t *testing.T) {
	plain, args := bm25SQL("query", Filter{}, 10)
	if strings.Contains(plain, "filter_journalism") {
		t.Fatalf("a request that did not exclude news filtered on it:\n%s", plain)
	}
	if len(args) != 2 {
		t.Fatalf("an unfiltered request carried %d args, want the query and the limit", len(args))
	}
	excluded, args := bm25SQL("query", Filter{ExcludeNews: true}, 10)
	if !strings.Contains(excluded, "filter_journalism = false") {
		t.Fatalf("ExcludeNews did not add the predicate:\n%s", excluded)
	}
	if len(args) != 2 {
		t.Fatalf("the predicate needs no argument, so args = %v", args)
	}
	vector, _ := vectorSQL(pgvector.HalfVector{}, 1, Filter{ExcludeNews: true}, 10)
	if !strings.Contains(vector, "AND filter_journalism = false") {
		t.Fatalf("the vector query did not carry the predicate:\n%s", vector)
	}
	joined, _ := vectorSQL(pgvector.HalfVector{}, 1, Filter{ExcludeNews: true, ProseOnly: true}, 10)
	if !strings.Contains(joined, "AND e.filter_journalism = false") {
		t.Fatalf("the joined vector query did not qualify the predicate:\n%s", joined)
	}
}
