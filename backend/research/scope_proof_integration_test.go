//go:build integration

package research

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

type scopeWriter struct{ method string }

func (s *scopeWriter) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func (s *scopeWriter) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := shapeOfDraft(s.method, citedID(prompt))
	switch {
	case strings.Contains(prompt, "A reader rewrote one line of inquiry"):
		raw, _ := json.Marshal(map[string]any{"queries": []string{"trade"}, "rationale": "About trade."})
		text = string(raw)
	case strings.Contains(prompt, "You draft a research plan"), strings.Contains(prompt, "You revise a research plan"):
		raw, _ := json.Marshal(planForMethod(s.method))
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
		text = `{"unsupported":[],"gaps":[]}`
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func TestAScopedQuestionSaysWhatItRead(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	_, retriever := seedCorpus(t, st)
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	writer := &scopeWriter{method: "literature-review"}
	svc := scopedService(st, retriever, writer, &cat)

	scope := store.DefaultScope()
	scope.Kinds = []string{"article"}
	scope.IncludeJournalism = false

	owner := "research-scoped-" + time.Now().Format("150405.000000000")
	view, err := svc.StartScoped(ctx, owner, nil, false, "What does the report say?",
		"literature-review", nil, false, scope)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	plan := planForMethod("literature-review")
	if _, err := svc.UpdatePlan(ctx, owner, view.ID, view.PlanRevision, plan); err != nil {
		t.Fatalf("plan: %v", err)
	}
	if _, err := svc.Approve(ctx, owner, view.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	driveToDone(t, ctx, svc, st, view.ID)

	rep, err := svc.Export(ctx, owner, view.ID)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	line := rep.ScopeLine()
	if !strings.Contains(line, "news outlets excluded") {
		t.Fatalf("the report does not state the news exclusion: %q", line)
	}
	if !strings.Contains(line, "article only") {
		t.Fatalf("the report does not state the kinds: %q", line)
	}
}

func scopedService(st *store.Store, retriever search.Retriever, writer model.Model, cat *skills.Catalog) *Service {
	svc := &Service{
		Engine: &Engine{
			Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
			Log: slog.New(slog.DiscardHandler),
		},
		Model: writer, Loader: prompts.Loader{}, Store: st, Methods: cat,
		MethodNames:   []string{"compare-sources", "build-a-timeline", "literature-review"},
		Harvest:       HarvestDeps{Retriever: retriever, Model: writer, Store: st, Config: DefaultHarvest()},
		Writer:        WriteDeps{Model: writer, Loader: prompts.Loader{}, Store: st},
		Ground:        retriever,
		Conversations: st,
	}
	svc.Steps()
	return svc
}

func TestAQuestionNamingTheOtherKindIsRefused(t *testing.T) {
	svc := &Service{MethodNames: []string{"literature-review"}}
	_, err := svc.ResolveJobScopeRequest(context.Background(), JobScopeRequest{Kinds: []string{"other"}})
	if err == nil || !strings.Contains(err.Error(), "never searched") {
		t.Fatalf("the other kind was accepted: %v", err)
	}
	_ = uuid.Nil
}
