// The OpenUncensored provider: a router in front of several hosts that serve the
// same open model, so its settings are a routing strategy and a host list rather
// than a bare OpenAI-compatible endpoint.
package model

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/commoddity/tributary/backend/config"
)

// Strategy is the OpenUncensored router strategy, which decides which host serves a
// request and therefore what it costs and how fast it answers.
type Strategy string

const (
	// StrategyDefault takes the cheapest host among those at 100+ output tok/s.
	StrategyDefault Strategy = "default"
	// StrategyCost takes the cheapest host for the request, however slow.
	StrategyCost Strategy = "cost"
	// StrategyThroughput takes the fastest host, whatever it costs.
	StrategyThroughput Strategy = "throughput"
	// StrategySpeed takes the lowest latency, whatever it costs.
	StrategySpeed Strategy = "speed"
	// StrategyRandom shuffles, for spreading load.
	StrategyRandom Strategy = "random"
)

var strategyAliases = map[string]Strategy{
	"default": StrategyDefault, "auto": StrategyDefault, "quality": StrategyDefault,
	"cost": StrategyCost, "cheapest": StrategyCost, "price": StrategyCost,
	"throughput": StrategyThroughput, "fastest": StrategyThroughput,
	"speed": StrategySpeed, "latency": StrategySpeed,
	"random": StrategyRandom,
}

// ParseStrategy reads a configured name, accepting every alias the router accepts.
func ParseStrategy(name string) (Strategy, bool) {
	s, ok := strategyAliases[strings.ToLower(strings.TrimSpace(name))]
	return s, ok
}

// Strategies lists the canonical strategy names, for a settings screen.
func Strategies() []string {
	return []string{
		string(StrategyDefault), string(StrategyCost), string(StrategySpeed),
		string(StrategyThroughput), string(StrategyRandom),
	}
}

var _ Caller = (*OpenUncensored)(nil)

// OpenUncensored is the router provider. It satisfies Caller by delegating to the
// OpenAI-compatible wire, so a routing change needs no new transport.
type OpenUncensored struct {
	mu       sync.RWMutex
	inner    Caller
	strategy Strategy
	headers  map[string]string
	name     string
	baseURL  string
	apiKey   string
}

// NewOpenUncensored builds the router provider from one config row.
func NewOpenUncensored(ctx context.Context, name string, pc config.ProviderConfig, apiKey string) (*OpenUncensored, error) {
	strategy := StrategyDefault
	if pc.Routing != "" {
		parsed, ok := ParseStrategy(pc.Routing)
		if !ok {
			return nil, &UnknownStrategyError{Name: pc.Routing}
		}
		strategy = parsed
	}
	headers := map[string]string{"X-OU-Strategy": string(strategy)}
	for k, v := range pc.Headers {
		headers[k] = v
	}
	return &OpenUncensored{
		inner:    NewGenkitBackendWithHeaders(ctx, name, pc.BaseURL, apiKey, headers),
		strategy: strategy,
		headers:  headers,
		name:     name,
		baseURL:  pc.BaseURL,
		apiKey:   apiKey,
	}, nil
}

// Strategy reports the routing strategy this provider sends.
func (o *OpenUncensored) Strategy() Strategy {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.strategy
}

// KeyLast4 reports the last four characters of the configured key, which is what a
// settings screen may show.
func (o *OpenUncensored) KeyLast4() string {
	o.mu.RLock()
	defer o.mu.RUnlock()
	if len(o.apiKey) <= 4 {
		return ""
	}
	return o.apiKey[len(o.apiKey)-4:]
}

// SetStrategy switches the router strategy while the server runs. The wire is
// rebuilt because the strategy rides on a request header, and a new backend is
// cheaper than teaching the old one new headers.
func (o *OpenUncensored) SetStrategy(ctx context.Context, name string) error {
	parsed, ok := ParseStrategy(name)
	if !ok {
		return &UnknownStrategyError{Name: name}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	headers := make(map[string]string, len(o.headers))
	for k, v := range o.headers {
		headers[k] = v
	}
	headers["X-OU-Strategy"] = string(parsed)
	o.inner = NewGenkitBackendWithHeaders(ctx, o.name, o.baseURL, o.apiKey, headers)
	o.headers = headers
	o.strategy = parsed
	return nil
}

// Generate answers one call through the router.
func (o *OpenUncensored) Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error) {
	return o.innerCaller().Generate(ctx, modelID, req)
}

// Stream answers one call through the router, token by token.
func (o *OpenUncensored) Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error) {
	return o.innerCaller().Stream(ctx, modelID, req)
}

func (o *OpenUncensored) innerCaller() Caller {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.inner
}

// UnknownStrategyError reports a strategy the router does not accept, naming the
// accepted set so a config typo is fixable from the message.
type UnknownStrategyError struct{ Name string }

func (e *UnknownStrategyError) Error() string {
	names := make([]string, 0, len(strategyAliases))
	for alias := range strategyAliases {
		names = append(names, alias)
	}
	sort.Strings(names)
	return "model: unknown OpenUncensored routing strategy " + e.Name +
		"; use one of: " + strings.Join(names, ", ")
}
