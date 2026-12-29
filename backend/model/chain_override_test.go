// A chat model can be changed while the server runs, because the provider instance
// and its key are already built and only the model name changes.
package model_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

func overrideChain(t *testing.T) *model.Chain {
	t.Helper()
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
			{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
		},
		UtilityChain: []config.ChainEntry{
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
		},
		Providers: map[string]config.ProviderConfig{
			"openuncensored": {Kind: "openuncensored", BaseURL: "https://example.test/v1"},
		},
		Prices: []config.PriceRow{
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored", InputPerMtok: 0.11},
			{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored", InputPerMtok: 0.33},
			{Provider: "openuncensored", Model: "glm-5.3-flash-1214-uncensored", InputPerMtok: 0.11},
		},
	}
	chain, err := model.NewChainFromConfig(t.Context(), cfg,
		map[string]string{"openuncensored": "k"}, nil, nil)
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	return chain
}

func TestSetChatModelSwapsThePrimaryAndKeepsTheFallback(t *testing.T) {
	chain := overrideChain(t)

	if err := chain.SetChatModel("glm-5.3-flash-1214-uncensored"); err != nil {
		t.Fatalf("SetChatModel: %v", err)
	}
	chat := chain.ChatModels()
	if len(chat) != 2 {
		t.Fatalf("chat hops = %d, want the primary and its fallback", len(chat))
	}
	if chat[0] != "glm-5.3-flash-1214-uncensored" {
		t.Fatalf("primary = %q, want the model just set", chat[0])
	}
	if chat[1] != "deepseek-v4.1-flash-uncensored" {
		t.Fatalf("fallback = %q, want it kept so a refusal still fails over", chat[1])
	}
}

func TestSetChatModelRefusesAModelWithNoPrice(t *testing.T) {
	chain := overrideChain(t)

	err := chain.SetChatModel("a-model-nobody-priced")
	if err == nil {
		t.Fatal("a model with no price row was accepted, so its spend would bypass the cap")
	}
	if !strings.Contains(err.Error(), "price") {
		t.Fatalf("error = %v, want it to say the model has no price", err)
	}
	if got := chain.ChatModels()[0]; got != "glm-5.3-flash-uncensored" {
		t.Fatalf("primary = %q, want the refused change to leave the chain alone", got)
	}
}

func TestSetChatModelIsSafeWhileCallsAreInFlight(t *testing.T) {
	chain := overrideChain(t)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = chain.ChatModels()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 200; j++ {
			_ = chain.SetChatModel("glm-5.3-flash-1214-uncensored")
			_ = chain.SetChatModel("glm-5.3-flash-uncensored")
		}
	}()
	wg.Wait()
}
