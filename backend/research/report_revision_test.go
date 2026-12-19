package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

func TestAWiderRevisionReplacesTheEarlierReportInTheThread(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), Method: "literature-review"}

	first := report.Report{Summary: "The first answer [1].", Sources: []report.Source{{
		ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "It named a relation.",
	}}}
	if err := svc.reportTurn(context.Background(), job, first); err != nil {
		t.Fatal(err)
	}
	second := report.Report{Summary: "The second answer [1].", Sources: []report.Source{
		{ChunkID: 12, DocumentID: 43, Title: "Other Notes", Kind: "book", Quote: "It named another."},
		{ChunkID: 13, DocumentID: 44, Title: "Third Notes", Kind: "book", Quote: "And a third."},
	}}
	job.ReviewRounds = 1
	if err := svc.reportTurn(context.Background(), job, second); err != nil {
		t.Fatal(err)
	}

	if len(writer.turns) != 1 {
		t.Fatalf("the thread holds %d reports, want 1: a revision must replace the earlier one", len(writer.turns))
	}
	if len(writer.turns[0].Citations) != 2 || writer.turns[0].Citations[0].DocumentID != 43 {
		t.Fatalf("citations = %+v, want only the revision's", writer.turns[0].Citations)
	}
	payload, ok := writer.turns[0].Payload.(reportPayload)
	if !ok {
		t.Fatalf("payload = %T", writer.turns[0].Payload)
	}
	if !strings.Contains(payload.Summary, "second") {
		t.Fatalf("summary = %q, want the revision's", payload.Summary)
	}
	if payload.Revision != 2 {
		t.Fatalf("revision = %d, want 2 so the view can say it was revised", payload.Revision)
	}
}

func TestARewriteOfTheSameWidthStillReplaces(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), Method: "literature-review"}

	first := report.Report{Summary: "The first answer [1].", Sources: []report.Source{{
		ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "One.",
	}}}
	if err := svc.reportTurn(context.Background(), job, first); err != nil {
		t.Fatal(err)
	}
	rewarded := report.Report{Summary: "The corrected answer [1].", Sources: []report.Source{{
		ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "One, quoted fairly.",
	}}}
	job.ReviewRounds = 1
	if err := svc.reportTurn(context.Background(), job, rewarded); err != nil {
		t.Fatal(err)
	}

	if len(writer.turns) != 1 {
		t.Fatalf("the thread holds %d reports, want 1", len(writer.turns))
	}
	payload, ok := writer.turns[0].Payload.(reportPayload)
	if !ok {
		t.Fatalf("payload = %T", writer.turns[0].Payload)
	}
	if !strings.Contains(payload.Summary, "corrected") {
		t.Fatalf("summary = %q, want the rewrite: a drafting fix keeps the same citations, so "+
			"refusing it on a tie discards the correction", payload.Summary)
	}
}

func TestANewerRevisionReplacesTheWiderReportEvenWhenNarrower(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), Method: "literature-review"}

	wide := report.Report{Summary: "The wide answer [1].", Sources: []report.Source{
		{ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "One."},
		{ChunkID: 12, DocumentID: 43, Title: "Other Notes", Kind: "book", Quote: "Two."},
	}}
	if err := svc.reportTurn(context.Background(), job, wide); err != nil {
		t.Fatal(err)
	}
	narrow := report.Report{Summary: "The narrow answer [1].", Sources: []report.Source{{
		ChunkID: 13, DocumentID: 44, Title: "Third Notes", Kind: "book", Quote: "Only one.",
	}}}
	job.ReviewRounds = 1
	if err := svc.reportTurn(context.Background(), job, narrow); err != nil {
		t.Fatal(err)
	}

	if len(writer.turns) != 1 {
		t.Fatalf("the thread holds %d reports, want 1", len(writer.turns))
	}
	if len(writer.turns[0].Citations) != 1 {
		t.Fatalf("the older, wider pass stood over the newer revision: %+v", writer.turns[0].Citations)
	}
	payload, ok := writer.turns[0].Payload.(reportPayload)
	if !ok {
		t.Fatalf("payload = %T", writer.turns[0].Payload)
	}
	if !strings.Contains(payload.Summary, "narrow") {
		t.Fatalf("summary = %q, want the newer revision kept", payload.Summary)
	}
}

