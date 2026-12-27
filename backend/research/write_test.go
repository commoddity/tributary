package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/skills"
)

func TestAssembleDropsUncitedClaimsAndUnpairedContradictions(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "It fell."},
	}
	sources := sourcesOf(rows)
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Sections = append(draft.Sections, draftSection{SubQuestionID: "q1", Title: "Early use", Paragraphs: []string{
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
	if len(rep.Sources) != 2 || rep.Sources[0].ChunkID != 11 || rep.Sources[1].ChunkID != 12 {
		t.Fatalf("sources %+v", rep.Sources)
	}
}

func TestSourcesOfMergesDistinctQuotesFromTheSameChunk(t *testing.T) {
	sources := sourcesOf([]store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", Quote: "The river rises in spring."},
		{ChunkID: 11, Title: "River Notes", Quote: "The river falls in autumn."},
	})
	got := sources[11].Quote
	if !strings.Contains(got, "rises in spring") || !strings.Contains(got, "falls in autumn") {
		t.Fatalf("merged quote = %q, want both kept spans", got)
	}
}

func TestWriteQuotesThePassageTheWriterRead(t *testing.T) {
	passage := "The river rises in spring. A later sentence records that the river falls in autumn."
	fake := &scriptModel{repeat: `{"summary":"The river changes [11].","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["The river falls in autumn [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "River Notes", SourceName: "Example Gazette", Quote: "The river rises in spring."},
	}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: mem,
		PassageText: func(context.Context, int64) (string, bool) { return passage, true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(rep.Sources) != 1 {
		t.Fatalf("sources %+v", rep.Sources)
	}
	if rep.Sources[0].Quote != passage {
		t.Fatalf("citation quote = %q, want the passage the writer read", rep.Sources[0].Quote)
	}
	if !strings.Contains(rep.Sources[0].Quote, "falls in autumn") {
		t.Fatal("the citation quote omitted a sentence the writer read")
	}
}

func TestDuplicatePassagesShareOneFootnoteAndSameWorkContradictionsDropped(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 21, DocumentID: 5, Title: "A Work", Authors: []string{"A. Author"}, Quote: "The same sentence."},
		{ChunkID: 22, DocumentID: 6, Title: "A Work", Authors: []string{"A. Author"}, Quote: "The same sentence."},
		{ChunkID: 23, DocumentID: 7, Title: "Other Work", Authors: []string{"B. Author"}, Quote: "A different sentence."},
		{ChunkID: 24, DocumentID: 5, Title: "A Work", Authors: []string{"A. Author"}, Quote: "Another passage from the same work."},
	}
	sources := sourcesOf(rows)
	draft := writeDraft{Summary: "It narrowed [21][22]."}
	draft.Sections = append(draft.Sections, draftSection{
		SubQuestionID: "q1", Title: "Argument",
		Paragraphs: []string{"A claim citing the republished passage [22]."},
	})
	mk := func(a, b string, ea, eb []int64) struct {
		ClaimA    string  `json:"claim_a"`
		EvidenceA []int64 `json:"evidence_a"`
		ClaimB    string  `json:"claim_b"`
		EvidenceB []int64 `json:"evidence_b"`
		Note      string  `json:"note"`
	} {
		return struct {
			ClaimA    string  `json:"claim_a"`
			EvidenceA []int64 `json:"evidence_a"`
			ClaimB    string  `json:"claim_b"`
			EvidenceB []int64 `json:"evidence_b"`
			Note      string  `json:"note"`
		}{ClaimA: a, EvidenceA: ea, ClaimB: b, EvidenceB: eb}
	}
	draft.Contradictions = append(draft.Contradictions,
		mk("One reading.", "The other reading.", []int64{21}, []int64{22}),
		mk("One reading.", "The other reading.", []int64{21}, []int64{24}),
		mk("One reading.", "The other reading.", []int64{21}, []int64{23}),
	)
	rep, err := assemble(store.ResearchJob{Question: "q"}, samplePlan(), draft, sources)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sources) != 2 {
		t.Fatalf("sources = %d, want 2 (the republished passage shares one number and the dropped contradiction's passages are never numbered): %+v", len(rep.Sources), rep.Sources)
	}
	if rep.Summary != "It narrowed [1]." {
		t.Fatalf("summary = %q, want the duplicate markers collapsed to one number", rep.Summary)
	}
	if rep.Sections[0].Blocks[0].Text != "A claim citing the republished passage [1]." {
		t.Fatalf("block = %q", rep.Sections[0].Blocks[0].Text)
	}
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions = %+v, want only the one between different works", rep.Contradictions)
	}
	if rep.Contradictions[0].EvidenceA != 1 || rep.Contradictions[0].EvidenceB != 2 {
		t.Fatalf("contradiction refs = %+v", rep.Contradictions[0])
	}
}

func TestNumberingFollowsTheReaderNotTheEvidenceTable(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 400, Title: "Front matter"},
		{ChunkID: 401, Title: "Chapter one"},
		{ChunkID: 402, Title: "Chapter two"},
	}
	sources := sourcesOf(rows)
	draft := writeDraft{}
	draft.Sections = append(draft.Sections, draftSection{SubQuestionID: "q1", Title: "Argument", Paragraphs: []string{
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
	draft.Sections = append(draft.Sections, draftSection{SubQuestionID: "q1", Title: "Argument", Paragraphs: []string{
		"A claim with none.", "Another claim with none.", "And one that does cite [11].",
	}, Evidence: [][]int64{{11}, {11}, {11}}})

	_, err := assemble(store.ResearchJob{Question: "q"}, samplePlan(), draft, sources)
	if !errors.Is(err, ErrNoInlineCitations) {
		t.Fatalf("err = %v, want ErrNoInlineCitations", err)
	}
}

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
		Method: func(string) skills.Sections {
			return skills.Sections{Write: "Read the section.", Glossary: map[string]string{"value": "a relation"}}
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
	draft, err := Review(context.Background(), store.ResearchJob{Question: "q"}, Plan{}, report.Report{Question: "q"}, WriteDeps{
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

func (m *reportMem) SetReportOpenQuestions(_ context.Context, _ uuid.UUID, edited, dismissed []byte) error {
	_ = json.Unmarshal(edited, &m.last.OpenQuestionsEdited)
	_ = json.Unmarshal(dismissed, &m.last.OpenQuestionsDismissed)
	return nil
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
	if _, err := Review(context.Background(), store.ResearchJob{Question: "q"}, Plan{}, report.Report{Question: "q"}, WriteDeps{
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
		{"A stray marker [9999] here.", "A stray marker  here."},
		{"No markers at all.", "No markers at all."},
	}
	for _, c := range cases {
		c2 := newCiter(sourcesOf([]store.EvidenceRow{{ChunkID: 3887}, {ChunkID: 3942}, {ChunkID: 4094}}))
		if got := rewriteIDs(c.in, c2); got != c.want {
			t.Errorf("rewriteIDs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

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
	if got != "The river rose [1] and fell [2]." {
		t.Fatalf("the markers are not in claim order: %q", got)
	}
	if len(rep.Sources) != 2 || rep.Sources[0].ChunkID != 9002 || rep.Sources[1].ChunkID != 9001 {
		t.Fatalf("sources are not in citation order: %+v", rep.Sources)
	}
}

func TestALengthStopAtTheCeilingRetriesWithLowReasoningEffort(t *testing.T) {
	fake := &lengthModel{}
	deps := WriteDeps{Model: fake, Loader: prompts.Loader{}, Store: &bigEvidenceStore{}}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q"}
	_, _ = Write(context.Background(), job, samplePlan(), 1, deps)
	if fake.calls != 2 {
		t.Fatalf("calls = %d, want 2: a length stop at the ceiling is retried at a lower reasoning effort", fake.calls)
	}
	if fake.reasoning[1] != model.ReasoningEffortLow {
		t.Fatalf("retry reasoning effort = %q, want %q", fake.reasoning[1], model.ReasoningEffortLow)
	}
}

func TestARewriteRevisionWritesAtLowReasoningEffort(t *testing.T) {
	fake := &scriptModel{repeat: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	deps := WriteDeps{
		Model:  fake,
		Loader: prompts.Loader{},
		Store:  &reportMem{rows: []store.EvidenceRow{{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."}}},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q"}
	if _, err := Write(context.Background(), job, samplePlan(), 2, deps); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("rewrite reasoning effort = %q, want %q: a high-effort pass can spend the whole output budget thinking",
			fake.lastReasoning, model.ReasoningEffortLow)
	}
}

func TestARewriteRevisionSkipsGroundingRepair(t *testing.T) {
	bad := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1945 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	model := &scriptModel{repeat: bad}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate."},
	}}
	_, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 2, WriteDeps{
		Model: model, Loader: prompts.Loader{}, Store: mem,
		DraftNotes:  []string{"The evidence does not support this claim: a 1945 rate."},
		PassageText: func(context.Context, int64) (string, bool) { return "The Act of 1934 raised the rate.", true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if model.calls != 1 {
		t.Fatalf("calls = %d, want 1: a rewrite revision is already guided by review notes and must not pay for a grounding repair", model.calls)
	}
}

func TestADraftRepairRunsAtLowReasoningEffort(t *testing.T) {
	bad := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1945 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	good := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1934 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	fake := &effortRecordingModel{texts: []string{bad, good}}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate."},
	}}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: mem,
		PassageText: func(context.Context, int64) (string, bool) { return "The Act of 1934 raised the rate.", true },
	}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(fake.efforts) != 2 {
		t.Fatalf("calls = %d, want a draft and one grounding repair", len(fake.efforts))
	}
	if fake.efforts[1] != model.ReasoningEffortLow {
		t.Fatalf("repair reasoning effort = %q, want %q", fake.efforts[1], model.ReasoningEffortLow)
	}
}

type effortRecordingModel struct {
	texts   []string
	efforts []model.ReasoningEffort
}

func (m *effortRecordingModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.efforts = append(m.efforts, req.ReasoningEffort)
	text := ""
	if len(m.efforts) <= len(m.texts) {
		text = m.texts[len(m.efforts)-1]
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func (m *effortRecordingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

type bigEvidenceStore struct{ reviewStore }

func (bigEvidenceStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	rows := make([]store.EvidenceRow, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, store.EvidenceRow{
			ChunkID: int64(100 + i), DocumentID: 42, Title: "River Notes", SourceName: "Example",
			Quote: strings.Repeat("a passage of evidence about the river. ", 60), Kind: "article",
		})
	}
	return rows, nil
}

type lengthModel struct {
	calls     int
	reasoning []model.ReasoningEffort
}

func (m *lengthModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.calls++
	m.reasoning = append(m.reasoning, req.ReasoningEffort)
	return model.GenerateResponse{Text: "", FinishReason: "length"}, nil
}

func (m *lengthModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestTheWriterBudgetGrowsWithItsPrompt is the third fault in one path.
func TestTheWriterBudgetGrowsWithItsPrompt(t *testing.T) {
	small := writeTokens(2_000)
	large := writeTokens(40_000)

	if large <= small {
		t.Fatalf("a longer prompt got no more room: %d then %d", small, large)
	}
	if got := writeTokens(10_000_000); got != 32_000 {
		t.Fatalf("uncapped: %d", got)
	}
	if small < 8_000 {
		t.Fatalf("a short prompt was starved: %d", small)
	}
}

func TestContradictionKeepsEveryEvidenceIDOnEachSide(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 101, DocumentID: 1, Title: "First Work", Quote: "The proletariat leads."},
		{ChunkID: 102, DocumentID: 1, Title: "First Work", Quote: "The peasantry is dispersed."},
		{ChunkID: 201, DocumentID: 2, Title: "Second Work", Quote: "The peasantry leads."},
		{ChunkID: 202, DocumentID: 2, Title: "Second Work", Quote: "The workers are scarce."},
	}
	draft, err := parseDraft(`{
  "summary": "One claim [101] against another [201].",
  "sections": [{"sub_question_id":"q1","title":"Argument","paragraphs":["They disagree [101]. [201]."],"evidence":[[101],[201]]}],
  "synthesis": null,
  "contradictions": [{
    "claim_a": "The proletariat leads and the peasantry is dispersed.", "evidence_a": [101, 102],
    "claim_b": "The peasantry leads and the workers are scarce.", "evidence_b": [201, 202],
    "note": "Two works disagree."
  }],
  "open_questions": []
}`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "compare-sources"}, samplePlan(), draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions = %+v, want one", rep.Contradictions)
	}
	c := rep.Contradictions[0]
	gotA := c.EvidenceNumbersA()
	gotB := c.EvidenceNumbersB()
	if len(gotA) != 2 || len(gotB) != 2 {
		t.Fatalf("side evidence numbers = %v / %v, want two each: %+v", gotA, gotB, c)
	}
	if c.EvidenceA != gotA[0] || len(c.ExtraA) != 1 || c.ExtraA[0] != gotA[1] {
		t.Fatalf("A side primary/extra = %d / %v, want %d / [%d]", c.EvidenceA, c.ExtraA, gotA[0], gotA[1])
	}
	if c.EvidenceB != gotB[0] || len(c.ExtraB) != 1 || c.ExtraB[0] != gotB[1] {
		t.Fatalf("B side primary/extra = %d / %v, want %d / [%d]", c.EvidenceB, c.ExtraB, gotB[0], gotB[1])
	}
	md := rep.Markdown()
	for _, want := range []string{
		fmt.Sprintf("[%d][%d]", gotA[0], gotA[1]),
		fmt.Sprintf("[%d][%d]", gotB[0], gotB[1]),
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("the Markdown dropped %q:\n%s", want, md)
		}
	}
}
