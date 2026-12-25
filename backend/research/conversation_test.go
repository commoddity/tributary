package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

// fakeTurns records what a research step writes into a thread.
type fakeTurns struct {
	conv uuid.UUID
	// attached is false when the job has no thread, so a writer is never called.
	attached bool
	turns    []store.ResearchTurn
	// userText is the question written as the user's turn, empty when none was.
	userText string
	// userWorks are the works recorded on that turn, when it was scoped.
	userWorks []string
	// started is true when the thread was created by the call under test.
	createdConv bool
	// beginCalled records that a streaming chat turn was reserved, which a
	// research thread must not do: the assistant row would stay empty.
	beginCalled bool
}

func (f *fakeTurns) AppendResearchTurn(_ context.Context, turn store.ResearchTurn) (uuid.UUID, error) {
	f.turns = append(f.turns, turn)
	return uuid.New(), nil
}

func (f *fakeTurns) ReplaceResearchReportTurn(_ context.Context, turn store.ResearchTurn, jobID uuid.UUID) (bool, bool, error) {
	for i, existing := range f.turns {
		if existing.Kind != store.MessageKindResearchReport || existing.Payload == nil {
			continue
		}
		payload, ok := existing.Payload.(reportPayload)
		if !ok || payload.JobID != jobID.String() {
			continue
		}
		priorRev, nextRev := payload.Revision, 0
		if nextPayload, ok := turn.Payload.(reportPayload); ok {
			nextRev = nextPayload.Revision
		}
		if priorRev > 0 && nextRev > 0 {
			if nextRev < priorRev {
				return true, false, nil
			}
			if nextRev == priorRev && len(existing.Citations) > len(turn.Citations) {
				return true, false, nil
			}
			f.turns[i] = turn
			return true, true, nil
		}
		if len(existing.Citations) > len(turn.Citations) {
			return true, false, nil
		}
		f.turns[i] = turn
		return true, true, nil
	}
	return false, false, nil
}

func (f *fakeTurns) ResearchJobConversation(context.Context, uuid.UUID) (uuid.UUID, bool) {
	return f.conv, f.attached
}

func (f *fakeTurns) BeginChatTurn(_ context.Context, _ string, convID *uuid.UUID, userText string) (store.ChatTurn, error) {
	f.userText = userText
	f.beginCalled = true
	if convID == nil {
		f.conv = uuid.New()
		f.createdConv = true
	}
	return store.ChatTurn{ConversationID: f.conv}, nil
}

func (f *fakeTurns) StartResearchThread(_ context.Context, _ string, question string) (uuid.UUID, error) {
	f.userText = question
	f.conv = uuid.New()
	f.createdConv = true
	return f.conv, nil
}

func (f *fakeTurns) AppendUserTurn(_ context.Context, _ string, _ uuid.UUID, text string) error {
	f.userText = text
	return nil
}

func (f *fakeTurns) AppendUserTurnWithWorks(_ context.Context, _ string, _ uuid.UUID, text string, works []string) error {
	f.userText = text
	f.userWorks = works
	return nil
}

// TestStartWritesTheQuestionAsAUserTurn is the bug that made a research
// question vanish: the thread was created with an empty user message, so the
// first reload replaced the client's optimistic bubble with nothing.
func TestStartWritesTheQuestionAsAUserTurn(t *testing.T) {
	mem := newMem()
	plan, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	writer := &fakeTurns{}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{texts: []string{string(plan)}},
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	const question = "How does the report connect extraction to the dependent economy?"
	if _, err := svc.Start(context.Background(), "owner", nil, true, question, ""); err != nil {
		t.Fatal(err)
	}
	if writer.userText != question {
		t.Fatalf("user turn = %q, want the question", writer.userText)
	}
	if writer.beginCalled {
		t.Fatal("a research thread reserved a streaming assistant row")
	}
}

// TestStartWritesTheQuestionIntoAnExistingThread covers the second half: a
// question asked in a thread that already exists must be recorded there, or the
// thread shows the plan with no visible question above it.
func TestStartWritesTheQuestionIntoAnExistingThread(t *testing.T) {
	mem := newMem()
	plan, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	existing := uuid.New()
	writer := &fakeTurns{conv: existing, attached: true}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{texts: []string{string(plan)}},
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	if _, err := svc.Start(context.Background(), "owner", &existing, true, "A follow-up?", ""); err != nil {
		t.Fatal(err)
	}
	if writer.userText != "A follow-up?" {
		t.Fatalf("user turn = %q", writer.userText)
	}
	if writer.createdConv {
		t.Fatal("an existing thread was replaced")
	}
}

