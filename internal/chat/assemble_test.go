package chat

import (
	"testing"

	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

func TestAssemble_numbering(t *testing.T) {
	exp := []ExpandedHit{
		{Hit: search.Hit{ChunkIDs: []int64{3}}, Unit: reading.Unit{Text: "c"}},
		{Hit: search.Hit{ChunkIDs: []int64{2}}, Unit: reading.Unit{Text: "b"}},
		{Hit: search.Hit{ChunkIDs: []int64{2, 3}}, Unit: reading.Unit{Text: "dup"}},
	}
	got := Assemble(exp)
	if len(got) != 3 || got[0].Number != 1 || got[0].Text != "b" || got[2].Number != 3 {
		t.Fatalf("%+v", got)
	}
}
