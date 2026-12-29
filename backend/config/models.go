package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/commoddity/tributary/backend/embed"
)

// ModelsConfig holds non-secret model provider settings.
type ModelsConfig struct {
	ChatChain    []ChainEntry
	UtilityChain []ChainEntry
	JudgeChain   []ChainEntry
	Providers    map[string]ProviderConfig
	Limits       map[string]LimitConfig
	Prices       []PriceRow
	// PriceWindows name the intervals in which the peak sheet applies. Empty means
	// the peak sheet applies at every hour.
	PriceWindows []PriceWindow
}

// ChainEntry is one step in an ordered provider chain.
type ChainEntry struct {
	Provider string
	Model    string
}

// ProviderConfig describes one named provider row. Headers ride on every request, and
// Routing pins an OpenUncensored router strategy, refused at startup when unknown.
type ProviderConfig struct {
	Kind           string
	BaseURL        string
	Implementation string
	SubjectKeys    bool
	Headers        map[string]string
	Routing        string
}

// LimitConfig holds optional per-provider rate limits.
type LimitConfig struct {
	Concurrency       int
	RequestsPerMinute int
}

// PriceRow is one row in the configurable price table.
type PriceRow struct {
	Provider           string
	Model              string
	InputPerMtok       float64
	OutputPerMtok      float64
	ReasoningPerMtok   float64
	CachedInputPerMtok float64
	// OffPeak is the discounted sheet. Nil means the provider charges the same rate
	// all day.
	OffPeak *PriceRates
}

// PriceRates is one sheet's four rates, used for a discounted window.
type PriceRates struct {
	InputPerMtok       float64
	OutputPerMtok      float64
	ReasoningPerMtok   float64
	CachedInputPerMtok float64
}

// PriceWindow is one interval in which the peak sheet applies.
type PriceWindow struct {
	// Name is what a report prints, for example "peak".
	Name string
	// StartHour and EndHour are UTC hours, half-open: [Start, End).
	StartHour int
	EndHour   int
	// Weekdays are time.Weekday numbers in UTC. Empty means every day.
	Weekdays []int
}

const (
	implGenkit   = "genkit"
	implDeepSeek = "deepseek"
	implRaw      = "raw"
)

var modelsTopKeys = []string{"chat_chain", "utility_chain", "judge_chain", "providers", "limits", "prices", "price_windows"}

var providerKeys = []string{"kind", "base_url", "implementation", "subject_keys", "headers", "routing"}
var limitKeys = []string{"concurrency", "requests_per_minute"}
var priceKeys = []string{
	"provider", "model", "input_per_mtok", "output_per_mtok",
	"reasoning_per_mtok", "cached_input_per_mtok", "off_peak",
}
var offPeakKeys = []string{
	"input_per_mtok", "output_per_mtok", "reasoning_per_mtok", "cached_input_per_mtok",
}
var priceWindowKeys = []string{"name", "start_hour", "end_hour", "weekdays"}
var chainKeys = []string{"provider", "model"}

func parseModelsSection(body *yaml.Node) (ModelsConfig, error) {
	if isNull(body) {
		return ModelsConfig{}, nil
	}
	if body.Kind != yaml.MappingNode {
		return ModelsConfig{}, fmt.Errorf("config: invalid models")
	}
	cfg := ModelsConfig{Providers: map[string]ProviderConfig{}, Limits: map[string]LimitConfig{}}
	seen := map[string]bool{}
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, val := body.Content[i].Value, body.Content[i+1]
		if seen[key] {
			return ModelsConfig{}, fmt.Errorf("config: duplicate key %q", "models."+key)
		}
		seen[key] = true
		if !contains(modelsTopKeys, key) {
			return ModelsConfig{}, fmt.Errorf("config: unknown key %q", "models."+key)
		}
		var err error
		switch key {
		case "chat_chain":
			cfg.ChatChain, err = parseChainList(val, "models.chat_chain")
		case "utility_chain":
			cfg.UtilityChain, err = parseChainList(val, "models.utility_chain")
		case "judge_chain":
			cfg.JudgeChain, err = parseChainList(val, "models.judge_chain")
		case "providers":
			cfg.Providers, err = parseProviders(val)
		case "limits":
			cfg.Limits, err = parseLimits(val)
		case "prices":
			cfg.Prices, err = parsePrices(val)
		case "price_windows":
			cfg.PriceWindows, err = parsePriceWindows(val)
		}
		if err != nil {
			return ModelsConfig{}, err
		}
	}
	return cfg, nil
}

