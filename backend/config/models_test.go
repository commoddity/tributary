package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(path, yaml string, environ []string) error {
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		return err
	}
	return nil
}

func TestLoad_models(t *testing.T) {
	valid := `
models:
  chat_chain:
    - provider: deepseek
      model: deepseek-flash
  utility_chain:
    - provider: deepseek
      model: deepseek-flash
  providers:
    deepseek:
      kind: deepseek
    thaura:
      kind: openai_compatible
      base_url: https://backend.example.test/v1
  limits:
    thaura:
      concurrency: 8
      requests_per_minute: 60
  prices:
    - provider: deepseek
      model: deepseek-flash
      input_per_mtok: 0.14
      output_per_mtok: 0.28
`
	tests := []struct {
		name    string
		yaml    string
		environ []string
		errHas  []string
		errNot  string
		check   func(t *testing.T, cfg Config)
	}{
		{name: "defaults empty chains", yaml: "", check: func(t *testing.T, cfg Config) {
			if len(cfg.Models.ChatChain) != 0 || len(cfg.Models.UtilityChain) != 0 {
				t.Fatalf("chains=%+v", cfg.Models)
			}
		}},
		{name: "valid section", yaml: valid, check: func(t *testing.T, cfg Config) {
			if len(cfg.Models.ChatChain) != 1 || cfg.Models.ChatChain[0].Model != "deepseek-flash" {
				t.Fatalf("chat=%+v", cfg.Models.ChatChain)
			}
			if cfg.Models.Providers["thaura"].BaseURL != "https://backend.example.test/v1" {
				t.Fatalf("thaura=%+v", cfg.Models.Providers["thaura"])
			}
		}},
		// Config validates the shape of a provider declaration, not which vendors
		// exist: `model` is the only thing that knows which providers it can reach,
		// and it refuses an unknown kind with a message naming the ones it has. So an
		// unrecognised kind with no endpoint is a load-time pass and a chain-build
		// failure, which the wire tests cover.
		{name: "unnamed kind is still invalid", yaml: "models:\n  providers:\n    x:\n      kind: \"  \"\n", errHas: []string{"models.providers.x.kind"}},
		// A kind with no endpoint and no declaration loads, and model refuses it later.
		{name: "a kind with no endpoint loads", yaml: "models:\n  providers:\n    x:\n      kind: openai_compatible\n",
			check: func(t *testing.T, cfg Config) {
				if cfg.Models.Providers["x"].Kind != "openai_compatible" {
					t.Fatalf("providers=%+v", cfg.Models.Providers)
				}
			}},
		{name: "bad base url", yaml: "models:\n  providers:\n    x:\n      kind: openai_compatible\n      base_url: ftp://bad\n", errHas: []string{"base_url"}},
		// Any kind may override its endpoint, which is what makes a proxy or a regional
		// host a config edit rather than a code change.
		{name: "a declared kind may override its base url",
			yaml: "models:\n  providers:\n    deepseek:\n      kind: deepseek\n      base_url: https://proxy.example.test/v1\n",
			check: func(t *testing.T, cfg Config) {
				got := cfg.Models.Providers["deepseek"].BaseURL
				if got != "https://proxy.example.test/v1" {
					t.Fatalf("base_url = %q, want the override", got)
				}
			}},
		{
			name:   "yaml secret rejected",
			yaml:   "models:\n  providers:\n    deepseek:\n      kind: deepseek\n      api_key: planted-secret\n",
			errHas: []string{"secret key"}, errNot: "planted-secret",
		},
		{
			name:    "env model api key",
			yaml:    "models:\n  providers:\n    deepseek:\n      kind: deepseek\n",
			environ: []string{"TRIBUTARY_MODELS__DEEPSEEK_API_KEY=planted-key"},
			errNot:  "planted-key",
			check: func(t *testing.T, cfg Config) {
				if cfg.ModelAPIKeys["deepseek"] != "planted-key" {
					t.Fatalf("keys=%v", cfg.ModelAPIKeys)
				}
			},
		},
		{
			name:   "chain unknown provider",
			yaml:   "models:\n  chat_chain:\n    - provider: missing\n      model: m\n  providers:\n    deepseek:\n      kind: deepseek\n",
			errHas: []string{"models.chat_chain"},
		},
		{name: "unknown models key", yaml: "models:\n  extra: true\n", errHas: []string{"models.extra"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "tributary.yaml")
			if err := writeConfig(path, tt.yaml, tt.environ); err != nil {
				t.Fatal(err)
			}
			got, err := load(path, tt.environ)
			if len(tt.errHas) != 0 {
				if err == nil {
					t.Fatal("expected error")
				}
				msg := err.Error()
				for _, sub := range tt.errHas {
					if !strings.Contains(msg, sub) {
						t.Fatalf("err=%q missing %q", msg, sub)
					}
				}
				if tt.errNot != "" && strings.Contains(msg, tt.errNot) {
					t.Fatalf("err leaked value: %q", msg)
				}
				return
			}
			if err != nil {
				t.Fatalf("err=%v", err)
			}
			if tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
