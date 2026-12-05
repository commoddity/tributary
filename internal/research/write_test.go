package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/report"
	"github.com/commoddity/tributary/internal/store"
)

func TestAssembleDropsUncitedClaimsAndUnpairedContradictions(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "It fell."},
	}
	sources, byChunk := sourcesOf(rows)
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed."}
	draft.Sections = append(draft.Sections, struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	}{SubQuestionID: "q1", Title: "Early use", Paragraphs: []string{
		"Supported claim.", "Uncited claim.", "Claim citing a stranger.", "Second supported claim.",
	}, Evidence: [][]int64{{11}, {}, {999}, {12}}})
	draft.Contradictions = append(draft.Contradictions, struct {
		ClaimA    string  `json:"claim_a"`
		EvidenceA []int64 `json:"evidence_a"`
		ClaimB    string  `json:"claim_b"`
		EvidenceB []int64 `json:"evidence_b"`
		Note      string  `json:"note"`
	}{ClaimA: "One side only.", EvidenceA: []int64{11}, ClaimB: "Nothing.", EvidenceB: []int64{999}})
	draft.Contradictions = append(draft.Contradictions, struct {
		ClaimA    string  `json:"claim_a"`
		EvidenceA []int64 `json:"evidence_a"`
		ClaimB    string  `json:"claim_b"`
		EvidenceB []int64 `json:"evidence_b"`
		Note      string  `json:"note"`
	}{ClaimA: "It rose.", EvidenceA: []int64{11}, ClaimB: "It fell.", EvidenceB: []int64{12}})

	rep := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sources, byChunk)
	if len(rep.Sections) != 1 || len(rep.Sections[0].Blocks) != 2 {
		t.Fatalf("blocks %+v", rep.Sections)
	}
	if rep.Sections[0].Blocks[0].Text != "Supported claim." || rep.Sections[0].Blocks[1].Text != "Second supported claim." {
		t.Fatalf("kept the wrong blocks: %+v", rep.Sections[0].Blocks)
	}
	if rep.Sections[0].Blocks[0].Footnotes[0] != 1 || rep.Sections[0].Blocks[1].Footnotes[0] != 2 {
		t.Fatalf("footnotes %+v", rep.Sections[0].Blocks)
	}
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions %+v", rep.Contradictions)
	}
	if rep.Contradictions[0].EvidenceA != 1 || rep.Contradictions[0].EvidenceB != 2 {
		t.Fatalf("contradiction refs %+v", rep.Contradictions[0])
	}
}