// TestPlanTurnHidesTheQueries is the readability fix. The queries are model
// instructions; rendering them made the checkpoint read as a technical dump,
// and a reader cannot act on them.
func TestPlanTurnHidesTheQueries(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), Question: "Does the report argue one thing or two?"}
	if err := svc.planTurn(context.Background(), job, samplePlan()); err != nil {
		t.Fatal(err)
	}
	if len(writer.turns) != 1 {
		t.Fatalf("turns = %d", len(writer.turns))
	}
	raw, err := json.Marshal(writer.turns[0].Payload)
	if err != nil {
		t.Fatal(err)
	}
	var payload planPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.SubQuestions) != 3 {
		t.Fatalf("sub-questions = %d", len(payload.SubQuestions))
	}
	if payload.SubQuestions[0].Rationale == "" {
		t.Fatal("the rationale did not reach the reader")
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	subs, ok := fields["sub_questions"].([]any)
	if !ok || len(subs) == 0 {
		t.Fatalf("sub_questions = %v", fields["sub_questions"])
	}
	first, ok := subs[0].(map[string]any)
	if !ok {
		t.Fatalf("sub-question = %v", subs[0])
	}
	if _, leaked := first["queries"]; leaked {
		t.Fatalf("the plan payload leaked search queries: %v", first)
	}
}

// TestPlanTurnCarriesTheQuestion pins the question in the payload.
func TestPlanTurnCarriesTheQuestion(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	const question = "One argument or two mechanisms?"
	job := store.ResearchJob{ID: uuid.New(), Question: question}
	if err := svc.planTurn(context.Background(), job, samplePlan()); err != nil {
		t.Fatal(err)
	}
	if writer.turns[0].Payload.(planPayload).Question != question {
		t.Fatalf("payload question = %q", writer.turns[0].Payload.(planPayload).Question)
	}
}

func TestPlanTurnCarriesTheScope(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	job := store.ResearchJob{
		ID: uuid.New(), Question: "q",
		Scope: store.JobScope{
			IncludeJournalism: false, Kinds: []string{"book"},
			PublishedAfter: &after, RangeStated: true,
		},
	}
	if err := svc.planTurn(context.Background(), job, samplePlan()); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(writer.turns[0].Payload)
	if err != nil {
		t.Fatal(err)
	}
	var payload planPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Scope.IncludeJournalism {
		t.Fatal("the plan turn reports news as included")
	}
	if len(payload.Scope.Kinds) != 1 || payload.Scope.Kinds[0] != "book" {
		t.Fatalf("scope kinds = %v", payload.Scope.Kinds)
	}
	if payload.Scope.PublishedAfter == nil || !payload.Scope.PublishedAfter.Equal(after) {
		t.Fatalf("scope lower bound = %v", payload.Scope.PublishedAfter)
	}
	if !payload.Scope.RangeStated {
		t.Fatal("the plan turn lost the stated range")
	}
}

// failingCreate refuses CreateResearchJob, the way the daily limit does.
type failingCreate struct {
	*memStore
	err error
}

func (f *failingCreate) Create(context.Context, string, string, string, uuid.UUID, []string, float64, time.Time) (store.ResearchJob, error) {
	return store.ResearchJob{}, f.err
}

func (f *failingCreate) SetScope(context.Context, uuid.UUID, store.JobScope) error {
	return f.err
}

