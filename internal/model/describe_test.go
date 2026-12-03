package model

import (
	"testing"

	"github.com/commoddity/tributary/internal/config"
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
