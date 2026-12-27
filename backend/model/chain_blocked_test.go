package model

import (
	"context"
	"fmt"
	"testing"
)

type countingCaller struct {
	inner Caller
	calls int
}

func (c *countingCaller) Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error) {
	c.calls++
	return c.inner.Generate(ctx, modelID, req)
}

func (c *countingCaller) Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error) {
	c.calls++
	return c.inner.Stream(ctx, modelID, req)
}

func TestBlockedFinishFailsOverWhenShortAnswersAreAllowed(t *testing.T) {
	primary := &countingCaller{inner: FakeCaller{Fake: NewFake([]FakeStep{{
		Text: "", FinishReason: "blocked", Provider: "deepseek", Model: "flash", Repeat: true,
	}}, nil)}}
	fallback := NewFake([]FakeStep{{
		Text: `{"keep":[]}`, Provider: "deepinfra", Model: "llama", Repeat: true,
	}}, nil)
	chain := &Chain{
		Utility: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: primary},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: fallback}},
		},
		Refusal: &RefusalDetector{},
	}

	resp, err := chain.Generate(t.Context(), GenerateRequest{
		Role: RoleUtility, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "judge these passages"}},
	})
	if err != nil {
		t.Fatalf("a blocked primary answer failed the call: %v", err)
	}
	if resp.Provider != "deepinfra" {
		t.Fatalf("provider = %q, want the fallback", resp.Provider)
	}
	if resp.Text != `{"keep":[]}` {
		t.Fatalf("text = %q, want the fallback answer", resp.Text)
	}
	if !resp.ProviderFallback {
		t.Fatal("ProviderFallback is false, so nothing records that the answer came from the fallback")
	}
	if primary.calls != 1 {
		t.Fatalf("primary calls = %d, want 1", primary.calls)
	}
}

func TestContentFilterFinishFailsOver(t *testing.T) {
	chain := &Chain{
		Chat: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Text: "", FinishReason: "content_filter", Provider: "deepseek", Model: "flash",
			}}, nil)}},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Text: "The sources describe how the mills were run.", Provider: "deepinfra", Model: "llama",
			}}, nil)}},
		},
		Refusal: &RefusalDetector{},
	}

	resp, err := chain.Generate(t.Context(), GenerateRequest{
		Role: RoleChat, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "How were the mills run?"}},
	})
	if err != nil {
		t.Fatalf("a content-filter finish failed the call: %v", err)
	}
	if resp.Provider != "deepinfra" {
		t.Fatalf("provider = %q, want the fallback", resp.Provider)
	}
}

