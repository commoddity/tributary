package mcp_test

import (
	"os"
	"strings"
	"testing"
)

func TestMCPPage(t *testing.T) {
	raw, err := os.ReadFile("../../docs/src/content/docs/reference/mcp.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"POST /mcp",
		"search",
		"fetch",
		"expand",
		"list_facets",
		"quotes_only",
		"mcp.name",
		"mcp.instructions",
		"Authorization",
		"/tributary/reference/configuration/",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("mcp.md missing %s", needle)
		}
	}
	cfg, err := os.ReadFile("../../docs/src/content/docs/reference/configuration.md")
	if err != nil {
		t.Fatal(err)
	}
	cfgText := string(cfg)
	for _, needle := range []string{
		"`mcp.name`",
		"`mcp.instructions`",
		"`POST /mcp`",
	} {
		if !strings.Contains(cfgText, needle) {
			t.Fatalf("configuration.md missing %s", needle)
		}
	}
	for _, gone := range []string{"TRIBUTARY_MCP__NAME", "TRIBUTARY_MCP__INSTRUCTIONS"} {
		if strings.Contains(cfgText, gone) {
			t.Fatalf("configuration.md still offers %s, which is not a secret and so is file-only", gone)
		}
	}
}
