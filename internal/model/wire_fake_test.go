package model

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/internal/config"
)

func TestNewChainFromConfig_fakeKindNoKey(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "dev", Model: "fake-chat"}},
		Providers: map[string]config.ProviderConfig{"dev": {Kind: "fake"}},
	}
	chain, err := NewChainFromConfig(context.Background(), cfg, map[string]string{}, nil, &MemRecorder{})
	if err != nil {
		t.Fatal(err)
	}
	if len(chain.Chat) != 1 {
		t.Fatalf("chat hops=%d", len(chain.Chat))
	}
	resp, err := chain.Generate(context.Background(), GenerateRequest{Role: RoleChat})
	if err != nil || resp.Text == "" {
		t.Fatalf("err=%v text=%q", err, resp.Text)
	}
}