func TestWriteStoresOneReport(t *testing.T) {
	rows := []store.EvidenceRow{{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."}}
	mem := &reportMem{rows: rows}
	fake := &scriptModel{repeat: `{"summary":"It narrowed.","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["A relation."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	plan := samplePlan()
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "How did it change?", Method: "literature-review"}, plan, 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: mem,
		Method: func(string) (string, map[string]string) {
			return "Read the section.", map[string]string{"value": "a relation"}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mem.saved != 1 || len(rep.Sources) != 1 {
		t.Fatalf("saved %d sources %d", mem.saved, len(rep.Sources))
	}
	if !strings.Contains(fake.last, "Read the section.") || !strings.Contains(fake.last, "value: a relation") {
		t.Fatal("the method body or glossary is missing from the prompt")
	}
	if !strings.Contains(rep.Markdown(), "^1") {
		t.Fatalf("markdown:\n%s", rep.Markdown())
	}
}

func TestReviewReturnsGaps(t *testing.T) {
	fake := &scriptModel{repeat: `{"unsupported":["one claim"],"gaps":["what changed in 1867"]}`}
	draft, err := Review(context.Background(), store.ResearchJob{Question: "q"}, report.Report{Question: "q"}, WriteDeps{
		Model: fake, Loader: prompts.Loader{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Gaps) != 1 || draft.Gaps[0] != "what changed in 1867" || len(draft.Unsupported) != 1 {
		t.Fatalf("draft %+v", draft)
	}
}

type reportMem struct {
	rows  []store.EvidenceRow
	saved int
	last  report.Report
}

func (m *reportMem) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return m.rows, nil
}

func (m *reportMem) SaveReport(_ context.Context, _ uuid.UUID, _ int, rep report.Report, _, _ string) error {
	m.saved++
	m.last = rep
	return nil
}

func (m *reportMem) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return m.last, nil
}

// requestModel records the request and answers with a fixed text.
type requestModel struct {
	text string
	req  model.GenerateRequest
}

func (m *requestModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.req = req
	return model.GenerateResponse{Text: m.text, Provider: "fake", Model: "fake"}, nil
}

func (m *requestModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestWriterIsAStructuredCaller pins the two properties that made a real job
// retry writing forever: the budget has to leave room for reasoning, and the
// answer must not be held to the chat length floor. A model that reasons before
// writing spent the whole 3000-token budget on reasoning, returned no text, and
// the chain reported "near-empty answer" on every attempt.
func TestWriterIsAStructuredCaller(t *testing.T) {
	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	mem := &reportMem{rows: []store.EvidenceRow{{
		ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation.",
	}}}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: mem,
	}); err != nil {
		t.Fatal(err)
	}
	if !m.req.AllowShort {
		t.Fatal("the writer is a structured caller but was held to the chat length floor")
	}
	if m.req.MaxTokens < 8000 {
		t.Fatalf("max tokens = %d, too small to leave room for reasoning", m.req.MaxTokens)
	}
}

// TestReviewerIsAStructuredCaller covers the same trap in the review call, whose
// valid answer `{}` also reads as near-empty to a chat-length guard.
func TestReviewerIsAStructuredCaller(t *testing.T) {
	m := &requestModel{text: `{"gaps":[]}`}
	if _, err := Review(context.Background(), store.ResearchJob{Question: "q"}, report.Report{Question: "q"}, WriteDeps{
		Model: m, Loader: prompts.Loader{},
	}); err != nil {
		t.Fatal(err)
	}
	if !m.req.AllowShort {
		t.Fatal("the reviewer is a structured caller but was held to the chat length floor")
	}
}

// TestParagraphMarkersBecomeFootnoteNumbers is the bug behind a page full of
// dead [3887] links. The model is given evidence ids and writes them into the
// prose; the report numbers its footnotes 1..n. The marker pointed at nothing,
// so the page showed it as grey text and had to name the work in words instead.
func TestParagraphMarkersBecomeFootnoteNumbers(t *testing.T) {
	byChunk := map[int64]int{3887: 1, 3942: 2, 4094: 3}
	cases := []struct{ in, want string }{
		{"The surplus leaves Africa [3887].", "The surplus leaves Africa [1]."},
		{"Two passages agree [3887][4094].", "Two passages agree [1][3]."},
		// A number already in the report's own range is left alone.
		{"Already a footnote [2].", "Already a footnote [2]."},
		// A number that resolves to nothing is removed, not left as a dead link.
		{"A stray marker [9999] here.", "A stray marker  here."},
		{"No markers at all.", "No markers at all."},
	}
	for _, c := range cases {
		if got := rewriteMarkers(c.in, byChunk); got != c.want {
			t.Errorf("rewriteMarkers(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestWriteRenumbersTheProseEndToEnd proves the rewrite reaches the stored
// report, not only the helper: a model that writes chunk ids into a paragraph
// must produce prose whose markers match the footnotes the report renders.
func TestWriteRenumbersTheProseEndToEnd(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 9001, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
		{ChunkID: 9002, Title: "Other Notes", SourceName: "Example Gazette", Quote: "It fell."},
	}
	fake := &scriptModel{repeat: `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["The river rose [9002] and fell [9001]."],"evidence":[[9001,9002]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: &reportMem{rows: rows},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sections) != 1 || len(rep.Sections[0].Blocks) != 1 {
		t.Fatalf("report %+v", rep)
	}
	got := rep.Sections[0].Blocks[0].Text
	if strings.Contains(got, "9001") || strings.Contains(got, "9002") {
		t.Fatalf("a chunk id survived into the prose: %q", got)
	}
	if !strings.Contains(got, "[1]") || !strings.Contains(got, "[2]") {
		t.Fatalf("the markers were not renumbered: %q", got)
	}
}
