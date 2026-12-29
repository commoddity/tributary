package model

import (
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestDescribeChat_fake(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "dev", Model: "fake-chat"}},
		Providers: map[string]config.ProviderConfig{"dev": {Kind: "fake"}},
	}
	got := DescribeChat(cfg, nil, &Chain{Chat: []Hop{{Provider: "dev", Model: "fake-chat"}}})
	if got.Mode != "fake" || !got.Ready {
		t.Fatalf("got %#v", got)
	}
}

func TestDescribeChat_missingKey(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "deepseek", Model: "deepseek-flash"}},
		Providers: map[string]config.ProviderConfig{"deepseek": {Kind: "deepseek"}},
	}
	got := DescribeChat(cfg, map[string]string{}, nil)
	if got.Mode != "unconfigured" || len(got.MissingAPIKeys) != 1 || got.MissingAPIKeys[0] != "deepseek" {
		t.Fatalf("got %#v", got)
	}
}

func TestDescribeChat_live(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "deepseek", Model: "deepseek-flash"}},
		Providers: map[string]config.ProviderConfig{"deepseek": {Kind: "deepseek"}},
	}
	got := DescribeChat(cfg, map[string]string{"deepseek": "k"}, &Chain{Chat: []Hop{{Provider: "deepseek", Model: "deepseek-flash"}}})
	if got.Mode != "live" || !got.Ready || len(got.MissingAPIKeys) != 0 {
		t.Fatalf("got %#v", got)
	}
}

func TestDescribeChat_reportsTheLiveModel(t *testing.T) {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"}},
		Providers: map[string]config.ProviderConfig{
			"openuncensored": {Kind: "openuncensored", BaseURL: "https://example.test/v1"},
		},
	}
	chain := &Chain{
		Chat: []Hop{{Provider: "openuncensored", Model: "deepseek-v4.1-flash-1214-uncensored"}},
	}
	got := DescribeChat(cfg, map[string]string{"openuncensored": "k"}, chain)
	if got.Model != "deepseek-v4.1-flash-1214-uncensored" {
		t.Fatalf("Model = %q, want the live head", got.Model)
	}
}
