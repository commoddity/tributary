package model

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/internal/config"
)

func TestNewChainFromConfig_skipsMissingKey(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "deepseek", Model: "m"}},
		Providers: map[string]config.ProviderConfig{"deepseek": {Kind: "deepseek", Implementation: "genkit"}},
	}
	chain, err := NewChainFromConfig(context.Background(), cfg, map[string]string{}, nil, &MemRecorder{})
	if err != nil {
		t.Fatal(err)
	}
	if len(chain.Chat) != 0 {
		t.Fatalf("hops=%d", len(chain.Chat))
	}
}

func TestNewChainFromConfig_fakesOnly(t *testing.T) {
	fake := NewFake([]FakeStep{{Text: "hello there friend ok", Provider: "deepseek", Model: "m"}}, &MemRecorder{})
	chain := &Chain{Chat: []Hop{{Provider: "deepseek", Model: "m", Caller: FakeCaller{Fake: fake}}}, Recorder: &MemRecorder{}}
	resp, err := chain.Generate(context.Background(), GenerateRequest{Role: RoleChat})
	if err != nil || resp.Provider != "deepseek" {
		t.Fatalf("err=%v resp=%+v", err, resp)
	}
}
