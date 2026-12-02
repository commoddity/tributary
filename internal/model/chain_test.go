package model

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestChain_failover(t *testing.T) {
	ctx := context.Background()
	chain := &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{{Err: fmt.Errorf("502")}}, nil)}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{{Text: "second provider answer here", Provider: "b", Model: "m"}}, nil)}},
		},
		Recorder: &MemRecorder{},
	}
	resp, err := chain.Generate(ctx, GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "b" {
		t.Fatalf("provider=%q", resp.Provider)
	}
	if !resp.ProviderFallback {
		t.Fatal("ProviderFallback not set")
	}
}

func TestChain_allFail(t *testing.T) {
	ctx := context.Background()
	chain := &Chain{Chat: []Hop{{Provider: "a", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{{Err: errors.New("x")}}, nil)}}}}
	_, err := chain.Generate(ctx, GenerateRequest{Role: RoleChat})
	if !errors.Is(err, ErrAllProvidersFailed) {
		t.Fatalf("err=%v", err)
	}
}

func TestChain_rateLimitBackoffThenSuccess(t *testing.T) {
	old := rateLimitSleep
	rateLimitSleep = func(context.Context, time.Duration) error { return nil }
	t.Cleanup(func() { rateLimitSleep = old })

	ctx := context.Background()
	chain := &Chain{
		Chat: []Hop{{
			Provider: "a",
			Model:    "m",
			Caller: FakeCaller{Fake: NewFake([]FakeStep{
				{Err: &StatusError{Status: 429}},
				{Err: &StatusError{Status: 429}},
				{Text: "valid answer text here", Provider: "a", Model: "m"},
			}, nil)},
		}},
	}
	resp, err := chain.Generate(ctx, GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "a" {
		t.Fatalf("provider=%q", resp.Provider)
	}
}

func TestChain_rateLimitExhaustedFailover(t *testing.T) {
	old := rateLimitSleep
	rateLimitSleep = func(context.Context, time.Duration) error { return nil }
	t.Cleanup(func() { rateLimitSleep = old })

	ctx := context.Background()
	chain := &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{
				{Err: &StatusError{Status: 429}},
				{Err: &StatusError{Status: 429}},
				{Err: &StatusError{Status: 429}},
			}, nil)}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{
				{Text: "second provider answer here", Provider: "b", Model: "m"},
			}, nil)}},
		},
	}
	resp, err := chain.Generate(ctx, GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "b" {
		t.Fatalf("provider=%q", resp.Provider)
	}
}

func TestChain_refusalMarker(t *testing.T) {
	ctx := context.Background()
	chain := &Chain{
		Chat: []Hop{
			{Provider: "a", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{{Text: "as an ai I refuse that"}}, nil)}},
			{Provider: "b", Model: "m", Caller: FakeCaller{Fake: NewFake([]FakeStep{{Text: "valid answer text here", Provider: "b", Model: "m"}}, nil)}},
		},
		Refusal: &RefusalDetector{},
	}
	resp, err := chain.Generate(ctx, GenerateRequest{Role: RoleChat})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "b" {
		t.Fatalf("got %q", resp.Provider)
	}
}
