package research

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

func at(ms int64) time.Time {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return base.Add(time.Duration(ms) * time.Millisecond)
}

func TestSummarizeTraceComputesStagesKindsGapsSlowestAndCriticalPath(t *testing.T) {
	trace := []BundleTrace{
		{ID: 1, At: at(0), StartedAt: at(0), FinishedAt: at(1000), DurationMS: 1000, Stage: "planning", Kind: "plan"},
		{ID: 2, At: at(2000), StartedAt: at(2000), FinishedAt: at(4000), DurationMS: 2000, Stage: "harvesting", Kind: "query", SubQuestionID: "sq1", Turn: 1},
		{ID: 3, At: at(3000), StartedAt: at(3000), FinishedAt: at(7000), DurationMS: 4000, Stage: "harvesting", Kind: "read", SubQuestionID: "sq2", Turn: 1},
	}
	timing := summarizeTrace(trace)
	if timing == nil {
		t.Fatal("nil timing")
	}
	if timing.TotalMS != 7000 || timing.WallMS != 7000 {
		t.Fatalf("total=%d wall=%d", timing.TotalMS, timing.WallMS)
	}
	if timing.IdleMS != 1000 {
		t.Fatalf("idle=%d, want 1000", timing.IdleMS)
	}
	if timing.CriticalPathMS != 6000 {
		t.Fatalf("critical path=%d, want 6000", timing.CriticalPathMS)
	}
	if len(timing.Stages) == 0 || timing.Stages[0].Stage != "harvesting" || timing.Stages[0].TotalMS != 6000 {
		t.Fatalf("stages=%+v", timing.Stages)
	}
	if len(timing.Kinds) == 0 || timing.Kinds[0].Kind != "read" {
		t.Fatalf("kinds=%+v", timing.Kinds)
	}
	if len(timing.Slowest) == 0 || timing.Slowest[0].ID != 3 {
		t.Fatalf("slowest=%+v", timing.Slowest)
	}
	if len(timing.Gaps) != 1 || timing.Gaps[0].DurationMS != 1000 || timing.Gaps[0].FromID != 1 || timing.Gaps[0].ToID != 2 {
		t.Fatalf("gaps=%+v", timing.Gaps)
	}
}

func TestSummarizeTraceIsNilForEmptyTrace(t *testing.T) {
	if got := summarizeTrace(nil); got != nil {
		t.Fatalf("timing=%+v, want nil", got)
	}
}

func TestDebugBundleIncludesTimingOnJobAndMeta(t *testing.T) {
	id := uuid.New()
	job := store.ResearchJob{ID: id, Question: "q", State: string(Done), Method: "literature-review"}
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
		jobs:   []store.ResearchJob{job},
		trace: []store.TraceEvent{
			{ID: 1, StartedAt: at(0), FinishedAt: at(500), DurationMS: 500, Stage: "planning", Kind: "plan", Payload: json.RawMessage(`{}`)},
			{ID: 2, StartedAt: at(500), FinishedAt: at(2500), DurationMS: 2000, Stage: "writing", Kind: "write", Payload: json.RawMessage(`{}`)},
		},
	}}
	svc := newBundleService(st)
	bundle, err := svc.DebugBundle(t.Context(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	if len(bundle.Jobs) != 1 || bundle.Jobs[0].Timing == nil || bundle.Jobs[0].Timing.TotalMS != 2500 {
		t.Fatalf("job timing=%+v", bundle.Jobs[0].Timing)
	}
	if bundle.Meta.Timing == nil || bundle.Meta.Timing.TotalMS != 2500 {
		t.Fatalf("meta timing=%+v", bundle.Meta.Timing)
	}
}
