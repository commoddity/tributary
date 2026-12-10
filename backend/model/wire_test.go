package model

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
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

// TestNewChainFromConfig_refusesAnUnreachableKind is where the provider list is
// enforced now.
//
// Config validates the shape of a declaration and accepts any kind, because it cannot
// know which vendors this binary reaches. This package can, so the refusal lives here
// and names the kinds it has.
func TestNewChainFromConfig_refusesAnUnreachableKind(t *testing.T) {
	keys := map[string]string{"mystery": "a-key"}
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "mystery", Model: "m"}},
		Providers: map[string]config.ProviderConfig{"mystery": {Kind: "mystery"}},
	}
	_, err := NewChainFromConfig(context.Background(), cfg, keys, nil, &MemRecorder{})
	if err == nil {
		t.Fatal("an unreachable provider kind was accepted")
	}
	// One of the declared kinds must be named, so the message says what would work.
	if !containsAny(err.Error(), ProviderKinds()) {
		t.Fatalf("error %q names none of the declared kinds", err)
	}
	// And it must name the escape hatch, because endpoint plus implementation is how a
	// provider without a declaration is used.
	if !strings.Contains(err.Error(), "base_url") || !strings.Contains(err.Error(), "implementation") {
		t.Fatalf("error %q does not say how to wire an undeclared provider", err)
	}
}

// TestNewChainFromConfig_wiresAnUndeclaredKindFromConfig is the escape hatch itself: a
// provider this binary has never heard of works when the config supplies its endpoint
// and implementation.
func TestNewChainFromConfig_wiresAnUndeclaredKindFromConfig(t *testing.T) {
	keys := map[string]string{"mystery": "a-key"}
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "mystery", Model: "m"}},
		Providers: map[string]config.ProviderConfig{"mystery": {
			Kind: "mystery", BaseURL: "https://mystery.example.test/v1", Implementation: "raw",
		}},
	}
	chain, err := NewChainFromConfig(context.Background(), cfg, keys, nil, &MemRecorder{})
	if err != nil {
		t.Fatalf("an undeclared provider with a full declaration was refused: %v", err)
	}
	if len(chain.Chat) != 1 || chain.Chat[0].Provider != "mystery" {
		t.Fatalf("chain=%+v", chain.Chat)
	}
}

// TestProviderFor_declaresEveryAdvertisedKind keeps the list and the table in step: a
// kind named as available must have a declaration, or the error message would offer a
// provider that cannot be built.
func TestProviderFor_declaresEveryAdvertisedKind(t *testing.T) {
	kinds := ProviderKinds()
	if len(kinds) == 0 {
		t.Fatal("no provider kinds are declared")
	}
	for _, kind := range kinds {
		if _, ok := providerFor(kind); !ok {
			t.Fatalf("%q is advertised but has no declaration", kind)
		}
	}
	if _, ok := providerFor("not-a-provider"); ok {
		t.Fatal("an undeclared kind was found")
	}
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
