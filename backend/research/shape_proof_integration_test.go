//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/skills"
)

func shapeOfDraft(method string, id int64) string {
	sections := map[string]string{
		"compare-sources": fmt.Sprintf(`[
			{"work":"Coastal Trade and Uneven Growth","title":"One side","paragraphs":["It argues the coast set the terms [%[1]d]."],"evidence":[[%[1]d]]},
			{"work":"Collected Essays on Development","title":"The other side","paragraphs":["It argues the interior did [%[1]d]."],"evidence":[[%[1]d]]}
		]`, id),
		"build-a-timeline": fmt.Sprintf(`[
			{"period":"before the port","title":"Before","paragraphs":["Trade was inland first [%[1]d]."],"evidence":[[%[1]d]]},
			{"period":"after the port","title":"After","paragraphs":["The port reorganised it [%[1]d]."],"evidence":[[%[1]d]]}
		]`, id),
		"literature-review": fmt.Sprintf(`[
			{"sub_question_id":"q1","title":"The first use","paragraphs":["The term enters here [%[1]d]."],"evidence":[[%[1]d]]},
			{"sub_question_id":"q2","title":"The revision","paragraphs":["It is revised here [%[1]d]."],"evidence":[[%[1]d]]}
		]`, id),
	}
	return fmt.Sprintf(`{"summary":"The sources answer it [%d].","sections":%s,"open_questions":[]}`,
		id, sections[method])
}

func citedID(prompt string) int64 {
	for _, line := range strings.Split(prompt, "\n") {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "[")
		if !ok {
			continue
		}
		idText, _, ok := strings.Cut(rest, "]")
		if !ok {
			continue
		}
		var id int64
		if _, err := fmt.Sscanf(idText, "%d", &id); err == nil && id > 0 {
			return id
		}
	}
	return 0
}

func planForMethod(method string) Plan {
	plan := samplePlan()
	plan.Method = method
	plan.SubQuestions[0].Text = "What does the harbour ledger record about coastal shipments?"
	plan.SubQuestions[0].Queries = []string{"harbour ledger coastal shipment", "harbour tariff shipment", "harbour warehouse release"}
	plan.SubQuestions[1].Queries = []string{"harbour tariff shipment", "harbour ledger"}
	plan.SubQuestions[2].Queries = []string{"harbour warehouse release"}
	plan.Concepts = []Concept{
		{ID: "c1", Term: "harbour tariff", Kind: "concept", Sense: "what each shipment paid at the coast", Gloss: "what paid"},
	}
	plan.Relations = nil
	switch method {
	case "compare-sources":
		plan.Concepts = append(plan.Concepts,
			Concept{ID: "w1", Term: "Coastal Trade and Uneven Growth", Kind: "work"},
			Concept{ID: "w2", Term: "Collected Essays on Development", Kind: "work"},
		)
	case "build-a-timeline":
		plan.Concepts = append(plan.Concepts,
			Concept{ID: "p1", Term: "before the port", Kind: "period", Sense: "the inland trade", Gloss: "inland"},
			Concept{ID: "p2", Term: "after the port", Kind: "period", Sense: "the coastal trade", Gloss: "coastal"},
		)
	}
	return plan
}

type methodWriter struct {
	method string
}

