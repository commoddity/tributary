package model

import (
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func TestShippedTemplatePricesEveryChainHop(t *testing.T) {
	cfg, err := config.Load(filepath.Join("..", "..", "tributary.template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	prices := NewPricesFromConfig(cfg.Models)
	refs := ChainRefs(cfg.Models.ChatChain, cfg.Models.UtilityChain, cfg.Models.JudgeChain, cfg.Models.Providers)
	if err := RequirePrices(prices, refs); err != nil {
		t.Fatalf("shipped template names an unpriced hop, so a release image refuses to start: %v", err)
	}
}
