//go:build integration

package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// TestReplacingAPlanTurnRewritesItInPlace is the fix for a reader adding a source
// to a plan and seeing nothing change.
//
// The chat card renders the stored plan turn, not the job's plan column. An edit
// updated the job and left the turn alone, so the reader was told what changed
// while looking at a card that had not. Rewriting the turn is what makes an edit
// visible, and it has to survive a reload — hence asserting through the same
// read path the page uses.
func TestReplacingAPlanTurnRewritesItInPlace(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "plan-turn-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	conv, err := st.StartResearchThread(ctx, owner, "How does extraction produce dependence?")
	if err != nil {
		t.Fatal(err)
	}
	jobID := uuid.New()
	if _, err := st.AppendResearchTurn(ctx, ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchPlan,
		Content: "the first plan",
		Payload: map[string]any{"job_id": jobID.String(), "method": "literature-review"},
	}); err != nil {
		t.Fatal(err)
	}

	// A second plan turn for a different job must not be touched: the update is
	// scoped by job id, and a naive "latest plan turn" would rewrite the wrong
	// one in a thread that holds two jobs.
	otherJob := uuid.New()
	if _, err := st.AppendResearchTurn(ctx, ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchPlan,
		Content: "another job's plan",
		Payload: map[string]any{"job_id": otherJob.String(), "method": "literature-review"},
	}); err != nil {
		t.Fatal(err)
	}

	updated, err := st.ReplaceResearchPlanTurn(ctx, conv, jobID, "the revised plan", map[string]any{
		"job_id": jobID.String(),
		"method": "compare-sources",
		"works":  []map[string]any{{"title": "Decolonial Marxism", "in_corpus": false}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Fatal("the plan turn was not found, so an edit would never show")
	}

	detail, err := st.GetConversation(ctx, owner, conv)
	if err != nil {
		t.Fatal(err)
	}
	var revised, untouched int
	for _, msg := range detail.Messages {
		if msg.Kind != MessageKindResearchPlan {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal(msg.Payload, &payload); err != nil {
			t.Fatalf("payload: %v", err)
		}
		if payload["job_id"] == jobID.String() {
			revised++
			if msg.Content != "the revised plan" {
				t.Fatalf("content = %q", msg.Content)
			}
			if payload["method"] != "compare-sources" {
				t.Fatalf("the payload was not rewritten: %+v", payload)
			}
			works, _ := payload["works"].([]any)
			if len(works) != 1 {
				t.Fatalf("the added source is not in the payload: %+v", payload)
			}
			continue
		}
		untouched++
		if msg.Content != "another job's plan" {
			t.Fatalf("another job's turn was rewritten: %q", msg.Content)
		}
	}
	if revised != 1 || untouched != 1 {
		t.Fatalf("revised %d untouched %d, want 1 and 1", revised, untouched)
	}

	// A job with no plan turn is not an error: an API-only job has none, and the
	// edit that produced it must not fail for that.
	missing, err := st.ReplaceResearchPlanTurn(ctx, conv, uuid.New(), "x", map[string]any{"job_id": "none"})
	if err != nil {
		t.Fatalf("a missing plan turn failed the edit: %v", err)
	}
	if missing {
		t.Fatal("a missing plan turn reported as updated")
	}
}
