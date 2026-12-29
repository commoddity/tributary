// A provider's headers are a mapping, so the scalar guard must not reject them
// before the switch sees the key.
package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestProviderHeadersParse(t *testing.T) {
	const body = `
models:
  chat_chain:
    - provider: ou
      model: m
  providers:
    ou:
      kind: openai_compatible
      base_url: https://example.test/v1
      headers:
        X-OU-Strategy: cheapest
`
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("a provider with headers was refused: %v", err)
	}
	if got := cfg.Models.Providers["ou"].Headers["X-OU-Strategy"]; got != "cheapest" {
		t.Fatalf("X-OU-Strategy = %q, want the configured value", got)
	}
}
