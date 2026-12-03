package usage_test

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/usage"
)

func TestRecorderCollectsCalls(t *testing.T) {
	rec := &usage.Recorder{}
	ctx := usage.WithRecorder(context.Background(), rec)

	if got := usage.FromContext(ctx); got != rec {
		t.Fatalf("FromContext = %v, want the recorder", got)
	}
	if got := usage.FromContext(context.Background()); got != nil {
		t.Fatalf("FromContext on a bare context = %v, want nil", got)
	}

	// A chain writes through ChainRecorder once per model call.
	for _, r := range []model.UsageRecord{
		{Provider: "p", Model: "m", Role: model.RoleUtility, Usage: model.Usage{InputTokens: 3}},
		{Provider: "p", Model: "m", Role: model.RoleChat, Usage: model.Usage{InputTokens: 10, OutputTokens: 4}},
	} {
		if err := (usage.ChainRecorder{}).Record(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if rec.Len() != 2 {
		t.Fatalf("Len = %d, want 2", rec.Len())
	}
	got := rec.Records()
	if got[0].Role != model.RoleUtility || got[1].OutputTokens != 4 {
		t.Fatalf("records = %+v", got)
	}
	// Records returns a copy.
	got[0].Provider = "tampered"
	if rec.Records()[0].Provider == "tampered" {
		t.Fatal("Records returned the recorder's own slice")
	}
}

func TestChainRecorderWithoutRequestRecorder(t *testing.T) {
	// A path with no recorder must not panic or block the chain.
	if err := (usage.ChainRecorder{}).Record(context.Background(), model.UsageRecord{}); err != nil {
		t.Fatalf("Record on a bare context = %v, want nil", err)
	}
	if _, ok := usage.RequestRecorder(context.Background()).(model.NopRecorder); !ok {
		t.Fatal("RequestRecorder with no recorder should return NopRecorder")
	}
}
