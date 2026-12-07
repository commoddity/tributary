package research

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func TestAssembleDropsUncitedClaimsAndUnpairedContradictions(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "It fell."},
	}
	sources := sourcesOf(rows)
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Sections = append(draft.Sections, struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	}{SubQuestionID: "q1", Title: "Early use", Paragraphs: []string{
		// The id sits after the claim it supports.
		"Supported claim [11].", "Uncited claim.", "Claim citing a stranger [999].", "Second supported claim [12].",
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

	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sources)
	if err != nil {
		t.Fatalf("a draft whose paragraphs carry markers was rejected: %v", err)
	}
	// The summary cites 11 first, so it holds number 1; the paragraph citing 12
	// takes 2, and the paragraph citing a stranger is dropped rather than
	// presented as sourced.
	if len(rep.Sections) != 1 || len(rep.Sections[0].Blocks) != 2 {
		t.Fatalf("blocks %+v", rep.Sections)
	}
	if rep.Sections[0].Blocks[0].Text != "Supported claim [1]." || rep.Sections[0].Blocks[1].Text != "Second supported claim [2]." {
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
	// Two sources, numbered from the summary onward, with no gaps and nothing
	// read-but-unused.
	if len(rep.Sources) != 2 || rep.Sources[0].ChunkID != 11 || rep.Sources[1].ChunkID != 12 {
		t.Fatalf("sources %+v", rep.Sources)
	}
}

// TestNumberingFollowsTheReaderNotTheEvidenceTable is the reported bug: a
// paragraph rendered "…in the contemporary sense. [1] [3] [4] [6]", so numbers
// 2 and 5 were missing and could not be followed.
//
// Numbers are assigned in the order the report cites them, so the sequence is
// dense and ordered even when the evidence rows arrive in a different order.
func TestNumberingFollowsTheReaderNotTheEvidenceTable(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 400, Title: "Front matter"},
		{ChunkID: 401, Title: "Chapter one"},
		{ChunkID: 402, Title: "Chapter two"},
	}
	sources := sourcesOf(rows)
	draft := writeDraft{}
	draft.Sections = append(draft.Sections, struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	}{SubQuestionID: "q1", Title: "Argument", Paragraphs: []string{
		// Deliberately not chunk order, and deliberately not starting at 400.
		"One claim [402]. Another [400]. A third [401].",
	}})

	rep, err := assemble(store.ResearchJob{Question: "q"}, samplePlan(), draft, sources)
	if err != nil {
		t.Fatal(err)
	}
	text := rep.Sections[0].Blocks[0].Text
	if text != "One claim [1]. Another [2]. A third [3]." {
		t.Fatalf("markers are not dense reading order: %q", text)
	}
	if rep.Sources[0].ChunkID != 402 || rep.Sources[1].ChunkID != 400 || rep.Sources[2].ChunkID != 401 {
		t.Fatalf("sources are not in citation order: %+v", rep.Sources)
	}
}

// TestAParagraphWithNoMarkerIsCitedAtItsEnd keeps a paragraph that arrived with
// no marker sourced rather than dropped — but a report that mostly leaned on that
// fallback is rejected, because the attribution is then a guess.
func TestAParagraphWithNoMarkerIsCitedAtItsEnd(t *testing.T) {
	sources := sourcesOf([]store.EvidenceRow{{ChunkID: 11, Title: "River Notes"}})
	c := newCiter(sources)
	got, fellBack, ok := placeMarkers("A claim with none.", []int64{11}, c)
	if !ok || !fellBack {
		t.Fatalf("ok=%v fellBack=%v", ok, fellBack)
	}
	if got != "A claim with none [1]." {
		t.Fatalf("got %q", got)
	}
}

// TestAReportMostlyWithoutMarkersIsRejected is the one-retry trigger: if most
// paragraphs needed the fallback, the writer did not follow the contract and the
// caller asks again rather than shipping guessed attribution.
func TestAReportMostlyWithoutMarkersIsRejected(t *testing.T) {
	sources := sourcesOf([]store.EvidenceRow{{ChunkID: 11, Title: "River Notes"}})
	draft := writeDraft{}
	draft.Sections = append(draft.Sections, struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	}{SubQuestionID: "q1", Title: "Argument", Paragraphs: []string{
		"A claim with none.", "Another claim with none.", "And one that does cite [11].",
	}, Evidence: [][]int64{{11}, {11}, {11}}})

	_, err := assemble(store.ResearchJob{Question: "q"}, samplePlan(), draft, sources)
	if !errors.Is(err, ErrNoInlineCitations) {
		t.Fatalf("err = %v, want ErrNoInlineCitations", err)
	}
}