func TestARefusedStartCreatesNoThread(t *testing.T) {
	mem := newMem()
	writer := &fakeTurns{}
	eng := engine(mem, nil)
	eng.Backend = &failingCreate{memStore: mem, err: &store.ErrLimitReached{Limit: "daily"}}
	svc := &Service{
		Engine:        eng,
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	_, err := svc.Start(context.Background(), "owner", nil, true, "A question", "")
	if err == nil {
		t.Fatal("a refused start reported success")
	}
	if writer.createdConv || writer.userText != "" {
		t.Fatalf("a refused start wrote a thread: created=%v userText=%q", writer.createdConv, writer.userText)
	}
}

// worksStore resolves one title, so a work the corpus lacks is still listed and
// marked as outside the library.
type worksStore struct{ evidenceMem }

func (w *worksStore) ResolveDocumentTitles(_ context.Context, titles []string) (map[string]store.DocumentTitle, error) {
	out := map[string]store.DocumentTitle{}
	for _, title := range titles {
		if title == "A Study of Uneven Growth" {
			out[title] = store.DocumentTitle{
				ID: 781, Title: title, Author: []string{"A. Writer"}, Year: 1972,
			}
		}
	}
	return out, nil
}

func TestPlanWorksComeFromTheCorpusNotTheModel(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Conversations: writer,
		Harvest:       HarvestDeps{Store: &worksStore{}},
	}
	plan := Plan{
		Version: "v1", Method: "literature-review",
		SubQuestions: samplePlan().SubQuestions,
		Concepts: []Concept{
			{ID: "c1", Term: "A Study of Uneven Growth", Kind: "work"},
			{ID: "c2", Term: "A. Writer", Kind: "actor"},
			{ID: "c3", Term: "underdevelopment", Kind: "concept"},
			{ID: "c4", Term: "A Book We Do Not Hold", Kind: "work"},
		},
	}
	if err := svc.planTurn(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, plan); err != nil {
		t.Fatal(err)
	}
	payload := writer.turns[0].Payload.(planPayload)
	if len(payload.Works) != 2 {
		t.Fatalf("works = %+v", payload.Works)
	}
	for _, work := range payload.Works {
		if work.Title == "A. Writer" {
			t.Fatalf("an author is listed as a work: %+v", payload.Works)
		}
	}
	first := payload.Works[0]
	if first.Title != "A Study of Uneven Growth" || !first.InCorpus {
		t.Fatalf("first work = %+v", first)
	}
	if first.Year != 1972 || first.Author != "A. Writer" {
		t.Fatalf("first work metadata = %+v", first)
	}
	last := payload.Works[1]
	if last.Title != "A Book We Do Not Hold" || last.InCorpus {
		t.Fatalf("unresolved work = %+v", last)
	}
	for _, work := range payload.Works {
		if work.Title == "underdevelopment" {
			t.Fatal("a concept was listed as a source")
		}
	}
}

