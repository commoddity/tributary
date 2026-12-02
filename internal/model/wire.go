package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/internal/config"
)

// NewChainFromConfig builds a provider chain from non-secret config and env API keys.
func NewChainFromConfig(ctx context.Context, cfg config.ModelsConfig, keys map[string]string, refusal *RefusalDetector, rec UsageRecorder) (*Chain, error) {
	chat, err := buildHops(ctx, cfg, keys, cfg.ChatChain)
	if err != nil {
		return nil, err
	}
	util, err := buildHops(ctx, cfg, keys, cfg.UtilityChain)
	if err != nil {
		return nil, err
	}
	return &Chain{Chat: chat, Utility: util, Refusal: refusal, Recorder: rec}, nil
}

func buildHops(ctx context.Context, cfg config.ModelsConfig, keys map[string]string, chain []config.ChainEntry) ([]Hop, error) {
	var out []Hop
	for _, entry := range chain {
		pc, ok := cfg.Providers[entry.Provider]
		if !ok {
			return nil, fmt.Errorf("model: unknown provider %q", entry.Provider)
		}
		if pc.Kind == "fake" {
			out = append(out, Hop{
				Provider: entry.Provider,
				Model:    entry.Model,
				Caller:   DevFakeCaller(entry.Provider, entry.Model),
			})
			continue
		}
		key := strings.TrimSpace(keys[entry.Provider])
		if key == "" {
			continue
		}
		caller, err := newCaller(ctx, entry.Provider, pc, key)
		if err != nil {
			return nil, err
		}
		var lim *ProviderLimiter
		if lc, ok := cfg.Limits[entry.Provider]; ok && lc.Concurrency > 0 {
			lim = NewProviderLimiter(lc.Concurrency, lc.RequestsPerMinute)
		}
		out = append(out, Hop{Provider: entry.Provider, Model: entry.Model, Caller: caller, Limit: lim})
	}
	return out, nil
}

func newCaller(ctx context.Context, name string, pc config.ProviderConfig, apiKey string) (Caller, error) {
	if strings.EqualFold(pc.Implementation, "raw") {
		return NewRawBackend(name, pc.BaseURL, apiKey), nil
	}
	if pc.Kind == "openai_compatible" {
		return NewGenkitBackend(ctx, name, pc.BaseURL, apiKey), nil
	}
	switch pc.Kind {
	case "deepseek", "kimi", "zai":
		return NewGenkitBackend(ctx, pc.Kind, defaultBaseURL(pc.Kind), apiKey), nil
	default:
		return nil, fmt.Errorf("model: unsupported provider kind %q", pc.Kind)
	}
}

func defaultBaseURL(kind string) string {
	switch kind {
	case "deepseek":
		return "https://api.deepseek.com"
	case "kimi":
		return "https://api.moonshot.cn"
	case "zai":
		return "https://api.z.ai"
	default:
		return ""
	}
}
