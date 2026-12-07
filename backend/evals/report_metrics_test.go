package evals

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReport_isByteIdentical is the determinism guarantee the intent asks for:
// two runs over the same results produce the same files, so a diff between runs
// shows only what changed.
func TestReport_isByteIdentical(t *testing.T) {
	mk := func() Report {
		return Report{
			Set:          "public-sample",
			StartedAt:    "2026-12-07T00:00:00Z",
			JudgePrompt:  "v6",
			AnswerPrompt: "v16",
			Questions: []Answer{
				{QuestionID: "b", Kind: KindLookup, Question: "Q b?"},
				{QuestionID: "a", Kind: KindTheory, Question: "Q a?"},
			},
			Retrieval: &RetrievalReport{
				Set: "public-sample",
				Scores: &Scores{
					ScoredCount: 2,
					Recall:      map[int]float64{5: 0.5, 10: 0.75, 20: 1},
					NDCG:        0.8,
					MRR:         0.6,
					ByClass: map[Class]*Scores{
						ClassGeneral:      {ScoredCount: 1, Recall: map[int]float64{5: 1}, NDCG: 1, MRR: 1},
						ClassWorkInCorpus: {ScoredCount: 1, Recall: map[int]float64{5: 0}, NDCG: 0.6, MRR: 0.2},
					},
					ByKind: map[Kind]*Scores{
						KindTheory: {ScoredCount: 1, Recall: map[int]float64{5: 1}},
						KindLookup: {ScoredCount: 1, Recall: map[int]float64{5: 0}},
					},
					ByContentType: map[string]*Scores{
						"book":    {ScoredCount: 1, Recall: map[int]float64{5: 1}},
						"article": {ScoredCount: 1, Recall: map[int]float64{5: 0}},
					},
				},
			},
		}
	}
	dirA := t.TempDir()
	dirB := t.TempDir()
	if err := mk().Write(dirA); err != nil {
		t.Fatalf("Write A: %v", err)
	}
	if err := mk().Write(dirB); err != nil {
		t.Fatalf("Write B: %v", err)
	}
	for _, name := range []string{"report.md", "report.json"} {
		a, err := os.ReadFile(filepath.Join(dirA, name))
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dirB, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(a) != string(b) {
			t.Fatalf("%s differs between two runs over the same results", name)
		}
	}
}

// TestReport_markdownSortsBreakdowns checks the map-iteration trap: a breakdown is
// a map, and rendering it unsorted makes the report differ between runs.
func TestReport_markdownSortsBreakdowns(t *testing.T) {
	r := Report{
		Set:          "public-sample",
		StartedAt:    "2026-12-07T00:00:00Z",
		JudgePrompt:  "v6",
		AnswerPrompt: "v16",
		Retrieval: &RetrievalReport{
			Set: "public-sample",
			Scores: &Scores{
				ScoredCount: 3,
				Recall:      map[int]float64{5: 0.5, 10: 0.6, 20: 0.7},
				ByClass: map[Class]*Scores{
					ClassWorkInCorpus: {ScoredCount: 1, Recall: map[int]float64{5: 0.1}},
					ClassGeneral:      {ScoredCount: 1, Recall: map[int]float64{5: 0.9}},
					ClassWorkAbsent:   {ScoredCount: 1, Recall: map[int]float64{5: 0.5}},
				},
			},
		},
	}
	md := r.Markdown()
	// The order is the declared class order, so a run cannot scramble the table.
	want := []string{"work_in_corpus", "work_absent", "general"}
	last := -1
	for _, token := range want {
		i := indexOf(md, token)
		if i < 0 {
			t.Fatalf("markdown does not mention %q", token)
		}
		if i < last {
			t.Fatalf("%q appears out of order in the report", token)
		}
		last = i
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestReport_recordsRunConfig checks the reproducibility record the intent
// requires: a report must say what it measured with, not only what it measured.
func TestReport_recordsRunConfig(t *testing.T) {
	r := Report{
		Set:          "public-sample",
		StartedAt:    "2026-12-07T00:00:00Z",
		JudgePrompt:  "v6",
		AnswerPrompt: "v16",
		Config: RunConfig{
			EmbeddingModel: "an-embedder",
			Reranker:       "a-reranker",
			RetrievalLimit: 20,
			Keep:           12,
			MaxPerDocument: 3,
			SetPathHash:    "abc123",
			SetQuestions:   11,
		},
	}
	md := r.Markdown()
	for _, want := range []string{"an-embedder", "a-reranker", "abc123", "20"} {
		if indexOf(md, want) < 0 {
			t.Errorf("markdown does not record %q", want)
		}
	}
}