func TestShiftReportFootnotesRenumbersTheProse(t *testing.T) {
	payload := reportPayload{
		Summary: "It narrowed [1].",
		Sections: []reportSectionPayload{{
			Title: "Early",
			Blocks: []reportBlockPayload{
				{Text: "The first claim [1]. The second claim [2].", Footnotes: []int{1, 2}},
			},
		}},
		Synthesis:      []reportBlockPayload{{Text: "Both hold [2].", Footnotes: []int{2}}},
		Contradictions: []reportContradiction{{ClaimA: "Up.", EvidenceA: 1, ClaimB: "Down.", EvidenceB: 2}},
		Glossary:       []report.GlossaryEntry{{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."}},
	}
	shifted := shiftReportFootnotes(payload, 5)
	block := shifted.Sections[0].Blocks[0]
	if block.Text != "The first claim [6]. The second claim [7]." {
		t.Fatalf("prose was not shifted: %q", block.Text)
	}
	if block.Footnotes[0] != 6 || block.Footnotes[1] != 7 {
		t.Fatalf("manifest = %+v", block.Footnotes)
	}
	if shifted.Summary != "It narrowed [6]." {
		t.Fatalf("summary = %q", shifted.Summary)
	}
	if len(shifted.Glossary) != 1 || shifted.Glossary[0].Term != "FRELIMO" {
		t.Fatalf("glossary was dropped when footnotes shifted: %+v", shifted.Glossary)
	}
	if shifted.Synthesis[0].Text != "Both hold [7]." {
		t.Fatalf("synthesis = %q", shifted.Synthesis[0].Text)
	}
	if shifted.Contradictions[0].EvidenceA != 6 || shifted.Contradictions[0].EvidenceB != 7 {
		t.Fatalf("contradictions = %+v", shifted.Contradictions[0])
	}
	if payload.Sections[0].Blocks[0].Text != "The first claim [1]. The second claim [2]." {
		t.Fatalf("the stored payload was mutated: %q", payload.Sections[0].Blocks[0].Text)
	}
}

// TestReportContentKeepsMarkersWhereTheyWere covers the chat body: it is the only
// thing the report card actually renders, so a clustered body is what a reader
// sees no matter what the payload holds.
func TestReportContentKeepsMarkersWhereTheyWere(t *testing.T) {
	payload := reportPayload{
		Summary: "It narrowed [1].",
		Sections: []reportSectionPayload{{
			Title:  "Early",
			Blocks: []reportBlockPayload{{Text: "The first claim [1]. The second claim [2].", Footnotes: []int{1, 2}}},
		}},
		Synthesis: []reportBlockPayload{{Text: "Both hold [1] [2].", Footnotes: []int{1, 2}}},
	}
	body := reportContent(payload)
	if !strings.Contains(body, "The first claim [1]. The second claim [2].") {
		t.Fatalf("the markers moved:\n%s", body)
	}
	if strings.Contains(body, "claim [2]. [1]") {
		t.Fatalf("a cluster was appended after the paragraph:\n%s", body)
	}
	if !strings.Contains(body, "## Synthesis") || !strings.Contains(body, "Both hold [1] [2].") {
		t.Fatalf("the synthesis is missing from the body:\n%s", body)
	}
}

func TestReportContentLeavesTheContinuationToTheCard(t *testing.T) {
	payload := reportPayload{
		Continues: "This report continues an earlier one on: What happened to civil liberties?",
		Summary:   "It narrowed [1].",
	}
	body := reportContent(payload)
	if strings.Contains(body, "continues an earlier one") {
		t.Fatalf("the continuation sentence is in the body the card also draws:\n%s", body)
	}
	if !strings.Contains(body, "It narrowed [1].") {
		t.Fatalf("the summary was dropped with it:\n%s", body)
	}
}

func TestASectionKnowsWhatItStandsFor(t *testing.T) {
	cases := []struct {
		name     string
		section  draftSection
		identity string
		kind     string
	}{
		{
			name:     "a declared work",
			section:  draftSection{Work: "A Study of Uneven Growth", SubQuestionID: "q1"},
			identity: "A Study of Uneven Growth",
			kind:     sectionKindWork,
		},
		{
			name:     "a declared period",
			section:  draftSection{Period: "after independence", SubQuestionID: "q2"},
			identity: "after independence",
			kind:     sectionKindPeriod,
		},
		{
			name:     "a plain survey section",
			section:  draftSection{SubQuestionID: "q3"},
			identity: "q3",
			kind:     sectionKindSubQuestion,
		},
		{
			name:     "a section that declares nothing",
			section:  draftSection{},
			identity: "",
			kind:     sectionKindSubQuestion,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := sectionIdentity(tt.section); got != tt.identity {
				t.Fatalf("identity = %q, want %q", got, tt.identity)
			}
			if got := sectionKind(tt.section); got != tt.kind {
				t.Fatalf("kind = %q, want %q", got, tt.kind)
			}
		})
	}
}

func TestTheSectionPayloadKeepsItsIdentity(t *testing.T) {
	payload := reportPayload{
		Method: methodCompareSources,
		Sections: []reportSectionPayload{
			{Identity: "A Study of Uneven Growth", Kind: sectionKindWork, Title: "What it argues"},
			{Identity: "after independence", Kind: sectionKindPeriod, Title: "What changed"},
			{Identity: "q1", Kind: sectionKindSubQuestion, Title: "The survey line"},
		},
	}
	shifted := shiftReportFootnotes(payload, 5)
	for i, section := range shifted.Sections {
		if section.Identity != payload.Sections[i].Identity {
			t.Fatalf("section %d lost its identity: %q", i, section.Identity)
		}
		if section.Kind != payload.Sections[i].Kind {
			t.Fatalf("section %d lost its kind: %q", i, section.Kind)
		}
	}
	if shifted.Method != methodCompareSources {
		t.Fatalf("the payload lost its method: %q", shifted.Method)
	}
}

func TestTheReportTurnNamesWhatEachSectionIs(t *testing.T) {
	for _, tt := range []struct {
		name     string
		section  report.Section
		identity string
		kind     string
	}{
		{
			name:     "a comparison's work",
			section:  report.Section{ID: "A Study of Uneven Growth", Kind: sectionKindWork, Title: "Its position"},
			identity: "A Study of Uneven Growth",
			kind:     sectionKindWork,
		},
		{
			name:     "a timeline's period",
			section:  report.Section{ID: "after independence", Kind: sectionKindPeriod, Title: "What changed"},
			identity: "after independence",
			kind:     sectionKindPeriod,
		},
		{
			name:     "a survey's sub-question",
			section:  report.Section{ID: "q1", Kind: sectionKindSubQuestion, Title: "The first use"},
			identity: "q1",
			kind:     sectionKindSubQuestion,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			writer := &fakeTurns{conv: uuid.New(), attached: true}
			svc := &Service{Conversations: writer}
			rep := report.Report{Summary: "It narrowed.", Sections: []report.Section{tt.section}}
			if err := svc.reportTurn(context.Background(), store.ResearchJob{ID: uuid.New()}, rep); err != nil {
				t.Fatal(err)
			}
			if len(writer.turns) != 1 {
				t.Fatalf("turns = %d, want 1", len(writer.turns))
			}
			payload := writer.turns[0].Payload.(reportPayload)
			if len(payload.Sections) != 1 {
				t.Fatalf("payload sections = %d", len(payload.Sections))
			}
			if got := payload.Sections[0].Identity; got != tt.identity {
				t.Fatalf("identity = %q, want %q: a view cannot group a section without it", got, tt.identity)
			}
			if got := payload.Sections[0].Kind; got != tt.kind {
				t.Fatalf("kind = %q, want %q: a view cannot tell what a section is without it", got, tt.kind)
			}
		})
	}
}

