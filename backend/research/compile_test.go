package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

// threadStore is a conversation that can be read as well as written, which a compile
// needs. The writes are recorded so a test can assert what landed in the thread.
type threadStore struct {
	conv     uuid.UUID
	owner    string
	messages []store.ConversationMessage
	turns    []store.ResearchTurn
}

func (s *threadStore) AppendResearchTurn(_ context.Context, turn store.ResearchTurn) (uuid.UUID, error) {
	s.turns = append(s.turns, turn)
	return uuid.New(), nil
}

func (s *threadStore) ResearchJobConversation(context.Context, uuid.UUID) (uuid.UUID, bool) {
	return s.conv, true
}

func (s *threadStore) GetConversation(_ context.Context, owner string, id uuid.UUID) (store.ConversationDetail, error) {
	if owner != s.owner || id != s.conv {
		return store.ConversationDetail{}, store.ErrConversationNotFound
	}
	return store.ConversationDetail{
		ConversationSummary: store.ConversationSummary{
			ID: s.conv, UpdatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		},
		Messages: s.messages,
	}, nil
}

// reportTurnOf builds one stored report message, with the payload shape the writer
// actually produces.
func reportTurnOf(t *testing.T, question, summary string, citations []store.StoredCitation) store.ConversationMessage {
	t.Helper()
	payload := reportPayload{
		JobID: uuid.New().String(), Summary: summary,
		OpenQuestions: []string{"What would settle it?"},
	}
	payload.Sections = append(payload.Sections, reportSectionPayload{
		Title:  "A section",
		Blocks: []reportBlockPayload{{Text: "The section body of " + question}},
	})
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return store.ConversationMessage{
		ID: uuid.New(), Role: "assistant", Kind: store.MessageKindResearchReport,
		Content: summary, Payload: raw, Citations: citations,
	}
}

// userTurn is the question a report answers.
func userTurn(text string) store.ConversationMessage {
	return store.ConversationMessage{ID: uuid.New(), Role: "user", Content: text, Kind: store.MessageKindChat}
}

// svcWithThread is a service over one finished job whose thread is st.
func svcWithThread(t *testing.T, st *threadStore, job store.ResearchJob) *Service {
	t.Helper()
	mem := newMem()
	if _, err := mem.Create(context.Background(), job.Owner, job.Question, job.Method, uuid.Nil, nil, 1, time.Now()); err != nil {
		t.Fatal(err)
	}
	created := mem.order[0]
	stored := mem.jobs[created]
	delete(mem.jobs, created)
	stored.ID = job.ID
	stored.State = job.State
	mem.jobs[job.ID] = stored
	mem.order[0] = job.ID
	return &Service{Engine: engine(mem, nil), Conversations: st}
}

// payloadOf reads the payload a compiled turn was written with.
func payloadOf(t *testing.T, turn store.ResearchTurn) reportPayload {
	t.Helper()
	switch got := turn.Payload.(type) {
	case reportPayload:
		return got
	case json.RawMessage:
		var payload reportPayload
		if err := json.Unmarshal(got, &payload); err != nil {
			t.Fatal(err)
		}
		return payload
	default:
		t.Fatalf("payload is %T", turn.Payload)
		return reportPayload{}
	}
}