func parseChainList(n *yaml.Node, path string) ([]ChainEntry, error) {
	if isNull(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("config: invalid %s", path)
	}
	var out []ChainEntry
	for _, item := range n.Content {
		if item.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("config: invalid %s", path)
		}
		entry, err := parseChainEntry(item, path)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

func parseChainEntry(n *yaml.Node, path string) (ChainEntry, error) {
	var provider, model string
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return ChainEntry{}, fmt.Errorf("config: duplicate key %q", path+"."+key)
		}
		seen[key] = true
		if !contains(chainKeys, key) {
			return ChainEntry{}, fmt.Errorf("config: unknown key %q", path+"."+key)
		}
		if val.Kind != yaml.ScalarNode || isNull(val) {
			return ChainEntry{}, fmt.Errorf("config: invalid %s.%s", path, key)
		}
		switch key {
		case "provider":
			provider = val.Value
		case "model":
			model = val.Value
		}
	}
	if provider == "" || model == "" {
		return ChainEntry{}, fmt.Errorf("config: invalid %s", path)
	}
	return ChainEntry{Provider: provider, Model: model}, nil
}

func parseProviders(n *yaml.Node) (map[string]ProviderConfig, error) {
	if isNull(n) {
		return map[string]ProviderConfig{}, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config: invalid models.providers")
	}
	out := map[string]ProviderConfig{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, body := n.Content[i].Value, n.Content[i+1]
		if !providerName(name) {
			return nil, fmt.Errorf("config: invalid models.providers")
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("config: duplicate key %q", "models.providers."+name)
		}
		pc, err := parseProvider(body, "models.providers."+name)
		if err != nil {
			return nil, err
		}
		out[name] = pc
	}
	return out, nil
}

func parseProvider(n *yaml.Node, path string) (ProviderConfig, error) {
	if isNull(n) || n.Kind != yaml.MappingNode {
		return ProviderConfig{}, fmt.Errorf("config: invalid %s", path)
	}
	var kind, baseURL, impl, routing string
	var headers map[string]string
	var subjectKeys bool
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return ProviderConfig{}, fmt.Errorf("config: duplicate key %q", path+"."+key)
		}
		seen[key] = true
		if key == "api_key" {
			return ProviderConfig{}, fmt.Errorf("config: secret key %q is not allowed in YAML", path+".api_key")
		}
		if !contains(providerKeys, key) {
			return ProviderConfig{}, fmt.Errorf("config: unknown key %q", path+"."+key)
		}
		if key != "headers" && (val.Kind != yaml.ScalarNode || isNull(val)) {
			return ProviderConfig{}, fmt.Errorf("config: invalid %s.%s", path, key)
		}
		switch key {
		case "kind":
			kind = val.Value
		case "base_url":
			baseURL = val.Value
		case "implementation":
			impl = val.Value
		case "subject_keys":
			if err := val.Decode(&subjectKeys); err != nil {
				return ProviderConfig{}, fmt.Errorf("config: invalid %s.subject_keys", path)
			}
		case "routing":
			routing = strings.TrimSpace(val.Value)
		case "headers":
			if val.Kind != yaml.MappingNode {
				return ProviderConfig{}, fmt.Errorf("config: invalid %s.headers", path)
			}
			headers = map[string]string{}
			for i := 0; i+1 < len(val.Content); i += 2 {
				name, value := val.Content[i].Value, val.Content[i+1]
				if strings.TrimSpace(name) == "" || value.Kind != yaml.ScalarNode {
					return ProviderConfig{}, fmt.Errorf("config: invalid %s.headers", path)
				}
				headers[name] = value.Value
			}
		}
	}
	if strings.TrimSpace(kind) == "" {
		return ProviderConfig{}, fmt.Errorf("config: invalid %s.kind", path)
	}
	if impl != "" && impl != implGenkit && impl != implDeepSeek && impl != implRaw {
		return ProviderConfig{}, fmt.Errorf("config: invalid %s.implementation", path)
	}
	if baseURL != "" {
		parsed, err := embed.ParseBaseURL(baseURL)
		if err != nil {
			return ProviderConfig{}, fmt.Errorf("config: invalid %s.base_url", path)
		}
		baseURL = parsed
	}
	if routing != "" && !validRouting(routing) {
		return ProviderConfig{}, fmt.Errorf("config: invalid %s.routing %q", path, routing)
	}
	return ProviderConfig{
		Kind: kind, BaseURL: baseURL, Implementation: impl,
		SubjectKeys: subjectKeys, Headers: headers, Routing: routing,
	}, nil
}

