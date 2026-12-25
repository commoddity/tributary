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

func TestReviewAndRewriteNotesDoNotPersistProgressTurns(t *testing.T) {
	gaps := []string{"one gap", "another gap"}
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{Conversations: writer}
	job := store.ResearchJob{ID: uuid.New(), ReviewRounds: 2}
	svc.noteReviewLoop(context.Background(), job, gaps)
	svc.noteUnresolved(context.Background(), job, gaps)
	svc.noteRewrite(context.Background(), job, []string{"one unsupported claim"})

	if len(writer.turns) != 0 {
		t.Fatalf("turns = %d, want no persisted writeup turns", len(writer.turns))
	}
}

func TestTheReviewAndRewriteLinesAreLiveProgressFacts(t *testing.T) {
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	hub := NewHub()
	svc := &Service{Conversations: writer, Hub: hub}
	job := store.ResearchJob{ID: uuid.New(), ReviewRounds: 1}
	ch, cancel := hub.Subscribe(job.ID.String())
	defer cancel()

	svc.noteReviewLoop(context.Background(), job, []string{"one gap", "another gap"})
	select {
	case ev := <-ch:
		if ev.Name != "progress" {
			t.Fatalf("event name = %q, want progress", ev.Name)
		}
		text, _ := ev.Detail["text"].(string)
		if !strings.Contains(text, "2 points") {
			t.Fatalf("review fact text = %q, want the gap count", text)
		}
		if ev.Detail["state"] != string(Harvesting) {
			t.Fatalf("state = %v, want harvesting", ev.Detail["state"])
		}
	default:
		t.Fatal("the review loop published no live progress fact")
	}

	svc.noteRewrite(context.Background(), job, []string{"one unsupported claim"})
	select {
	case ev := <-ch:
		text, _ := ev.Detail["text"].(string)
		if !strings.Contains(text, "1 place") {
			t.Fatalf("rewrite fact text = %q, want the unsupported count", text)
		}
		if ev.Detail["state"] != string(Writing) {
			t.Fatalf("state = %v, want writing", ev.Detail["state"])
		}
	default:
		t.Fatal("the rewrite note published no live progress fact")
	}
}
