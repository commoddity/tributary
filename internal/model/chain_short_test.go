package model

import (
	"context"
	"testing"
)

// TestChainAllowsShortStructuredAnswer is the regression for a harvest that
// never ran: its shortlist answer is a list of ids, sometimes `[]`, and the
// near-empty guard treated every such answer as a failed provider.
func TestChainAllowsShortStructuredAnswer(t *testing.T) {
	short := NewFake([]FakeStep{{Text: "[]", Provider: "p", Model: "m", Repeat: true}}, nil)
	chain := &Chain{Utility: []Hop{{Provider: "p", Model: "m", Caller: FakeCaller{Fake: short}}}}

	if _, err := chain.Generate(context.Background(), GenerateRequest{
		Messages:   []Message{{Role: "user", Content: "pick ids"}},
		Role:       RoleUtility,
		AllowShort: true,
	}); err != nil {
		t.Fatalf("a short structured answer was refused: %v", err)
	}

	if _, err := chain.Generate(context.Background(), GenerateRequest{
		Messages: []Message{{Role: "user", Content: "pick ids"}},
		Role:     RoleUtility,
	}); err == nil {
		t.Fatal("the length guard stopped applying to an ordinary call")
	}
}
