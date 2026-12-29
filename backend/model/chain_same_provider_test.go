// One provider may appear twice in a chain when the entries name different models,
// which is how GLM falls back to an uncensored build on the same router.
package model_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

func TestOneProviderTwiceIsAllowedForDifferentModels(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
			{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
		},
		Providers: map[string]config.ProviderConfig{
			"openuncensored": {Kind: "openuncensored", BaseURL: "https://example.test/v1"},
		},
	}
	chain, err := model.NewChainFromConfig(t.Context(), cfg,
		map[string]string{"openuncensored": "k"}, nil, nil)
	if err != nil {
		t.Fatalf("a router serving two different models was refused: %v", err)
	}
	if len(chain.Chat) != 2 {
		t.Fatalf("hops = %d, want both models reachable", len(chain.Chat))
	}
}

func TestAChainRefusesTheSameModelTwice(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
		},
		Providers: map[string]config.ProviderConfig{
			"openuncensored": {Kind: "openuncensored", BaseURL: "https://example.test/v1"},
		},
	}
	_, err := model.NewChainFromConfig(t.Context(), cfg,
		map[string]string{"openuncensored": "k"}, nil, nil)
	if err == nil {
		t.Fatal("the same provider and model twice must be refused, or a refusal loops")
	}
	if !strings.Contains(err.Error(), "openuncensored") {
		t.Fatalf("err = %v, want it to name the repeated hop", err)
	}
}
