package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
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
	// A research thread has no streaming answer, so reserving an assistant row
	// leaves a blank bubble between the question and the plan.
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
	// The query strings exist in the plan; they must not be in the payload.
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
//
// The card no longer repeats it — the plan sits directly under the reader's own
// message, so restating it made the plan look like a second question. The payload
// still carries it because a consumer that renders the turn without the thread
// (an export, a CLI) has nothing else to name what the plan is for.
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

// failingCreate refuses CreateResearchJob, the way the daily limit does.
type failingCreate struct {
	*memStore
	err error
}

func (f *failingCreate) Create(context.Context, string, string, string, uuid.UUID, []string, float64, time.Time) (store.ResearchJob, error) {
	return store.ResearchJob{}, f.err
}

// TestARefusedStartCreatesNoThread is the bug a reader hit as "my question
// vanished and nothing happened".
//
// Start created the conversation and wrote the question before the job, so a
// daily-limit refusal left a thread holding the question with no job behind it.
// A refresh then showed the question and no answer, forever, with no error
// anywhere. A refusal must write nothing at all.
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

// TestPlanWorksComeFromTheCorpusNotTheModel is the difference between a citation
// and a guess: the plan names a work, and the year and author are read from the
// document row. A year the model invented is not evidence of anything.
//
// An `actor` is not a work and must not appear as one. Listing the author beside
// the book put the author under "not in this library", which read as though
// the author of the book were incidental to a question about that book.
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
	// Two works, not three: the actor is a person, not a text the corpus holds.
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
	// The year and author are the corpus record.
	if first.Year != 1972 || first.Author != "A. Writer" {
		t.Fatalf("first work metadata = %+v", first)
	}
	last := payload.Works[1]
	if last.Title != "A Book We Do Not Hold" || last.InCorpus {
		t.Fatalf("unresolved work = %+v", last)
	}
	// An idea is never a work.
	for _, work := range payload.Works {
		if work.Title == "underdevelopment" {
			t.Fatal("a concept was listed as a source")
		}
	}
}

// TestShiftReportFootnotesRenumbersTheProse is the bug that would have shipped
// the moment markers moved into the text.
//
// shiftReportFootnotes claimed in a comment that it shifted the prose and only
// shifted the manifest arrays. That was invisible while the renderers appended
// the numbers at render time; once the report carries its markers inline, a
// shifted list with unshifted prose points every chip at the wrong passage.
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
	if shifted.Synthesis[0].Text != "Both hold [7]." {
		t.Fatalf("synthesis = %q", shifted.Synthesis[0].Text)
	}
	if shifted.Contradictions[0].EvidenceA != 6 || shifted.Contradictions[0].EvidenceB != 7 {
		t.Fatalf("contradictions = %+v", shifted.Contradictions[0])
	}
	// The stored report must not be renumbered as a side effect, or the export
	// would inherit the thread's offsets.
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
	// The synthesis was dropped from the body entirely, so the visible answer
	// ended at the last section.
	if !strings.Contains(body, "## Synthesis") || !strings.Contains(body, "Both hold [1] [2].") {
		t.Fatalf("the synthesis is missing from the body:\n%s", body)
	}
}

// TestReportCitationCarriesTheDocumentID is why "Show in context" did nothing on
// a report citation.
//
// The reader panel is opened from `/read/<document_id>`, and a citation without
// one resolves to no href at all, so the button emitted an event and the click
// was swallowed. Chat citations carried the id; report citations never did,
// because report.Source had no field for it.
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

// TestPlanWorksCarryTheirOrigin pins the field the checkpoint needs to know which
// works a reader may take back.
//
// Whether a work is removable is a property of the plan, not of the page. Holding
// it in component state meant it survived until the next reload and then vanished,
// so every work looked planner-chosen and a reader who had added one saw it
// described as "from the plan" — accurate about the stored plan and wrong about
// how it got there.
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

// TestAFailedJobRecordsThatItStoppedAndWhy is the fix for the reported bug: the
// newest job showed only its plan, and Start said "the job is not in a state that
// allows this". The job had failed after approval and the thread carried no record
// of it, so a reload could not tell a dead job from a running one.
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
	// The sentence is prose, not the engine's text.
	if strings.Contains(turn.Content, "research:") {
		t.Fatalf("the engine's wording reached the thread: %q", turn.Content)
	}
	if !strings.HasSuffix(turn.Content, ".") {
		t.Fatalf("not a sentence: %q", turn.Content)
	}

	// The payload is what lets a reloaded page tell this job is over; without the
	// flag the plan card offers Start and the click is refused.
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