func (m *methodWriter) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func (m *methodWriter) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := shapeOfDraft(m.method, citedID(prompt))
	switch {
	case strings.Contains(prompt, queryRewriteMarker):
		raw, _ := json.Marshal(map[string]any{"queries": []string{"trade"}, "rationale": "The rewritten line is about trade."})
		text = string(raw)
	case strings.Contains(prompt, "You draft a research plan"), strings.Contains(prompt, "You revise a research plan"):
		raw, _ := json.Marshal(planForMethod(m.method))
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

func TestOneQuestionThreeShapes(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	seedTitledArticle(t, st, provider, "Coastal Trade and Uneven Growth")
	seedTitledArticle(t, st, provider, "Collected Essays on Development")

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{"compare-sources", "build-a-timeline", "literature-review"} {
		t.Run(method, func(t *testing.T) {
			writer := &methodWriter{method: method}
			svc := &Service{
				Engine: &Engine{
					Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
					Log: slog.New(slog.DiscardHandler),
				},
				Model: writer, Loader: prompts.Loader{}, Store: st, Methods: &cat,
				MethodNames:   []string{"compare-sources", "build-a-timeline", "literature-review"},
				Harvest:       HarvestDeps{Retriever: retriever, Model: writer, Store: st, Config: DefaultHarvest()},
				Writer:        WriteDeps{Model: writer, Loader: prompts.Loader{}, Store: st},
				Ground:        retriever,
				Conversations: st,
			}
			svc.Steps()

			owner := "research-shape-" + method + "-" + time.Now().Format("150405.000000000")
			view, err := svc.StartScoped(ctx, owner, nil, false, "How did the coast's trade work?",
				method, nil, false, store.DefaultScope())
			if err != nil {
				t.Fatalf("start: %v", err)
			}
			plan := planForMethod(method)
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
			assertShape(t, method, rep)
			assertEverySourceIsStoredEvidence(t, ctx, st, view.ID, rep)
			if !strings.Contains(rep.ScopeLine(), methodLabelFor(method)) {
				t.Fatalf("the report does not state its method: %q", rep.ScopeLine())
			}
		})
	}
}

func seedTitledArticle(t *testing.T, st *store.Store, provider, title string) {
	t.Helper()
	seedMarkedArticle(t, st, provider, title, nil)
}

func seedMarkedArticle(t *testing.T, st *store.Store, provider, title string, journalism *bool) {
	t.Helper()
	ctx := t.Context()
	raw, err := os.ReadFile(filepath.Join("..", "..", "samples", "articles", "pg-21040-pigeons.json"))
	if err != nil {
		t.Fatalf("sample article: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["provider"] = provider
	body["external_id"] = fmt.Sprintf("shape-%d-%s", time.Now().UnixNano(), strings.ReplaceAll(title, " ", "-"))
	body["title"] = title
	body["sections"] = proofSections(title)
	if journalism != nil {
		body["is_journalism"] = *journalism
	}
	rewritten, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	embedModel, label := "proof-model", "local"
	if active, aerr := st.ActiveEmbeddingSet(ctx); aerr == nil {
		embedModel, label = active.ModelID, active.EndpointLabel
	}
	emb := embed.NewFake("Given a research question, retrieve passages that answer it")
	pipe := &ingest.Pipeline{
		Store: st, Embedder: emb, MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: embedModel, EmbedEndpointLabel: label,
	}
	result, err := pipe.Upsert(ctx, []json.RawMessage{rewritten})
	if err != nil {
		t.Fatalf("seed %q: %v", title, err)
	}
	requireSeededDocument(t, title, result)
}

func requireSeededDocument(t *testing.T, title string, result ingest.UpsertResult) {
	t.Helper()
	for _, doc := range result.Documents {
		if doc.Status == "rejected" {
			t.Fatalf("seed %q was rejected: %+v", title, doc.Reasons)
		}
	}
}

func proofSections(title string) []map[string]any {
	return []map[string]any{{
		"path": []string{"Intro"}, "title": "Intro", "text": proofPassageFor(title),
	}}
}

// proofSubject is the passage a scoped question about the proof's subject reaches.
const proofSubject = "The harbour ledger records every coastal shipment, and the harbour " +
	"tariff was levied on each shipment before the harbour warehouse released it."

func proofPassageFor(title string) string {
	return proofSubject + " " + title + " records it separately."
}

func methodLabelFor(method string) string {
	switch method {
	case "compare-sources":
		return "Compared"
	case "build-a-timeline":
		return "Ordered"
	default:
		return "Surveyed"
	}
}

func assertShape(t *testing.T, method string, rep report.Report) {
	t.Helper()
	ids := make([]string, 0, len(rep.Sections))
	kinds := make([]string, 0, len(rep.Sections))
	for _, section := range rep.Sections {
		ids = append(ids, section.ID)
		kinds = append(kinds, section.Kind)
	}
	switch method {
	case "compare-sources":
		if len(ids) != 2 || ids[0] != "Coastal Trade and Uneven Growth" || ids[1] != "Collected Essays on Development" {
			t.Fatalf("a comparison is not per work: %+v", ids)
		}
		assertKinds(t, kinds, sectionKindWork)
	case "build-a-timeline":
		if len(ids) != 2 || ids[0] != "before the port" || ids[1] != "after the port" {
			t.Fatalf("a timeline is not in the plan's period order: %+v", ids)
		}
		assertKinds(t, kinds, sectionKindPeriod)
	default:
		if len(ids) == 0 || !strings.HasPrefix(ids[0], "q") {
			t.Fatalf("a survey is not per sub-question: %+v", ids)
		}
		assertKinds(t, kinds, sectionKindSubQuestion)
	}
}

func assertKinds(t *testing.T, kinds []string, want string) {
	t.Helper()
	if len(kinds) == 0 {
		t.Fatal("the report has no sections to carry a kind")
	}
	for i, kind := range kinds {
		if kind != want {
			t.Fatalf("section %d carries kind %q, want %q: a view groups on it", i, kind, want)
		}
	}
}

func assertEverySourceIsStoredEvidence(t *testing.T, ctx context.Context, st *store.Store, id uuid.UUID, rep report.Report) {
	t.Helper()
	evidence, err := st.ListEvidence(ctx, id)
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	stored := make(map[int64]bool, len(evidence))
	for _, row := range evidence {
		stored[row.ChunkID] = true
	}
	if len(rep.Sources) == 0 {
		t.Fatal("the report cites nothing")
	}
	for _, src := range rep.Sources {
		if !stored[src.ChunkID] {
			t.Fatalf("footnote %d is not this job's stored evidence", src.ChunkID)
		}
	}
}
