//go:build integration

package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTraceRoundTripsInArrivalOrder(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "trace-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_events WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM research_jobs WHERE owner_subject = $1", owner)
	})

	job, err := st.CreateResearchJob(ctx, owner, "a question", "literature-review", uuid.Nil, nil, 0.25, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	events := []struct {
		stage, sub, kind string
		turn             int
		payload          map[string]any
	}{
		{stage: "planning", kind: "plan", payload: map[string]any{"prompt": "the plan prompt"}},
		{stage: "harvesting", sub: "sq1", turn: 1, kind: "query", payload: map[string]any{"query": "first"}},
		{stage: "harvesting", sub: "sq2", turn: 1, kind: "query", payload: map[string]any{"query": "second"}},
	}
	for _, e := range events {
		raw, merr := json.Marshal(e.payload)
		if merr != nil {
			t.Fatal(merr)
		}
		if serr := st.SaveTrace(ctx, job.ID, e.stage, e.sub, e.turn, e.kind, raw); serr != nil {
			t.Fatal(serr)
		}
	}

	got, err := st.ListTrace(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(events) {
		t.Fatalf("rows = %d, want %d", len(got), len(events))
	}
	for i, row := range got {
		if row.Kind != events[i].kind || row.SubQuestionID != events[i].sub {
			t.Fatalf("row %d = %+v, want %+v", i, row, events[i])
		}
		var payload map[string]any
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			t.Fatalf("payload: %v", err)
		}
		if payload["query"] != events[i].payload["query"] {
			t.Fatalf("row %d payload = %v", i, payload)
		}
	}
	if !(got[0].ID < got[1].ID && got[1].ID < got[2].ID) {
		t.Fatalf("ids are not ascending: %d %d %d", got[0].ID, got[1].ID, got[2].ID)
	}
}