func parseLimits(n *yaml.Node) (map[string]LimitConfig, error) {
	if isNull(n) {
		return map[string]LimitConfig{}, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config: invalid models.limits")
	}
	out := map[string]LimitConfig{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, body := n.Content[i].Value, n.Content[i+1]
		if !providerName(name) {
			return nil, fmt.Errorf("config: invalid models.limits")
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("config: duplicate key %q", "models.limits."+name)
		}
		lc, err := parseLimit(body, "models.limits."+name)
		if err != nil {
			return nil, err
		}
		out[name] = lc
	}
	return out, nil
}

func parseLimit(n *yaml.Node, path string) (LimitConfig, error) {
	if isNull(n) || n.Kind != yaml.MappingNode {
		return LimitConfig{}, fmt.Errorf("config: invalid %s", path)
	}
	var lc LimitConfig
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return LimitConfig{}, fmt.Errorf("config: duplicate key %q", path+"."+key)
		}
		seen[key] = true
		if !contains(limitKeys, key) {
			return LimitConfig{}, fmt.Errorf("config: unknown key %q", path+"."+key)
		}
		if val.Kind != yaml.ScalarNode || isNull(val) {
			return LimitConfig{}, fmt.Errorf("config: invalid %s.%s", path, key)
		}
		n64, err := strconv.ParseInt(val.Value, 10, 64)
		if err != nil || n64 < 0 {
			return LimitConfig{}, fmt.Errorf("config: invalid %s.%s", path, key)
		}
		switch key {
		case "concurrency":
			lc.Concurrency = int(n64)
		case "requests_per_minute":
			lc.RequestsPerMinute = int(n64)
		}
	}
	return lc, nil
}

func parsePrices(n *yaml.Node) ([]PriceRow, error) {
	if isNull(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("config: invalid models.prices")
	}
	var out []PriceRow
	for _, item := range n.Content {
		row, err := parsePriceRow(item)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func parsePriceRow(n *yaml.Node) (PriceRow, error) {
	if n.Kind != yaml.MappingNode {
		return PriceRow{}, fmt.Errorf("config: invalid models.prices")
	}
	var row PriceRow
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return PriceRow{}, fmt.Errorf("config: duplicate key %q", "models.prices."+key)
		}
		seen[key] = true
		if !contains(priceKeys, key) {
			return PriceRow{}, fmt.Errorf("config: unknown key %q", "models.prices."+key)
		}
		if key == "off_peak" {
			r, err := parseRateSheet(val, "models.prices.off_peak")
			if err != nil {
				return PriceRow{}, err
			}
			row.OffPeak = &r
			continue
		}
		if val.Kind != yaml.ScalarNode || isNull(val) {
			return PriceRow{}, fmt.Errorf("config: invalid models.prices.%s", key)
		}
		switch key {
		case "provider":
			row.Provider = val.Value
		case "model":
			row.Model = val.Value
		case "input_per_mtok", "output_per_mtok", "reasoning_per_mtok", "cached_input_per_mtok":
			f, err := strconv.ParseFloat(val.Value, 64)
			if err != nil || f < 0 || math.IsNaN(f) {
				return PriceRow{}, fmt.Errorf("config: invalid models.prices.%s", key)
			}
			switch key {
			case "input_per_mtok":
				row.InputPerMtok = f
			case "output_per_mtok":
				row.OutputPerMtok = f
			case "reasoning_per_mtok":
				row.ReasoningPerMtok = f
			case "cached_input_per_mtok":
				row.CachedInputPerMtok = f
			}
		}
	}
	if row.Provider == "" || row.Model == "" {
		return PriceRow{}, fmt.Errorf("config: invalid models.prices")
	}
	return row, nil
}

// parseRateSheet reads one discounted sheet: the same four rates as a price row.
func parseRateSheet(n *yaml.Node, path string) (PriceRates, error) {
	if n.Kind != yaml.MappingNode {
		return PriceRates{}, fmt.Errorf("config: invalid %s", path)
	}
	var out PriceRates
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return PriceRates{}, fmt.Errorf("config: duplicate key %q", path+"."+key)
		}
		seen[key] = true
		if !contains(offPeakKeys, key) {
			return PriceRates{}, fmt.Errorf("config: unknown key %q", path+"."+key)
		}
		f, err := rateValue(val, path+"."+key)
		if err != nil {
			return PriceRates{}, err
		}
		switch key {
		case "input_per_mtok":
			out.InputPerMtok = f
		case "output_per_mtok":
			out.OutputPerMtok = f
		case "reasoning_per_mtok":
			out.ReasoningPerMtok = f
		case "cached_input_per_mtok":
			out.CachedInputPerMtok = f
		}
	}
	return out, nil
}

