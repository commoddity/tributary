package model

import (
	"strings"

	"github.com/commoddity/tributary/backend/config"
)

// ChatDescribe reports how chat is wired for operators and the web UI.
type ChatDescribe struct {
	Mode           string   `json:"mode"`
	Provider       string   `json:"provider,omitempty"`
	Model          string   `json:"model,omitempty"`
	MissingAPIKeys []string `json:"missing_api_keys,omitempty"`
	Ready          bool     `json:"ready"`
}

// DescribeChat derives chat mode from config and the built chain (chain may be nil).
func DescribeChat(cfg config.ModelsConfig, keys map[string]string, chain *Chain) ChatDescribe {
	if len(cfg.ChatChain) == 0 {
		return ChatDescribe{Mode: "unconfigured", Ready: false}
	}
	first := cfg.ChatChain[0]
	pc, ok := cfg.Providers[first.Provider]
	if !ok {
		return ChatDescribe{Mode: "unconfigured", Ready: false}
	}
	if pc.Kind == "fake" {
		return ChatDescribe{
			Mode:     "fake",
			Provider: first.Provider,
			Model:    first.Model,
			Ready:    chain != nil && len(chain.Chat) > 0,
		}
	}
	var missing []string
	for _, entry := range cfg.ChatChain {
		p, ok := cfg.Providers[entry.Provider]
		if !ok || p.Kind == "fake" {
			continue
		}
		if strings.TrimSpace(keys[entry.Provider]) == "" {
			missing = append(missing, entry.Provider)
		}
	}
	ready := chain != nil && len(chain.Chat) > 0
	mode := "live"
	if !ready {
		mode = "unconfigured"
	}
	model := first.Model
	if ready {
		if _, live := chain.ChatHead(); live != "" {
			model = live
		}
	}
	return ChatDescribe{
		Mode:           mode,
		Provider:       first.Provider,
		Model:          model,
		MissingAPIKeys: missing,
		Ready:          ready,
	}
}
