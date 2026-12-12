package research

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestAFollowUpKeepsItsParentsScope(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	scope := store.DefaultScope()
	scope.Kinds = []string{"book"}
	scope.IncludeJournalism = false
	if err := mem.SetScope(context.Background(), parent.ID, scope); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{string(raw)}},
		MethodNames: []string{"literature-review"},
	}
	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "Widen this"})
	if err != nil {
		t.Fatal(err)
	}
	stored := mem.jobs[view.ID]
	if stored == nil {
		t.Fatal("the follow-up was not created")
	}
	if stored.Scope.IncludeJournalism {
		t.Fatal("the follow-up dropped the parent's news choice")
	}
	if !slices.Equal(stored.Scope.Kinds, []string{"book"}) {
		t.Fatalf("kinds = %v, want the parent's [book] rather than a re-resolution", stored.Scope.Kinds)
	}
}
