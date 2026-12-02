package store

import (
	"strings"
	"testing"
)

func TestCandidateSQL(t *testing.T) {
	quoted := `qu"ote`
	sql, args := bm25SQL(quoted, Filter{}, 10)
	if strings.Contains(sql, quoted) {
		t.Fatalf("query text interpolated: %s", sql)
	}
	found := false
	for _, arg := range args {
		if s, ok := arg.(string); ok && s == quoted {
			found = true
		}
	}
	if !found {
		t.Fatal("quoted query was not an argument")
	}
	if strings.Contains(sql, "filter_kind") {
		t.Fatalf("empty filter includes filter_kind: %s", sql)
	}
	sql, _ = bm25SQL("birds", Filter{Topics: []string{"fiction", "essay"}}, 10)
	if strings.Count(sql, "= ANY(filter_topics)") != 2 {
		t.Fatalf("topics sql = %s", sql)
	}
}