func TestFallbackHoldSkipsPrimaryWhenThePromptKeepsTheTerms(t *testing.T) {
	primary := &countingCaller{inner: FakeCaller{Fake: NewFake([]FakeStep{{
		Text: "primary answer that should not be used", Provider: "deepseek", Model: "flash", Repeat: true,
	}}, nil)}}
	fallback := NewFake([]FakeStep{{
		Text: "fallback answer for the held question", Provider: "deepinfra", Model: "llama", Repeat: true,
	}}, nil)
	chain := &Chain{
		Utility: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: primary},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: fallback}},
		},
	}
	hold := &FallbackHold{Question: "How does the Harbour Party manage labour unrest?", Pinned: true}
	ctx := WithFallbackHold(t.Context(), hold)

	resp, err := chain.Generate(ctx, GenerateRequest{
		Role: RoleUtility, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "Question: How does the Harbour Party manage labour unrest?"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "deepinfra" {
		t.Fatalf("provider = %q, want the fallback while the held terms remain", resp.Provider)
	}
	if primary.calls != 0 {
		t.Fatalf("primary calls = %d, want 0 while the hold is active", primary.calls)
	}
}

func TestFallbackHoldTriesPrimaryWhenThePromptDropsTheTerms(t *testing.T) {
	primary := &countingCaller{inner: FakeCaller{Fake: NewFake([]FakeStep{{
		Text: "primary answer after the terms were edited out", Provider: "deepseek", Model: "flash", Repeat: true,
	}}, nil)}}
	fallback := NewFake([]FakeStep{{
		Text: "fallback answer that should not be used", Provider: "deepinfra", Model: "llama", Repeat: true,
	}}, nil)
	chain := &Chain{
		Utility: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: primary},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: fallback}},
		},
	}
	hold := &FallbackHold{Question: "How does the Harbour Party manage labour unrest?", Pinned: true}
	ctx := WithFallbackHold(t.Context(), hold)

	resp, err := chain.Generate(ctx, GenerateRequest{
		Role: RoleUtility, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "Question: How do river mills organise a night shift?"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "deepseek" {
		t.Fatalf("provider = %q, want the primary once the held terms are gone", resp.Provider)
	}
	if primary.calls != 1 {
		t.Fatalf("primary calls = %d, want 1", primary.calls)
	}
}

func TestSensitiveFailoverPinsTheHold(t *testing.T) {
	primary := &countingCaller{inner: FakeCaller{Fake: NewFake([]FakeStep{{
		Text: "", FinishReason: "blocked", Provider: "deepseek", Model: "flash", Repeat: true,
	}}, nil)}}
	fallback := NewFake([]FakeStep{{
		Text: `{"queries":["harbour party labour","mill unrest"]}`, Provider: "deepinfra", Model: "llama", Repeat: true,
	}}, nil)
	chain := &Chain{
		Utility: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: primary},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: fallback}},
		},
		Refusal: &RefusalDetector{},
	}
	hold := &FallbackHold{Question: "How does the Harbour Party manage labour unrest?"}
	ctx := WithFallbackHold(t.Context(), hold)
	req := GenerateRequest{
		Role: RoleUtility, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "Question: How does the Harbour Party manage labour unrest?"}},
	}

	if _, err := chain.Generate(ctx, req); err != nil {
		t.Fatal(err)
	}
	if !hold.Pinned {
		t.Fatal("a blocked primary answer did not pin the hold")
	}
	if _, err := chain.Generate(ctx, req); err != nil {
		t.Fatal(err)
	}
	if primary.calls != 1 {
		t.Fatalf("primary calls = %d, want 1 after the hold is pinned", primary.calls)
	}
}

func TestNetworkFailoverDoesNotPinTheHold(t *testing.T) {
	chain := &Chain{
		Chat: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Err: fmt.Errorf("502"),
			}}, nil)}},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Text: "fallback answer after a provider error", Provider: "deepinfra", Model: "llama",
			}}, nil)}},
		},
	}
	hold := &FallbackHold{Question: "How does the Harbour Party manage labour unrest?"}
	ctx := WithFallbackHold(t.Context(), hold)

	if _, err := chain.Generate(ctx, GenerateRequest{
		Role:     RoleChat,
		Messages: []Message{{Role: "user", Content: "How does the Harbour Party manage labour unrest?"}},
	}); err != nil {
		t.Fatal(err)
	}
	if hold.Pinned {
		t.Fatal("a network failover pinned the hold")
	}
}

func TestBlockedStreamFailsOverBeforeTheFirstToken(t *testing.T) {
	chain := &Chain{
		Chat: []Hop{
			{Provider: "deepseek", Model: "flash", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				FinishReason: "blocked", Provider: "deepseek", Model: "flash",
			}}, nil)}},
			{Provider: "deepinfra", Model: "llama", Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Text: "fallback stream answer here", StreamTokens: []string{"fallback stream answer here"},
				Provider: "deepinfra", Model: "llama",
			}}, nil)}},
		},
		Refusal: &RefusalDetector{},
	}

	stream, err := chain.Stream(t.Context(), GenerateRequest{
		Role: RoleChat, AllowShort: true,
		Messages: []Message{{Role: "user", Content: "How were the mills run?"}},
	})
	if err != nil {
		t.Fatalf("a blocked stream failed the call: %v", err)
	}
	got := stream.Complete()
	if got.Provider != "deepinfra" {
		t.Fatalf("provider = %q, want the fallback", got.Provider)
	}
}
