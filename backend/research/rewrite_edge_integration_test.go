//go:build integration

package research

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/skills"
)

type rewriteWriter struct {
	method     string
	reviews    atomic.Int32
	writeCalls atomic.Int32
}

func (w *rewriteWriter) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func (w *rewriteWriter) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := shapeOfDraft(w.method, citedID(prompt))
	switch {
	case strings.Contains(prompt, queryRewriteMarker):
		raw, _ := json.Marshal(map[string]any{"queries": []string{"trade"}, "rationale": "About trade."})
		text = string(raw)
	case strings.Contains(prompt, "You draft a research plan"), strings.Contains(prompt, "You revise a research plan"):
		raw, _ := json.Marshal(planForMethod(w.method))
		text = string(raw)
	case strings.Contains(prompt, "Stage 1 of 2"):
		text = shortlistAnswer(prompt)
	case strings.Contains(prompt, "Stage 2 of 2"):
		if answer := harvestAnswer(prompt); answer != "" {
			text = answer
		} else {
			text = `{"unsupported":[],"gaps":[]}`
		}
	case strings.Contains(prompt, "You review a draft"):
		if w.reviews.Add(1) == 1 {
			text = `{"unsupported":["the report claims a 1975 coup that no cited passage states"],"gaps":[]}`
		} else {
			text = `{"unsupported":[],"gaps":[]}`
		}
	case strings.Contains(prompt, "progress lines for a research reader"):
		text = `{"lines":[]}`
	default:
		w.writeCalls.Add(1)
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func TestADraftingFaultRewritesWithoutHarvesting(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	seedTitledArticle(t, st, provider, "Coastal Trade and Uneven Growth")

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	writer := &rewriteWriter{method: "literature-review"}
	svc := scopedService(st, retriever, writer, &cat)
	svc.Harvest = HarvestDeps{Retriever: retriever, Model: writer, Store: st, Config: DefaultHarvest()}

	plan := planForMethod("literature-review")
	id := approvedJob(t, st, "research-rewrite-"+time.Now().Format("150405.000000000"),
		"How did the coast's trade work?", "literature-review", nil, plan)
	driveToDone(t, ctx, svc, st, id)

	events, err := st.ResearchEventRows(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var toWriting, toHarvesting int
	for _, e := range events {
		switch {
		case e.FromState == "reviewing" && e.ToState == "writing":
			toWriting++
		case e.FromState == "reviewing" && e.ToState == "harvesting":
			toHarvesting++
		}
	}
	if toWriting != 1 {
		t.Fatalf("reviewing → writing happened %d times, want 1: a drafting fault must be "+
			"rewritten without searching", toWriting)
	}
	if toHarvesting != 0 {
		t.Fatalf("reviewing → harvesting happened %d times, want 0: nothing the review named "+
			"could be found by a search", toHarvesting)
	}
	if got := writer.writeCalls.Load(); got != 2 {
		t.Fatalf("write calls = %d, want 2: the first draft and its rewrite", got)
	}
	_ = uuid.Nil
}
