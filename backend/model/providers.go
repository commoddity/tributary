// Provider capabilities, as data.
package model

import "strings"

// Wire is the request/response implementation a provider speaks.
type Wire string

const (
	// WireGenkit is an OpenAI-compatible endpoint served through Genkit. Most
	// commercial providers expose this, so it is the common default.
	WireGenkit Wire = "genkit"
	// WireDeepSeek is Genkit's dedicated DeepSeek plugin. It exists because that one
	// provider accepts a thinking switch the generic plugin's config schema refuses,
	// and it names its config fields in camelCase rather than snake_case.
	WireDeepSeek Wire = "deepseek"
	// WireOpenUncensored is the router provider: an OpenAI-compatible wire plus the
	// routing strategy that decides which host serves the request.
	WireOpenUncensored Wire = "openuncensored"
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
var providers = []Provider{
	{Kind: "deepseek", Wire: WireDeepSeek, BaseURL: "https://api.deepseek.com"},
	{Kind: "kimi", Wire: WireGenkit, BaseURL: "https://api.moonshot.cn"},
	{Kind: "zai", Wire: WireGenkit, BaseURL: "https://api.z.ai"},
	{Kind: "openai_compatible", Wire: WireGenkit},
	{Kind: "openuncensored", Wire: WireOpenUncensored, BaseURL: "https://api.openuncensored.com/v1"},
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