// A continued report must say, in the thread, that it continues the earlier one.
//
// Two reports in one thread otherwise open the same way, and a reader who scrolls back
// cannot tell that the second answers a narrower question than the first.
func TestAFollowUpReportSaysWhatItContinues(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{repeat: `{"summary":"x","sections":[],"open_questions":[]}`},
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	child, err := svc.Engine.CreateFollowUp(context.Background(), "owner", "And where does the money go?", "literature-review", parent.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := svc.continuationOf(context.Background(), child)
	if got == nil {
		t.Fatal("a follow-up got no continuation link, so its report cannot say what it continues")
	}
	if got.Question == "" {
		t.Fatal("the continuation does not name the earlier question")
	}
}

func TestAFirstReportHasNoContinuationLink(t *testing.T) {
	svc := &Service{Engine: engine(newMem(), nil)}
	if got := svc.continuationOf(context.Background(), store.ResearchJob{ID: uuid.New()}); got != nil {
		t.Fatalf("a first report linked to %+v", got)
	}
}

// TestContinuationSurvivesAFailedParentLookup is the robustness half: a parent whose row
// cannot be read must not stop the report that is being written.
func TestContinuationSurvivesAFailedParentLookup(t *testing.T) {
	svc := &Service{Engine: engine(newMem(), nil)}
	job := store.ResearchJob{ID: uuid.New(), FollowUpOf: uuid.New()}
	if got := svc.continuationOf(context.Background(), job); got != nil {
		t.Fatalf("a link was invented from nothing: %+v", got)
	}
}

// Compile merges every report in the thread into one turn, with one source list.
func TestCompileWritesOneReportFromTheWholeThread(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "Where does the mechanism sit?", State: "done"}
	st := &threadStore{
		conv: conv, owner: "owner",
		messages: []store.ConversationMessage{
			userTurn("Where does the mechanism sit?"),
			reportTurnOf(t, "Where does the mechanism sit?", "It sits in unequal exchange [1].", []store.StoredCitation{
				{N: 1, ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices are the mechanism."},
			}),
			userTurn("And finance capital?"),
			reportTurnOf(t, "And finance capital?", "Finance capital is not the mechanism [2].", []store.StoredCitation{
				{N: 2, ChunkID: 12, DocumentID: 8, Title: "Other Notes", Quote: "It happened later."},
			}),
		},
	}
	svc := svcWithThread(t, st, job)

	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	if len(st.turns) != 1 {
		t.Fatalf("wrote %d turns, want one compiled report", len(st.turns))
	}
	turn := st.turns[0]
	if turn.Kind != store.MessageKindResearchReport {
		t.Fatalf("kind = %q", turn.Kind)
	}
	payload := payloadOf(t, turn)
	if !payload.Compiled {
		t.Fatal("the compiled turn is not marked as one")
	}
	if len(payload.Sections) < 2 {
		t.Fatalf("the compiled report holds %d sections, want both turns: %+v", len(payload.Sections), payload.Sections)
	}
	if len(turn.Citations) != 2 {
		t.Fatalf("citations = %d, want the thread's two passages deduplicated", len(turn.Citations))
	}
	if !strings.Contains(turn.Content, "compiled") {
		t.Fatalf("the turn's prose does not say it is a compile:\n%s", turn.Content)
	}
	if !strings.Contains(payload.Exports["markdown"], "/compile.md") {
		t.Fatalf("the exports do not point at the thread's compile: %+v", payload.Exports)
	}
}

// Pressing the action twice must not append a second copy of the same document.
func TestCompilingTwiceAppendsOneTurn(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "q", State: "done"}
	st := &threadStore{
		conv: conv, owner: "owner",
		messages: []store.ConversationMessage{
			userTurn("q"),
			reportTurnOf(t, "q", "It narrowed [1].", []store.StoredCitation{{N: 1, ChunkID: 11, DocumentID: 7, Title: "River Notes"}}),
		},
	}
	svc := svcWithThread(t, st, job)
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	payload := payloadOf(t, st.turns[0])
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	st.messages = append(st.messages, store.ConversationMessage{
		ID: uuid.New(), Role: "assistant", Kind: store.MessageKindResearchReport,
		Content: "compiled", Payload: raw, Citations: st.turns[0].Citations,
	})
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	if len(st.turns) != 1 {
		t.Fatalf("wrote %d turns; a second press appended a copy of the document", len(st.turns))
	}
}

