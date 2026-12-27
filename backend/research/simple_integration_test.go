//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/skills"
)

type simpleIntegrationModel struct {
	plannerCalls int
	rewriteCalls int
	judgeCalls   int
	writeCalls   int
}

func (m *simpleIntegrationModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	switch {
	case strings.Contains(prompt, simpleQueryRewriteMarker):
		m.rewriteCalls++
		return model.GenerateResponse{Text: `{"queries":["sample text subject"]}`, Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You judge whether each candidate passage"):
		m.judgeCalls++
		return model.GenerateResponse{Text: simpleJudgeAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You write a short direct answer"):
		m.writeCalls++
		return model.GenerateResponse{Text: simpleWriteAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	default:
		m.plannerCalls++
		raw, _ := json.Marshal(proofPlan())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	}
}

func (m *simpleIntegrationModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func promptEvidenceIDs(prompt string) []int64 {
	var ids []int64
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
			ids = append(ids, id)
		}
	}
	return ids
}

func simpleCandidateIDs(prompt string) []int64 {
	var ids []int64
	for _, line := range strings.Split(prompt, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "- chunk_id ")
		if !ok {
			continue
		}
		field, _, _ := strings.Cut(rest, " ")
		var id int64
		if _, err := fmt.Sscanf(field, "%d", &id); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func simpleJudgeAnswer(prompt string) string {
	ids := simpleCandidateIDs(prompt)
	keep := make([]map[string]any, 0, len(ids))
	for i, id := range ids {
		keep = append(keep, map[string]any{"chunk_id": id, "score": 100 - i, "why": "answers the question"})
	}
	raw, _ := json.Marshal(map[string]any{"keep": keep})
	return string(raw)
}

func simpleWriteAnswer(prompt string) string {
	ids := promptEvidenceIDs(prompt)
	if len(ids) == 0 {
		return `{"intro":"","works":[]}`
	}
	works := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		works = append(works, map[string]any{
			"chunk_id": id,
			"text":     fmt.Sprintf("This passage answers the question [%d].", id),
		})
	}
	raw, _ := json.Marshal(map[string]any{
		"intro": fmt.Sprintf("The corpus answers it [%d].", ids[0]),
		"works": works,
	})
	return string(raw)
}

func TestSimpleRetrievalPath(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	_, retriever := seedCorpus(t, st)
	mdl := &simpleIntegrationModel{}
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine: &Engine{
			Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
			Log: slog.New(slog.DiscardHandler),
		},
		Model: mdl, Loader: prompts.Loader{}, Store: st, Methods: &cat,
		MethodNames:   []string{"simple-retrieval"},
		Harvest:       HarvestDeps{Retriever: retriever, Model: mdl, Store: st, Config: DefaultHarvest()},
		Writer:        WriteDeps{Model: mdl, Loader: prompts.Loader{}, Store: st},
		Ground:        retriever,
		Conversations: st,
	}
	svc.Steps()

	owner := fmt.Sprintf("simple-proof-%d", time.Now().UnixNano())
	conv, err := st.BeginChatTurn(ctx, owner, nil, "What does the sample text say about its subject?")
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	view, err := svc.Start(ctx, owner, &conv.ConversationID, true, "What does the sample text say about its subject?", "simple-retrieval")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(Done) {
		got, _ := st.GetResearchJob(ctx, view.ID)
		t.Fatalf("state %s error %q, want done on the first response", view.State, got.Error)
	}
	if mdl.plannerCalls != 0 {
		t.Fatalf("planner ran %d times, want 0 for simple retrieval", mdl.plannerCalls)
	}
	if mdl.judgeCalls != 1 || mdl.writeCalls != 1 {
		t.Fatalf("judge=%d write=%d, want 1 and 1", mdl.judgeCalls, mdl.writeCalls)
	}

	rep, err := svc.Export(ctx, owner, view.ID)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(rep.Sections) == 0 || len(rep.Sources) == 0 {
		t.Fatalf("report sections=%d sources=%d, want both present", len(rep.Sections), len(rep.Sources))
	}
	if rep.Summary == "" {
		t.Fatal("report summary is empty")
	}
	for _, src := range rep.Sources {
		if src.ChunkID == 0 || src.DocumentID == 0 || src.DeepLink == "" {
			t.Fatalf("source missing identity or link: %+v", src)
		}
	}
	for _, section := range rep.Sections {
		if section.Kind != "work" || len(section.Blocks) == 0 {
			t.Fatalf("section = %+v, want one cited work block", section)
		}
	}
	if len(rep.Sections) > simpleMaxResults {
		t.Fatalf("sections = %d, want at most %d", len(rep.Sections), simpleMaxResults)
	}

	detail, err := st.GetConversation(ctx, owner, conv.ConversationID)
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	var reportTurns, planTurns int
	var reportCitations int
	for _, message := range detail.Messages {
		switch message.Kind {
		case store.MessageKindResearchPlan:
			planTurns++
		case store.MessageKindResearchReport:
			reportTurns++
			reportCitations = len(message.Citations)
		}
	}
	if planTurns != 0 {
		t.Fatalf("plan turns = %d, want 0 for simple retrieval", planTurns)
	}
	if reportTurns != 1 {
		t.Fatalf("report turns = %d, want 1", reportTurns)
	}
	if reportCitations != len(rep.Sources) {
		t.Fatalf("report turn has %d citations, report has %d sources", reportCitations, len(rep.Sources))
	}

	evidence, err := st.ListEvidence(ctx, view.ID)
	if err != nil || len(evidence) == 0 {
		t.Fatalf("evidence %d err %v, want the kept rows stored", len(evidence), err)
	}

	job, err := st.GetResearchJob(ctx, view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.SpendUSD != 0 {
		t.Fatalf("spend = %v, want zero for the fake model", job.SpendUSD)
	}

	firstRecords := 0
	for _, message := range detail.Messages {
		if message.Kind == store.MessageKindResearchReport {
			firstRecords = len(message.Citations)
			if firstRecords == 0 {
				t.Fatal("parent report turn has no citations")
			}
		}
	}

	follow, err := svc.StartFollowUp(ctx, owner, FollowUp{
		Parent:   view.ID,
		Question: "What else does the sample text say about its subject?",
	})
	if err != nil {
		t.Fatalf("follow up: %v", err)
	}
	if follow.State != string(Done) {
		got, _ := st.GetResearchJob(ctx, follow.ID)
		t.Fatalf("follow-up state %s error %q, want done on the first response", follow.State, got.Error)
	}
	child, err := st.GetResearchJob(ctx, follow.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.FollowUpOf != view.ID {
		t.Fatalf("follow_up_of = %s, want %s", child.FollowUpOf, view.ID)
	}
	childRep, err := svc.Export(ctx, owner, follow.ID)
	if err != nil {
		t.Fatalf("export follow-up: %v", err)
	}
	if len(childRep.Sections) == 0 || len(childRep.Sources) == 0 {
		t.Fatalf("follow-up sections=%d sources=%d, want both present", len(childRep.Sections), len(childRep.Sources))
	}
	childDetail, err := st.GetConversation(ctx, owner, conv.ConversationID)
	if err != nil {
		t.Fatalf("conversation after follow-up: %v", err)
	}
	var childReports int
	var parentCitations int
	for _, message := range childDetail.Messages {
		if message.Kind != store.MessageKindResearchReport {
			continue
		}
		childReports++
		var payload struct {
			JobID string `json:"job_id"`
		}
		if json.Unmarshal(message.Payload, &payload) == nil && payload.JobID == view.ID.String() {
			parentCitations = len(message.Citations)
		}
	}
	if childReports != 2 {
		t.Fatalf("report turns = %d, want 2 (parent and follow-up)", childReports)
	}
	if parentCitations != firstRecords {
		t.Fatalf("parent turn citations = %d, want %d untouched", parentCitations, firstRecords)
	}
	if mdl.judgeCalls != 2 || mdl.writeCalls != 2 {
		t.Fatalf("judge=%d write=%d, want 2 each after follow-up", mdl.judgeCalls, mdl.writeCalls)
	}
}
