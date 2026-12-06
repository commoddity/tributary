package research

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/store"
)

// fakeTurns records what a research step writes into a thread.
type fakeTurns struct {
	conv uuid.UUID
	// attached is false when the job has no thread, so a writer is never called.
	attached bool
	turns    []store.ResearchTurn
	// userText is the question written as the user's turn, empty when none was.
	userText string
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
	const question = "How does Rodney connect extraction to the dependent economy?"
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
	job := store.ResearchJob{ID: uuid.New(), Question: "Does Rodney argue one thing or two?"}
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

// TestPlanTurnCarriesTheQuestion pins the question in the payload. The card
// repeats it, so a reader scrolling back to the plan does not have to hunt for
// the message above it.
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

func (f *failingCreate) Create(context.Context, string, string, string, float64, time.Time) (store.ResearchJob, error) {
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
		if title == "How Europe Underdeveloped Africa" {
			out[title] = store.DocumentTitle{
				ID: 781, Title: title, Author: []string{"Walter Rodney"}, Year: 1972,
			}
		}
	}
	return out, nil
}

// TestPlanWorksComeFromTheCorpusNotTheModel is the difference between a citation
// and a guess: the plan names a work, and the year and author are read from the
// document row. A year the model invented is not evidence of anything.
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
			{ID: "c1", Term: "How Europe Underdeveloped Africa", Kind: "work"},
			{ID: "c2", Term: "Walter Rodney", Kind: "actor"},
			{ID: "c3", Term: "underdevelopment", Kind: "concept"},
			{ID: "c4", Term: "A Book We Do Not Hold", Kind: "work"},
		},
	}
	if err := svc.planTurn(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, plan); err != nil {
		t.Fatal(err)
	}
	payload := writer.turns[0].Payload.(planPayload)
	if len(payload.Works) != 3 {
		t.Fatalf("works = %+v", payload.Works)
	}
	first := payload.Works[0]
	if first.Title != "How Europe Underdeveloped Africa" || !first.InCorpus {
		t.Fatalf("first work = %+v", first)
	}
	// The year and author are the corpus record.
	if first.Year != 1972 || first.Author != "Walter Rodney" {
		t.Fatalf("first work metadata = %+v", first)
	}
	last := payload.Works[2]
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
