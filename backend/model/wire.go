package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/config"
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
	judge, err := buildHops(ctx, cfg, keys, cfg.JudgeChain)
	if err != nil {
		return nil, err
	}
	return &Chain{
		Chat: chat, Utility: util, Judge: judge, Refusal: refusal, Recorder: rec,
		prices: NewPriceTable(cfg.Prices),
	}, nil
}

// UseResolver attaches the resolver that reads signed-in subjects' keys.
func (c *Chain) UseResolver(r ProviderKeyResolver) { c.resolver = r }

func buildHops(ctx context.Context, cfg config.ModelsConfig, keys map[string]string, chain []config.ChainEntry) ([]Hop, error) {
	if dup := repeatedProvider(chain); dup != "" {
		return nil, fmt.Errorf(
			"model: provider %q appears twice in one chain; a refusal would loop between its hops", dup)
	}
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
		var lim *ProviderLimiter
		if lc, ok := cfg.Limits[entry.Provider]; ok && lc.Concurrency > 0 {
			lim = NewProviderLimiter(lc.Concurrency, lc.RequestsPerMinute)
		}
		if pc.Kind == "deepseek" || pc.SubjectKeys {
			hop := Hop{
				Provider: entry.Provider, Model: entry.Model, Limit: lim,
				ProviderKind: pc.Kind, ProviderConfig: pc, SubjectKey: true,
			}
			if key := strings.TrimSpace(keys[entry.Provider]); key != "" {
				caller, err := newCaller(ctx, entry.Provider, pc, key)
				if err != nil {
					return nil, err
				}
				hop.envCaller = caller
			}
			out = append(out, hop)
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
		out = append(out, Hop{
			Provider: entry.Provider, Model: entry.Model, Caller: caller, Limit: lim,
			ProviderKind: pc.Kind, ProviderConfig: pc,
		})
	}
	return out, nil
}

func repeatedProvider(chain []config.ChainEntry) string {
	seen := make(map[config.ChainEntry]struct{}, len(chain))
	for _, entry := range chain {
		if _, dup := seen[entry]; dup {
			return entry.Provider
		}
		seen[entry] = struct{}{}
	}
	return ""
}

func newCaller(ctx context.Context, name string, pc config.ProviderConfig, apiKey string) (Caller, error) {
	wire := Wire(strings.ToLower(strings.TrimSpace(pc.Implementation)))
	baseURL := strings.TrimSpace(pc.BaseURL)
	decl, known := providerFor(pc.Kind)
	if known {
		if wire == "" {
			wire = decl.Wire
		}
		if baseURL == "" {
			baseURL = decl.BaseURL
		}
	}
	if !known && (wire == "" || baseURL == "") {
		return nil, fmt.Errorf(
			"model: provider kind %q has no declaration; either use one of %s, or set both "+
				"base_url and implementation on the provider",
			pc.Kind, strings.Join(ProviderKinds(), ", "))
	}
	if wire == "" {
		wire = WireGenkit
	}
	switch wire {
	case WireRaw:
		return NewRawBackend(name, baseURL, apiKey), nil
	case WireDeepSeek:
		return NewDeepSeekBackend(ctx, baseURL, apiKey), nil
	case WireOpenUncensored:
		if baseURL == "" {
			return nil, fmt.Errorf("model: provider %q has no base_url and no declared default", pc.Kind)
		}
		return NewOpenUncensored(ctx, name, pc, apiKey)
	case WireGenkit:
		if baseURL == "" {
			return nil, fmt.Errorf("model: provider %q has no base_url and no declared default", pc.Kind)
		}
		return NewGenkitBackendWithHeaders(ctx, name, baseURL, apiKey, pc.Headers), nil
	default:
		return nil, fmt.Errorf("model: unsupported provider implementation %q for kind %q", pc.Implementation, pc.Kind)
	}
}
