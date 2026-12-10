// Provider capabilities, as data.
//
// A provider's wiring differences are which wire implementation serves it and where
// its default endpoint is. Both are declarations rather than branches: adding a
// provider is one entry in the table below, and no other file changes.
//
// This exists because the alternative had grown into a `case` per provider in the
// chain builder, which meant every new provider touched the code that assembles every
// chain. Nothing about a particular vendor belongs there.
package model

import "strings"

// Wire is the request/response implementation a provider speaks.
type Wire string

const (
	// WireGenkit is an OpenAI-compatible endpoint served through Genkit. Most
	// commercial providers expose this, so it is the common default.
	WireGenkit Wire = "genkit"
	// WireRaw is the hand-written HTTP client, used when a provider's wire shape is
	// close enough to OpenAI's that the adapter adds nothing.
	WireRaw Wire = "raw"
)

// Provider is one provider family's defaults.
type Provider struct {
	// Kind is the config value under models.providers.<name>.kind.
	Kind string
	// Wire is the implementation that serves it.
	Wire Wire
	// BaseURL is the endpoint used when the config sets none. A config value always
	// wins, so a proxy or a regional endpoint needs no code change.
	BaseURL string
}

// providers is every provider family the binary knows how to reach.
//
// A provider does not need an entry to be used: set both base_url and implementation
// in the config and it is wired from config alone. This table only supplies defaults
// for the common cases.
var providers = []Provider{
	{Kind: "deepseek", Wire: WireGenkit, BaseURL: "https://api.deepseek.com"},
	{Kind: "kimi", Wire: WireGenkit, BaseURL: "https://api.moonshot.cn"},
	{Kind: "zai", Wire: WireGenkit, BaseURL: "https://api.z.ai"},
	{Kind: "openai_compatible", Wire: WireGenkit},
	{Kind: "anthropic", Wire: WireGenkit},
	{Kind: "googlegenai", Wire: WireGenkit},
	// The scripted model needs no endpoint and no key.
	{Kind: "fake"},
}

// providerFor returns the declaration for a kind.
func providerFor(kind string) (Provider, bool) {
	clean := strings.TrimSpace(kind)
	for _, p := range providers {
		if p.Kind == clean {
			return p, true
		}
	}
	return Provider{}, false
}

// ProviderKinds lists the kinds with a declaration, for a config error message.
func ProviderKinds() []string {
	out := make([]string, 0, len(providers))
	for _, p := range providers {
		out = append(out, p.Kind)
	}
	return out
}
