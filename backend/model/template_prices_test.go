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

func TestShippedTemplateJudgesWithADifferentModelThanItAnswers(t *testing.T) {
	cfg, err := config.Load(filepath.Join("..", "..", "tributary.template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Models.JudgeChain) == 0 {
		t.Fatal("no judge_chain, so a judge call falls back to the utility chain and the answerer scores itself")
	}
	answerer := cfg.Models.ChatChain[0].Model
	for _, entry := range cfg.Models.JudgeChain {
		if entry.Model == answerer {
			t.Fatalf("judge hop %q is the answering model %q, so the score is self-assessed",
				entry.Model, answerer)
		}
	}
}