// A new report after a compile means the compile is stale, and pressing again is right.
func TestAReportAfterACompileMakesItStaleAgain(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "q", State: "done"}
	st := &threadStore{
		conv: conv, owner: "owner",
		messages: []store.ConversationMessage{
			userTurn("q"),
			reportTurnOf(t, "q", "It narrowed [1].", []store.StoredCitation{{N: 1, ChunkID: 11, DocumentID: 7, Title: "River Notes"}}),
		},
	}
	svc := svcWithThread(t, st, job)
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	payload := payloadOf(t, st.turns[0])
	raw, _ := json.Marshal(payload)
	st.messages = append(st.messages,
		store.ConversationMessage{
			ID: uuid.New(), Role: "assistant", Kind: store.MessageKindResearchReport,
			Payload: raw, Citations: st.turns[0].Citations,
		},
		userTurn("And then?"),
		reportTurnOf(t, "And then?", "It widened [2].", []store.StoredCitation{{N: 2, ChunkID: 12, DocumentID: 8, Title: "Other Notes"}}),
	)
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	if len(st.turns) != 2 {
		t.Fatalf("wrote %d turns, want a fresh compile after a new report", len(st.turns))
	}
	second := payloadOf(t, st.turns[1])
	joined, _ := json.Marshal(second)
	if strings.Count(string(joined), "It narrowed") != 1 || !strings.Contains(string(joined), "It widened") {
		t.Fatalf("the second compile is not the thread's reports: %s", joined)
	}
	if len(second.Sections) != 4 {
		t.Fatalf("sections = %d, want two turns of two: %s", len(second.Sections), joined)
	}
}

func TestCompileRefusesAnEmptyThread(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "q", State: "done"}
	st := &threadStore{conv: conv, owner: "owner", messages: []store.ConversationMessage{userTurn("q")}}
	svc := svcWithThread(t, st, job)
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != ErrNothingToCompile {
		t.Fatalf("err = %v, want ErrNothingToCompile", err)
	}
	if len(st.turns) != 0 {
		t.Fatalf("wrote %d turns for a thread with no report", len(st.turns))
	}
}

// A compile of someone else's job reports ErrNotFound, never that job's content.
func TestCompileOfAnotherOwnersJobIsNotFound(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "q", State: "done"}
	st := &threadStore{
		conv: conv, owner: "owner",
		messages: []store.ConversationMessage{
			userTurn("q"),
			reportTurnOf(t, "q", "It narrowed [1].", nil),
		},
	}
	svc := svcWithThread(t, st, job)
	if _, err := svc.Compile(context.Background(), "someone-else", job.ID); err != ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// turnOf keeps the thread's citation numbers and the document a citation opens.
func TestTurnOfKeepsTheNumbersTheThreadPrinted(t *testing.T) {
	got := turnOf("q", reportPayload{Summary: "It narrowed [7]."}, []store.StoredCitation{
		{N: 7, ChunkID: 11, DocumentID: 42, Title: "River Notes", Quote: "It happened."},
	})
	if len(got.Sources) != 1 || got.Sources[0].N != 7 {
		t.Fatalf("sources = %+v, want the thread's number 7", got.Sources)
	}
	if got.Sources[0].DocumentID != 42 {
		t.Fatalf("document_id = %d; a citation without it cannot open the reader", got.Sources[0].DocumentID)
	}
}

func TestACompiledTurnKeepsEachSectionIdentity(t *testing.T) {
	conv := uuid.New()
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "q", State: "done"}
	payload := reportPayload{
		JobID: uuid.New().String(), Summary: "It narrowed.",
		Sections: []reportSectionPayload{
			{Identity: "after independence", Kind: "period", Title: "What changed"},
			{Identity: "q1", Kind: "sub_question", Title: "The first use"},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	st := &threadStore{
		conv: conv, owner: "owner",
		messages: []store.ConversationMessage{
			userTurn("q"),
			{ID: uuid.New(), Role: "assistant", Kind: store.MessageKindResearchReport, Content: "x", Payload: raw},
		},
	}
	svc := svcWithThread(t, st, job)
	if err := svc.CompileIntoThread(context.Background(), "owner", job.ID); err != nil {
		t.Fatal(err)
	}
	compiled := payloadOf(t, st.turns[0])
	byIdentity := make(map[string]reportSectionPayload, len(compiled.Sections))
	for _, section := range compiled.Sections {
		if section.Identity != "" {
			byIdentity[section.Identity] = section
		}
	}
	if got := byIdentity["after independence"]; got.Kind != "period" {
		t.Fatalf("the compiled turn lost the period: %+v", got)
	}
	if got := byIdentity["q1"]; got.Kind != "sub_question" {
		t.Fatalf("the compiled turn lost the sub-question: %+v", got)
	}
	if len(byIdentity) != 2 {
		t.Fatalf("identity sections = %d: a summary section speaks for no work and carries none", len(byIdentity))
	}
}