// rateValue reads one non-negative rate.
func rateValue(val *yaml.Node, path string) (float64, error) {
	if val.Kind != yaml.ScalarNode || isNull(val) {
		return 0, fmt.Errorf("config: invalid %s", path)
	}
	f, err := strconv.ParseFloat(val.Value, 64)
	if err != nil || f < 0 || math.IsNaN(f) {
		return 0, fmt.Errorf("config: invalid %s", path)
	}
	return f, nil
}

// parsePriceWindows reads the intervals in which the peak sheet applies.
func parsePriceWindows(n *yaml.Node) ([]PriceWindow, error) {
	if isNull(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("config: invalid models.price_windows")
	}
	var out []PriceWindow
	for _, item := range n.Content {
		w, err := parsePriceWindow(item)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, nil
}

func parsePriceWindow(n *yaml.Node) (PriceWindow, error) {
	const path = "models.price_windows"
	if n.Kind != yaml.MappingNode {
		return PriceWindow{}, fmt.Errorf("config: invalid %s", path)
	}
	var w PriceWindow
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if seen[key] {
			return PriceWindow{}, fmt.Errorf("config: duplicate key %q", path+"."+key)
		}
		seen[key] = true
		if !contains(priceWindowKeys, key) {
			return PriceWindow{}, fmt.Errorf("config: unknown key %q", path+"."+key)
		}
		switch key {
		case "name":
			w.Name = val.Value
		case "start_hour", "end_hour":
			if val.Kind != yaml.ScalarNode || isNull(val) {
				return PriceWindow{}, fmt.Errorf("config: invalid %s.%s", path, key)
			}
			var h int
			if _, err := fmt.Sscanf(val.Value, "%d", &h); err != nil || h < 0 || h > 24 {
				return PriceWindow{}, fmt.Errorf("config: invalid %s.%s", path, key)
			}
			if key == "start_hour" {
				w.StartHour = h
			} else {
				w.EndHour = h
			}
		case "weekdays":
			if val.Kind != yaml.SequenceNode {
				return PriceWindow{}, fmt.Errorf("config: invalid %s.weekdays", path)
			}
			for _, day := range val.Content {
				var d int
				if _, err := fmt.Sscanf(day.Value, "%d", &d); err != nil || d < 0 || d > 6 {
					return PriceWindow{}, fmt.Errorf("config: invalid %s.weekdays", path)
				}
				w.Weekdays = append(w.Weekdays, d)
			}
		}
	}
	if strings.TrimSpace(w.Name) == "" {
		return PriceWindow{}, fmt.Errorf("config: invalid %s: a window needs a name", path)
	}
	if w.EndHour <= w.StartHour {
		return PriceWindow{}, fmt.Errorf("config: invalid %s %q: end_hour must be after start_hour", path, w.Name)
	}
	return w, nil
}

func validateModels(cfg ModelsConfig) error {
	for path, chain := range map[string][]ChainEntry{
		"models.chat_chain":    cfg.ChatChain,
		"models.utility_chain": cfg.UtilityChain,
	} {
		for _, e := range chain {
			if _, ok := cfg.Providers[e.Provider]; !ok {
				return fmt.Errorf("config: invalid %s provider %q", path, e.Provider)
			}
		}
	}
	for name := range cfg.Limits {
		if _, ok := cfg.Providers[name]; !ok {
			return fmt.Errorf("config: invalid models.limits provider %q", name)
		}
	}
	return nil
}

func providerName(name string) bool {
	if name == "" || strings.ContainsFunc(name, func(r rune) bool {
		return !strings.ContainsRune(labelChars, r)
	}) {
		return false
	}
	return true
}

func contains(list []string, item string) bool {
	for _, s := range list {
		if s == item {
			return true
		}
	}
	return false
}

func loadModels(cfg *Config, models ModelsConfig) error {
	if models.Providers == nil {
		models.Providers = map[string]ProviderConfig{}
	}
	if models.Limits == nil {
		models.Limits = map[string]LimitConfig{}
	}
	if err := validateModels(models); err != nil {
		return err
	}
	cfg.Models = models
	return nil
}

var routingStrategies = []string{
	"default", "auto", "quality",
	"speed", "latency",
	"throughput", "fastest",
	"cost", "cheapest", "price",
	"random",
}

func validRouting(name string) bool {
	for _, known := range routingStrategies {
		if strings.EqualFold(known, name) {
			return true
		}
	}
	return false
}