func TestReportCitationCarriesTheDocumentID(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	rep := report.Report{
		Summary: "It narrowed [1].",
		Sources: []report.Source{{
			ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "It named a relation.",
		}},
	}
	if err := svc.reportTurn(context.Background(), store.ResearchJob{ID: uuid.New()}, rep); err != nil {
		t.Fatal(err)
	}
	if len(writer.turns) != 1 || len(writer.turns[0].Citations) != 1 {
		t.Fatalf("turns = %+v", writer.turns)
	}
	if got := writer.turns[0].Citations[0].DocumentID; got != 42 {
		t.Fatalf("document_id = %d, want 42: a citation without it cannot open the reader", got)
	}
}

func TestReportCitationCarriesClaimAndAttribution(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	rep := report.Report{
		Summary: "It narrowed [1].",
		Sources: []report.Source{{
			ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "It named a relation.",
			Claim:             "The state is the product of society.",
			ReproducedWork:    "Harbor Notes",
			ReproducedAuthors: []string{"A. Writer"},
		}},
	}
	if err := svc.reportTurn(context.Background(), store.ResearchJob{ID: uuid.New()}, rep); err != nil {
		t.Fatal(err)
	}
	if len(writer.turns) != 1 || len(writer.turns[0].Citations) != 1 {
		t.Fatalf("turns = %+v", writer.turns)
	}
	c := writer.turns[0].Citations[0]
	if c.Claim != "The state is the product of society." {
		t.Fatalf("claim = %q, want the source claim", c.Claim)
	}
	if c.ReproducedWork != "Harbor Notes" || len(c.ReproducedAuthors) != 1 || c.ReproducedAuthors[0] != "A. Writer" {
		t.Fatalf("attribution = %q %v", c.ReproducedWork, c.ReproducedAuthors)
	}
}

func TestPlanWorksCarryTheirOrigin(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Conversations: writer,
		Harvest:       HarvestDeps{Store: &worksStore{}},
	}
	plan := Plan{
		Version: "v1", Method: "literature-review",
		SubQuestions: samplePlan().SubQuestions,
		Concepts: []Concept{
			{ID: "c1", Term: "A Study of Uneven Growth", Kind: "work"},
			{ID: "c2", Term: "Collected Essays", Kind: "work", AddedByReader: true},
		},
	}
	if err := svc.planTurn(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, plan); err != nil {
		t.Fatal(err)
	}
	works := writer.turns[0].Payload.(planPayload).Works
	if len(works) != 2 {
		t.Fatalf("works = %+v", works)
	}
	if works[0].AddedByReader {
		t.Fatalf("a planner-chosen work is marked as reader-added: %+v", works[0])
	}
	if !works[1].AddedByReader {
		t.Fatalf("a reader-added work lost its origin: %+v", works[1])
	}
}

