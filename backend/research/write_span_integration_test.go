//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
)

func TestWriteStoresClaimScopedSpanOffsetsOnTheRealStore(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	owner := fmt.Sprintf("span-report-%d", time.Now().UnixNano())
	job, err := st.CreateResearchJob(ctx, owner, "What happened to the river?", "literature-review", uuid.Nil, nil, 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cleanOwner(t, st, owner)

	text := "The river rises in spring. The river falls in autumn."
	start := 500
	end := start + len([]rune(text))
	locator := reading.Locator{DocumentID: 2, SectionPath: []string{"Chapter 1"}, StartChar: &start, EndChar: &end}
	if err := st.SaveEvidence(ctx, job.ID, store.Evidence{
		ChunkID: 11, DocumentID: 2, SubQuestion: "q1", Quote: text,
		Title: "River Notes", SourceName: "Example Gazette", Locator: locator,
	}); err != nil {
		t.Fatal(err)
	}

	draft := map[string]any{
		"summary": `The river rises in spring [11:"The river rises in spring."].`,
		"sections": []map[string]any{{
			"sub_question_id": "q1", "title": "River",
			"paragraphs": []string{`The river falls in autumn [11:"The river falls in autumn."].`},
			"evidence":   [][]int64{{11}},
		}},
		"synthesis":      map[string]any{"paragraphs": []string{}, "evidence": [][]int64{}},
		"contradictions": []any{},
		"open_questions": []string{},
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Write(context.Background(), store.ResearchJob{ID: job.ID, Question: job.Question, Method: job.Method}, samplePlan(), 1, WriteDeps{
		Model: &scriptModel{repeat: string(raw)}, Loader: prompts.Loader{}, Store: st,
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	stored, err := st.LatestReport(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("LatestReport: %v", err)
	}
	if len(rep.Sources) != 2 || len(stored.Sources) != 2 {
		t.Fatalf("sources rep=%d stored=%d", len(rep.Sources), len(stored.Sources))
	}
	first := stored.Sources[0]
	if first.Quote != "The river rises in spring." {
		t.Fatalf("stored span quote = %q", first.Quote)
	}
	if first.Locator.StartChar == nil || *first.Locator.StartChar != start {
		t.Fatalf("stored span start = %v, want %d", first.Locator.StartChar, start)
	}
	if first.Locator.EndChar == nil || *first.Locator.EndChar != start+len([]rune(first.Quote)) {
		t.Fatalf("stored span end = %v, want %d", first.Locator.EndChar, start+len([]rune(first.Quote)))
	}
	second := stored.Sources[1]
	secondStart := start + len([]rune("The river rises in spring. "))
	if second.Locator.StartChar == nil || *second.Locator.StartChar != secondStart {
		t.Fatalf("second stored span start = %v, want %d", second.Locator.StartChar, secondStart)
	}
	if second.Claim != "The river falls in autumn" {
		t.Fatalf("second stored span claim = %q", second.Claim)
	}
}