// TestPlaceMarkersPutsTheFallbackInsideTheQuotation covers the shape a real
// paragraph takes: the claim ends inside a closing quote, and a marker outside it
// reads as the quotation being the source rather than the sentence. The fallback
// is used here because the paragraph carried no id of its own.
func TestPlaceMarkersPutsTheFallbackInsideTheQuotation(t *testing.T) {
	c := newCiter(sourcesOf([]store.EvidenceRow{{ChunkID: 11}}))
	got, fellBack, ok := placeMarkers(`He calls it "a structural condition."`, []int64{11}, c)
	if !ok {
		t.Fatal("a paragraph with a resolvable fallback was dropped")
	}
	if !fellBack {
		t.Fatal("the fallback was used but not reported, so the caller cannot count it")
	}
	if got != `He calls it "a structural condition [1]."` {
		t.Fatalf("got %q", got)
	}
}

func TestWriteStoresOneReport(t *testing.T) {
	rows := []store.EvidenceRow{{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."}}
	mem := &reportMem{rows: rows}
	fake := &scriptModel{repeat: `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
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
	if !strings.Contains(rep.Markdown(), "A relation [1].") {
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

// TestParagraphMarkersBecomeFootnoteNumbers covers the plain rewrite: the model
// is given evidence ids and is told to write one after the claim it supports, so
// a paragraph arrives as "…the surplus [3887]" and must leave as "… [1]".
func TestParagraphMarkersBecomeFootnoteNumbers(t *testing.T) {
	cases := []struct{ in, want string }{
		{"The surplus leaves Africa [3887].", "The surplus leaves Africa [1]."},
		{"Two passages agree [3887] and [4094].", "Two passages agree [1] and [2]."},
		// A number that resolves to nothing is removed, not left as a dead link.
		{"A stray marker [9999] here.", "A stray marker  here."},
		{"No markers at all.", "No markers at all."},
	}
	for _, c := range cases {
		// A fresh citer per case, because numbering is per report and dense.
		c2 := newCiter(sourcesOf([]store.EvidenceRow{{ChunkID: 3887}, {ChunkID: 3942}, {ChunkID: 4094}}))
		if got := rewriteIDs(c.in, c2); got != c.want {
			t.Errorf("rewriteIDs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestWriteKeepsTheMarkerAfterItsClaim proves the rewrite reaches the stored
// report: a model that writes an evidence id in the middle of a sentence must
// produce prose whose marker sits exactly there, with the sources numbered in
// reading order rather than evidence-row order.
func TestWriteKeepsTheMarkerAfterItsClaim(t *testing.T) {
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
	// 9002 is cited first, so it is [1], and the marker stays after "rose".
	if got != "The river rose [1] and fell [2]." {
		t.Fatalf("the markers are not in claim order: %q", got)
	}
	if len(rep.Sources) != 2 || rep.Sources[0].ChunkID != 9002 || rep.Sources[1].ChunkID != 9001 {
		t.Fatalf("sources are not in citation order: %+v", rep.Sources)
	}
}

// TestTheWriterBudgetGrowsWithItsPrompt is the third fault in one path.
//
// A flat 8,000 output budget was enough for a single-work harvest. When a job
// read from two works the prompt grew to 63 evidence rows, the model's reasoning
// grew with it, the JSON was cut off at the same ceiling, and all three attempts
// failed with a truncated report — which the parser reports as "unexpected end of
// JSON input" and the UI shows as "the model's reply was cut short".
func TestTheWriterBudgetGrowsWithItsPrompt(t *testing.T) {
	small := writeTokens(2_000)
	large := writeTokens(40_000)

	if large <= small {
		t.Fatalf("a longer prompt got no more room: %d then %d", small, large)
	}
	// Still bounded: a pathological prompt must not ask for an unbounded
	// completion, which is the whole reason the cap exists.
	if got := writeTokens(10_000_000); got != 16_000 {
		t.Fatalf("uncapped: %d", got)
	}
	// The floor is what a small report needs, so a short prompt is not starved.
	if small < 8_000 {
		t.Fatalf("a short prompt was starved: %d", small)
	}
}
