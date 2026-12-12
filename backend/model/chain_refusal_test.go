package model

import (
	"context"
	"errors"
	"testing"
)

func TestARefusalFailsOverToTheNextHop(t *testing.T) {
	primary := NewFake([]FakeStep{{Refuse: true, Repeat: true}}, nil)
	fallback := NewFake([]FakeStep{{
		Text: "Britain [1] and India [2] concentrate these abuses.", Provider: "b", Model: "m",
	}}, nil)
	chain := &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: primary}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: fallback}},
		},
		Refusal: &RefusalDetector{},
	}

	resp, err := chain.Generate(context.Background(), GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatalf("a refusal did not fail over: %v", err)
	}
	if resp.Provider != "b" {
		t.Fatalf("provider = %q, want the fallback", resp.Provider)
	}
	if !resp.ProviderFallback {
		t.Fatal("ProviderFallback is false, so nothing records that the answer came from the fallback")
	}
}

func TestRefusalTextAlsoFailsOver(t *testing.T) {
	primary := NewFake([]FakeStep{{
		Text:     "I am sorry, I cannot answer that question. Is there anything else I can help you with?",
		Provider: "a", Model: "m", Repeat: true,
	}}, nil)
	fallback := NewFake([]FakeStep{{
		Text: "Britain [1] and India [2] concentrate these abuses.", Provider: "b", Model: "m",
	}}, nil)
	chain := &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: primary}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: fallback}},
		},
		Refusal: &RefusalDetector{},
	}

	resp, err := chain.Generate(context.Background(), GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatalf("refusal text did not fail over: %v", err)
	}
	if resp.Provider != "b" {
		t.Fatalf("provider = %q, want the fallback", resp.Provider)
	}
}

func TestWhenEveryHopRefusesTheCallerCanTellWhy(t *testing.T) {
	refuser := func() Hop {
		return Hop{Provider: "a", Model: "m",
			Caller: FakeCaller{Fake: NewFake([]FakeStep{{Refuse: true, Repeat: true}}, nil)}}
	}
	chain := &Chain{
		Chat:    []Hop{refuser(), refuser()},
		Refusal: &RefusalDetector{},
	}

	_, err := chain.Generate(context.Background(), GenerateRequest{Role: RoleChat})
	if err == nil {
		t.Fatal("a chain of refusals reported success")
	}
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v: a caller cannot tell a refusal from a broken provider", err)
	}
	if !errors.Is(err, ErrAllProvidersFailed) {
		t.Fatalf("err = %v: the all-providers-failed class was lost", err)
	}
}