func TestAFirstReportIsAppendedNotReplaced(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	if err := svc.reportTurn(context.Background(), store.ResearchJob{ID: uuid.New()},
		report.Report{Summary: "Only answer [1]."}); err != nil {
		t.Fatal(err)
	}
	if len(writer.turns) != 1 {
		t.Fatalf("turns = %d, want the first report appended", len(writer.turns))
	}
	payload, ok := writer.turns[0].Payload.(reportPayload)
	if !ok {
		t.Fatalf("payload = %T", writer.turns[0].Payload)
	}
	if payload.Revision != 1 {
		t.Fatalf("revision = %d, want 1 for a first write", payload.Revision)
	}
}

func TestAGapIDNeverReachesTheReader(t *testing.T) {
	svc := &Service{}
	plan := samplePlan()
	jobID := uuid.New()
	svc.lastUnansweredJob = jobID
	svc.lastUnanswered = []string{"gap-r2-3"}
	svc.lastGapText = map[string]string{"gap-r2-3": "No evidence distinguishes the two mechanisms."}

	got := svc.unansweredNames(jobID, plan)
	if len(got) != 1 {
		t.Fatalf("unanswered = %v", got)
	}
	if strings.Contains(got[0], "gap-") {
		t.Fatalf("the report shows an internal id to the reader: %q", got[0])
	}
	if !strings.Contains(got[0], "distinguishes the two mechanisms") {
		t.Fatalf("unanswered = %q, want the review's own sentence", got[0])
	}
}

func TestProgressPayloadCarriesTheRound(t *testing.T) {
	gaps := []string{"one gap", "another gap", "a third", "a fourth", "a fifth", "a sixth", "a seventh"}
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), ReviewRounds: 2}
	svc.noteReviewLoop(context.Background(), job, gaps)

	if len(writer.turns) != 1 {
		t.Fatalf("turns = %d, want one progress line", len(writer.turns))
	}
	got, ok := writer.turns[0].Payload.(progressPayload)
	if !ok {
		t.Fatalf("payload = %T, want a progress payload", writer.turns[0].Payload)
	}
	if got.Rounds != 3 {
		t.Fatalf("rounds = %d, want the round this note opens (the job has used 2)", got.Rounds)
	}
	if len(got.Gaps) != len(gaps) {
		t.Fatalf("gaps = %d, want all %d the visible sentence truncates", len(got.Gaps), len(gaps))
	}

	svc.noteUnresolved(context.Background(), job, gaps)
	got, ok = writer.turns[1].Payload.(progressPayload)
	if !ok {
		t.Fatalf("payload = %T, want a progress payload", writer.turns[1].Payload)
	}
	if len(got.Unresolved) != len(gaps) {
		t.Fatalf("unresolved = %d, want %d: a card that lists them needs every item", len(got.Unresolved), len(gaps))
	}
	if got.Rounds != 3 {
		t.Fatalf("rounds = %d, want the same round", got.Rounds)
	}
}

func TestTheReviewLoopSaysWhatItIsDoing(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	svc.noteReviewLoop(context.Background(), store.ResearchJob{ID: uuid.New()},
		[]string{"a gap", "another gap"})

	if len(writer.turns) != 1 || writer.turns[0].Kind != store.MessageKindResearchProgress {
		t.Fatalf("turns = %+v, want one progress line", writer.turns)
	}
	line := writer.turns[0].Content
	if !strings.Contains(line, "2 points") {
		t.Fatalf("the line does not say how much it found: %q", line)
	}
	if !strings.Contains(line, "rewritten") {
		t.Fatalf("the line does not say the report will change: %q", line)
	}
}
