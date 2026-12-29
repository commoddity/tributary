package model

import (
	"context"
	"errors"
	"testing"
)

func refusalHopChain(primary, fallback *Fake) *Chain {
	return &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: primary}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: fallback}},
		},
		Refusal: &RefusalDetector{},
	}
}

func TestARecordedCallNamesWhyItLeftThePrimaryHop(t *testing.T) {
	tests := []struct {
		name   string
		chain  func() *Chain
		ctx    func() context.Context
		reason string
	}{
		{
			name: "the primary answered",
			chain: func() *Chain {
				return refusalHopChain(
					NewFake([]FakeStep{{Text: "An answer with enough words to keep.", Provider: "a", Model: "m"}}, nil),
					NewFake([]FakeStep{{Text: "unused answer", Provider: "b", Model: "m"}}, nil),
				)
			},
			ctx:    context.Background,
			reason: "",
		},
		{
			name: "the primary refused",
			chain: func() *Chain {
				return refusalHopChain(
					NewFake([]FakeStep{{Refuse: true, Repeat: true}}, nil),
					NewFake([]FakeStep{{Text: "An answer with enough words to keep.", Provider: "b", Model: "m"}}, nil),
				)
			},
			ctx:    context.Background,
			reason: "refusal",
		},
		{
			name: "the primary errored without refusing",
			chain: func() *Chain {
				return refusalHopChain(
					NewFake([]FakeStep{{Err: errors.New("upstream 502"), Repeat: true}}, nil),
					NewFake([]FakeStep{{Text: "An answer with enough words to keep.", Provider: "b", Model: "m"}}, nil),
				)
			},
			ctx:    context.Background,
			reason: "provider_error",
		},
		{
			name: "a trigger hit started the call on the refusal hop",
			chain: func() *Chain {
				return refusalHopChain(
					NewFake([]FakeStep{{Text: "unused answer", Provider: "a", Model: "m"}}, nil),
					NewFake([]FakeStep{{Text: "An answer with enough words to keep.", Provider: "b", Model: "m"}}, nil),
				)
			},
			ctx: func() context.Context {
				return WithFallbackHold(context.Background(), &FallbackHold{
					Question: "How does the Harbour Party manage labour unrest?",
					Pinned:   true, Reason: "trigger",
				})
			},
			reason: "trigger",
		},
		{
			name: "a pin with no recorded reason still names the pin",
			chain: func() *Chain {
				return refusalHopChain(
					NewFake([]FakeStep{{Text: "unused answer", Provider: "a", Model: "m"}}, nil),
					NewFake([]FakeStep{{Text: "An answer with enough words to keep.", Provider: "b", Model: "m"}}, nil),
				)
			},
			ctx: func() context.Context {
				return WithFallbackHold(context.Background(), &FallbackHold{
					Question: "How does the Harbour Party manage labour unrest?",
					Pinned:   true,
				})
			},
			reason: "pin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &MemRecorder{}
			chain := tt.chain()
			chain.Recorder = rec
			req := GenerateRequest{
				Role: RoleChat,
				Messages: []Message{{
					Role: "user", Content: "Question: How does the Harbour Party manage labour unrest?",
				}},
			}
			if _, err := chain.Generate(tt.ctx(), req); err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if len(rec.Records) != 1 {
				t.Fatalf("records = %d, want the answered call once", len(rec.Records))
			}
			if got := rec.Records[0].RouteReason; got != tt.reason {
				t.Fatalf("route reason = %q, want %q", got, tt.reason)
			}
		})
	}
}

func TestAStreamedCallNamesWhyItLeftThePrimaryHop(t *testing.T) {
	primary := NewFake([]FakeStep{{
		Provider: "a", Model: "m", FinishReason: "content_filter", Repeat: true,
	}}, nil)
	fallback := NewFake([]FakeStep{{
		Text: "An answer with enough words to keep.", Provider: "b", Model: "m",
		StreamTokens: []string{"An answer ", "with enough words to keep."},
	}}, nil)
	rec := &MemRecorder{}
	chain := refusalHopChain(primary, fallback)
	chain.Recorder = rec

	stream, err := chain.Stream(context.Background(), GenerateRequest{Role: RoleChat, AllowShort: true})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	for {
		if _, err := stream.Next(context.Background()); err != nil {
			break
		}
	}
	stream.Complete()
	if len(rec.Records) != 1 {
		t.Fatalf("records = %d, want 1", len(rec.Records))
	}
	if got := rec.Records[0].RouteReason; got != "refusal" {
		t.Fatalf("route reason = %q, want refusal", got)
	}
}
