package model

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestConfigLeavesTheImplementationToTheProviderDeclaration(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer here, long enough"}})
	defer srv.Close()

	ctx := context.Background()
	cfg := config.ModelsConfig{
		Providers: map[string]config.ProviderConfig{
			"deepseek": {Kind: "deepseek", BaseURL: srv.URL()},
		},
		UtilityChain: []config.ChainEntry{{Provider: "deepseek", Model: "deepseek-flash"}},
	}
	chain, err := NewChainFromConfig(ctx, cfg, map[string]string{"deepseek": "key"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.Generate(ctx, GenerateRequest{
		Messages: []Message{{Role: "user", Content: "hi"}}, NoThinking: true,
		MaxTokens: 50, Role: RoleUtility, AllowShort: true,
	}); err != nil {
		t.Fatalf("generate: %v", err)
	}

	thinking, _ := sentBody(t, srv.Bodies())["thinking"].(map[string]any)
	if thinking["type"] != "disabled" {
		t.Fatalf("thinking = %v, want disabled: a config that leaves implementation unset must reach the provider's own plugin, not the generic one", thinking)
	}
}