func TestAFailedJobRecordsThatItStoppedAndWhy(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Engine: &Engine{}, Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), Method: "literature-review"}

	svc.noteFailure(context.Background(), job,
		"research: report json: unexpected end of JSON input")

	if len(writer.turns) != 1 {
		t.Fatalf("wrote %d turns, want 1", len(writer.turns))
	}
	turn := writer.turns[0]
	if turn.Kind != store.MessageKindResearchProgress {
		t.Fatalf("kind = %q, want a progress turn", turn.Kind)
	}
	if strings.Contains(turn.Content, "research:") {
		t.Fatalf("the engine's wording reached the thread: %q", turn.Content)
	}
	if !strings.HasSuffix(turn.Content, ".") {
		t.Fatalf("not a sentence: %q", turn.Content)
	}

	raw, err := json.Marshal(turn.Payload)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		JobID  string `json:"job_id"`
		Failed bool   `json:"failed"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.JobID != job.ID.String() {
		t.Fatalf("job id = %q, want %q", payload.JobID, job.ID.String())
	}
	if !payload.Failed {
		t.Fatal("the turn does not mark the job as failed, so the card cannot know")
	}
}

// TestAJobWithNoThreadRecordsNothing covers the API-only job: it has no thread to
// write to, and a writer that invented one would leave an empty conversation.
func TestAJobWithNoThreadRecordsNothing(t *testing.T) {
	writer := &fakeTurns{attached: false}
	svc := &Service{Engine: &Engine{}, Conversations: writer}

	svc.noteFailure(context.Background(), store.ResearchJob{ID: uuid.New()}, "boom")

	if len(writer.turns) != 0 {
		t.Fatalf("wrote %d turns for a job with no thread", len(writer.turns))
	}
}

func TestAStoppedJobRecordsWhatWasKeptAndHowToResume(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	harvests := newEvidenceMem()
	harvests.finished = map[string]string{"q1": "First question", "q2": "Second question"}
	svc := &Service{
		Engine:        &Engine{},
		Conversations: writer,
		Harvest:       HarvestDeps{Store: harvests},
	}
	plan := `{"version":"1","method":"literature-review","sub_questions":[{"id":"q1","text":"First question"},{"id":"q2","text":"Second question"},{"id":"q3","text":"Third question"}]}`
	job := store.ResearchJob{ID: uuid.New(), Method: "literature-review", State: string(AwaitingReview), Plan: []byte(plan), Evidence: 7, ReviewRounds: 1}

	svc.stopTurn(context.Background(), job)

	if len(writer.turns) != 1 {
		t.Fatalf("wrote %d turns, want 1", len(writer.turns))
	}
	turn := writer.turns[0]
	if turn.Kind != store.MessageKindResearchProgress {
		t.Fatalf("kind = %q, want a progress turn", turn.Kind)
	}
	for _, want := range []string{"Research stopped", "2 of 3", "7 passages", "1 review round"} {
		if !strings.Contains(turn.Content, want) {
			t.Fatalf("stop sentence %q lacks %q", turn.Content, want)
		}
	}
	raw, err := json.Marshal(turn.Payload)
	if err != nil {
		t.Fatal(err)
	}
	var payload progressPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Stopped || payload.Reading != 2 || payload.Evidence != 7 || payload.SubQuestions != 3 {
		t.Fatalf("stop payload = %+v", payload)
	}
}

func TestResumedHarvestSkipsUnchangedSubQuestions(t *testing.T) {
	mem := newEvidenceMem()
	mem.finished = map[string]string{"q1": "First question"}
	plan := Plan{Version: "1", Method: "literature-review", SubQuestions: []SubQuestion{
		{ID: "q1", Text: "First question", Queries: []string{"a"}},
		{ID: "q2", Text: "Second question", Queries: []string{"b"}},
	}}
	retriever := &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}
	fake := &scriptModel{texts: []string{"[]"}}
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, plan, HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mem.finished["q2"] != "Second question" {
		t.Fatalf("q2 signature = %q, want its text recorded", mem.finished["q2"])
	}
	if mem.finished["q1"] != "First question" {
		t.Fatalf("q1 was harvested again: signature = %q", mem.finished["q1"])
	}
}

func TestEditedSubQuestionIsHarvestedAgainOnResume(t *testing.T) {
	mem := newEvidenceMem()
	mem.finished = map[string]string{"q1": "The old wording"}
	plan := Plan{Version: "1", Method: "literature-review", SubQuestions: []SubQuestion{
		{ID: "q1", Text: "The new wording", Queries: []string{"a"}},
	}}
	retriever := &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}
	fake := &scriptModel{texts: []string{"[]"}}
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, plan, HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mem.finished["q1"] != "The new wording" {
		t.Fatalf("signature = %q, want the edited text", mem.finished["q1"])
	}
}
