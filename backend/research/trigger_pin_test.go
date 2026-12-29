package research

import (
	"testing"

	"github.com/commoddity/tributary/backend/model"
)

func TestATriggerHitPinsTheJobBeforeAnyCall(t *testing.T) {
	tests := []struct {
		name   string
		terms  []string
		parent string
		ask    string
		want   bool
	}{
		{name: "no list never pins", terms: nil, ask: "how does it manage labour unrest", want: false},
		{name: "a hit pins", terms: []string{"labour unrest"}, ask: "how does it manage labour unrest", want: true},
		{name: "a miss does not pin", terms: []string{"seawall"}, ask: "how does it manage labour unrest", want: false},
		{name: "a follow-up scans the parent too", terms: []string{"labour unrest"}, parent: "how does it manage labour unrest", ask: "what happened next", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TriggerPinsJob(tt.terms, tt.parent, tt.ask)
			if got != tt.want {
				t.Fatalf("TriggerPinsJob = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestATriggerPinSkipsThePrimaryHop(t *testing.T) {
	hold := &model.FallbackHold{Question: "how does it manage labour unrest", Pinned: TriggerPinsJob(
		[]string{"labour unrest"}, "", "how does it manage labour unrest")}
	req := model.GenerateRequest{Messages: []model.Message{{Role: "user", Content: "how does it manage labour unrest"}}}
	if !hold.SkipPrimary(req) {
		t.Fatal("a trigger pin must skip the primary hop on the first call")
	}
	unrelated := model.GenerateRequest{Messages: []model.Message{{Role: "user", Content: "something else entirely"}}}
	if hold.SkipPrimary(unrelated) {
		t.Fatal("a pin must not skip the primary for a request that no longer carries the question")
	}
}
