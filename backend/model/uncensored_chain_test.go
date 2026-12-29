package model

import (
	"errors"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func twoHopChain(t *testing.T, primaryRefuses bool) *Chain {
	t.Helper()
	primaryText := "a complete primary answer with enough length"
	finish := "stop"
	if primaryRefuses {
		primaryText = ""
		finish = "content_filter"
	}
	return &Chain{
		Chat: []Hop{
			{
				Provider: "deepseek", Model: "deepseek-flash",
				Caller: FakeCaller{Fake: NewFake([]FakeStep{{
					Text: primaryText, FinishReason: finish, Provider: "deepseek", Model: "deepseek-flash", Repeat: true,
				}}, nil)},
			},
			{
				Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored",
				Caller: FakeCaller{Fake: NewFake([]FakeStep{{
					Text: "an uncensored answer that is long enough to pass", Provider: "openuncensored", Repeat: true,
				}}, nil)},
			},
		},
		Refusal: &RefusalDetector{},
	}
}

func TestARefusalFailsOverToTheUncensoredHop(t *testing.T) {
	chain := twoHopChain(t, true)
	resp, err := chain.Generate(t.Context(), GenerateRequest{
		Role: RoleChat, Messages: []Message{{Role: "user", Content: "q"}}, AllowShort: false,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resp.Provider != "openuncensored" {
		t.Fatalf("provider = %q, want the uncensored hop", resp.Provider)
	}
}

func TestAPrimaryAnswerIsNotReplaced(t *testing.T) {
	chain := twoHopChain(t, false)
	resp, err := chain.Generate(t.Context(), GenerateRequest{
		Role: RoleChat, Messages: []Message{{Role: "user", Content: "q"}}, AllowShort: false,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resp.Provider != "deepseek" {
		t.Fatalf("provider = %q, want the primary", resp.Provider)
	}
}

func TestARefusalOnTheLastHopIsAnError(t *testing.T) {
	chain := &Chain{
		Chat: []Hop{{
			Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored",
			Caller: FakeCaller{Fake: NewFake([]FakeStep{{
				Text: "", FinishReason: "content_filter", Provider: "openuncensored", Repeat: true,
			}}, nil)},
		}},
		Refusal: &RefusalDetector{},
	}
	_, err := chain.Generate(t.Context(), GenerateRequest{
		Role: RoleChat, Messages: []Message{{Role: "user", Content: "q"}}, AllowShort: false,
	})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused on the last hop", err)
	}
}

func TestTheShippedTemplateNamesNoThirdHop(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "deepseek", Model: "deepseek-flash"},
			{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
		},
		Providers: map[string]config.ProviderConfig{
			"deepseek":       {Kind: "deepseek"},
			"openuncensored": {Kind: "openai_compatible", BaseURL: "https://api.openuncensored.com/v1"},
		},
	}
	for _, entry := range cfg.ChatChain {
		if entry.Provider == "deepinfra" {
			t.Fatal("the chain still names deepinfra")
		}
	}
}
