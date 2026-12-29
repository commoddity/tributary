package model

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestAChainRefusesARepeatedProvider(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "deepseek", Model: "flash"},
			{Provider: "openuncensored", Model: "glm"},
			{Provider: "deepseek", Model: "flash"},
		},
		Providers: map[string]config.ProviderConfig{
			"deepseek":       {Kind: "deepseek"},
			"openuncensored": {Kind: "openai_compatible", BaseURL: "https://example.test/v1"},
		},
	}
	_, err := NewChainFromConfig(t.Context(), cfg, map[string]string{"deepseek": "k", "openuncensored": "k"}, nil, nil)
	if err == nil {
		t.Fatal("a chain naming one provider twice must be refused, or a refusal can loop")
	}
	if !strings.Contains(err.Error(), "deepseek") {
		t.Fatalf("err = %v, want it to name the repeated provider", err)
	}
}

func TestAChainAcceptsOneHopPerProvider(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "deepseek", Model: "flash"},
			{Provider: "openuncensored", Model: "glm"},
		},
		Providers: map[string]config.ProviderConfig{
			"deepseek":       {Kind: "deepseek"},
			"openuncensored": {Kind: "openai_compatible", BaseURL: "https://example.test/v1"},
		},
	}
	if _, err := NewChainFromConfig(t.Context(), cfg, map[string]string{"deepseek": "k", "openuncensored": "k"}, nil, nil); err != nil {
		t.Fatalf("NewChainFromConfig: %v", err)
	}
}
