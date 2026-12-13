//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/skills"
)

type citingWriter struct{ method string }

func (c *citingWriter) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func (c *citingWriter) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := allIDsDraft(prompt)
	switch {
	case strings.Contains(prompt, "A reader rewrote one line of inquiry"):
		raw, _ := json.Marshal(map[string]any{"queries": []string{"trade"}, "rationale": "About trade."})
		text = string(raw)
	case strings.Contains(prompt, "You draft a research plan"), strings.Contains(prompt, "You revise a research plan"):
		raw, _ := json.Marshal(planForMethod(c.method))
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

func allIDsDraft(prompt string) string {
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
	if len(ids) == 0 {
		return `{"summary":"","sections":[],"open_questions":[]}`
	}
	marks := ""
	evidence := make([]int64, 0, len(ids))
	for _, id := range ids {
		marks += fmt.Sprintf(" [%d]", id)
		evidence = append(evidence, id)
	}
	raw, _ := json.Marshal(map[string]any{
		"summary": "It read what it was given" + marks + ".",
		"sections": []map[string]any{{
			"sub_question_id": "q1", "title": "What it read",
			"paragraphs": []string{"It read these" + marks + "."},
			"evidence":   [][]int64{evidence},
		}},
		"open_questions": []any{},
	})
	return string(raw)
}

func TestADefaultQuestionCanCiteAMarkedAndAnUnmarkedDocument(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	seedMarkedDocuments(t, st, provider)

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	writer := &citingWriter{method: "literature-review"}
	svc := scopedService(st, retriever, writer, &cat)

	owner := "research-both-" + time.Now().Format("150405.000000000")
	view, err := svc.StartScoped(ctx, owner, nil, false, "What do these documents say about trade?",
		"literature-review", nil, false, store.DefaultScope())
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	plan := planForMethod("literature-review")
	plan.FocusOnly = true
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "w1", Term: "A News Desk Report", Kind: "work"},
		Concept{ID: "w2", Term: "A Book Chapter", Kind: "work"},
	)
	if _, err := svc.UpdatePlan(ctx, owner, view.ID, view.PlanRevision, plan); err != nil {
		t.Fatalf("plan: %v", err)
	}
	if _, err := svc.Approve(ctx, owner, view.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	driveToDone(t, ctx, svc, st, view.ID)

	evidence, err := st.ListEvidence(ctx, view.ID)
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	titles := make(map[string]bool, len(evidence))
	for _, row := range evidence {
		titles[row.Title] = true
	}
	if !titles["A News Desk Report"] {
		t.Fatalf("a marked document was not readable by a default question: %v", titles)
	}
	if !titles["A Book Chapter"] {
		t.Fatalf("an unmarked document was not readable: %v", titles)
	}
	_ = uuid.Nil
}

func seedMarkedDocuments(t *testing.T, st *store.Store, provider string) {
	t.Helper()
	for _, doc := range []struct {
		title      string
		journalism bool
	}{
		{"A News Desk Report", true},
		{"A Book Chapter", false},
	} {
		marked := doc.journalism
		seedMarkedArticle(t, st, provider, doc.title, &marked)
	}
}
