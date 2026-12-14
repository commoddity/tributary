//go:build integration

package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/report"
)

func TestReplacingAPlanTurnRewritesItInPlace(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "plan-turn-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	conv, err := st.StartResearchThread(ctx, owner, "How does extraction produce dependence?")
	if err != nil {
		t.Fatal(err)
	}
	jobID := uuid.New()
	if _, err := st.AppendResearchTurn(ctx, ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchPlan,
		Content: "the first plan",
		Payload: map[string]any{"job_id": jobID.String(), "method": "literature-review"},
	}); err != nil {
		t.Fatal(err)
	}

	otherJob := uuid.New()
	if _, err := st.AppendResearchTurn(ctx, ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchPlan,
		Content: "another job's plan",
		Payload: map[string]any{"job_id": otherJob.String(), "method": "literature-review"},
	}); err != nil {
		t.Fatal(err)
	}

	updated, err := st.ReplaceResearchPlanTurn(ctx, conv, jobID, "the revised plan", map[string]any{
		"job_id": jobID.String(),
		"method": "compare-sources",
		"works":  []map[string]any{{"title": "Collected Essays", "in_corpus": false}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Fatal("the plan turn was not found, so an edit would never show")
	}

	detail, err := st.GetConversation(ctx, owner, conv)
	if err != nil {
		t.Fatal(err)
	}
	var revised, untouched int
	for _, msg := range detail.Messages {
		if msg.Kind != MessageKindResearchPlan {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal(msg.Payload, &payload); err != nil {
			t.Fatalf("payload: %v", err)
		}
		if payload["job_id"] == jobID.String() {
			revised++
			if msg.Content != "the revised plan" {
				t.Fatalf("content = %q", msg.Content)
			}
			if payload["method"] != "compare-sources" {
				t.Fatalf("the payload was not rewritten: %+v", payload)
			}
			works, _ := payload["works"].([]any)
			if len(works) != 1 {
				t.Fatalf("the added source is not in the payload: %+v", payload)
			}
			continue
		}
		untouched++
		if msg.Content != "another job's plan" {
			t.Fatalf("another job's turn was rewritten: %q", msg.Content)
		}
	}
	if revised != 1 || untouched != 1 {
		t.Fatalf("revised %d untouched %d, want 1 and 1", revised, untouched)
	}

	missing, err := st.ReplaceResearchPlanTurn(ctx, conv, uuid.New(), "x", map[string]any{"job_id": "none"})
	if err != nil {
		t.Fatalf("a missing plan turn failed the edit: %v", err)
	}
	if missing {
		t.Fatal("a missing plan turn reported as updated")
	}
}

func TestReplacingAReportTurnRewritesItAndItsCitations(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "report-turn-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	conv, err := st.StartResearchThread(ctx, owner, "How does extraction produce dependence?")
	if err != nil {
		t.Fatal(err)
	}
	jobID := uuid.New()
	first := ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchReport, Content: "the first report",
		Payload: map[string]any{"job_id": jobID.String(), "summary": "first"},
		Citations: []StoredCitation{{
			N: 1, ChunkID: 11, DocumentID: 42, Title: "River Notes", Kind: "book", Quote: "first quote",
		}},
	}
	if _, err := st.AppendResearchTurn(ctx, first); err != nil {
		t.Fatal(err)
	}

	second := ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchReport, Content: "the second report",
		Payload: map[string]any{"job_id": jobID.String(), "summary": "second", "revision": 2},
		Citations: []StoredCitation{
			{N: 1, ChunkID: 12, DocumentID: 43, Title: "Other Notes", Kind: "book", Quote: "second quote"},
			{N: 2, ChunkID: 13, DocumentID: 44, Title: "Third Notes", Kind: "book", Quote: "third quote"},
		},
	}
	found, replaced, err := st.ReplaceResearchReportTurn(ctx, second, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if !found || !replaced {
		t.Fatalf("found = %v replaced = %v, want the wider revision to replace the turn", found, replaced)
	}

	detail, err := st.GetConversation(ctx, owner, conv)
	if err != nil {
		t.Fatal(err)
	}
	reports := 0
	for _, msg := range detail.Messages {
		if msg.Kind != MessageKindResearchReport {
			continue
		}
		reports++
		if msg.Content != "the second report" {
			t.Fatalf("content = %q, want the revision", msg.Content)
		}
		var payload map[string]any
		if err := json.Unmarshal(msg.Payload, &payload); err != nil {
			t.Fatalf("payload: %v", err)
		}
		if payload["summary"] != "second" {
			t.Fatalf("payload = %+v, want the revision's", payload)
		}
		var quotes []string
		for _, c := range msg.Citations {
			quotes = append(quotes, c.Quote)
		}
		if len(quotes) != 2 || quotes[0] != "second quote" {
			t.Fatalf("citations = %v, want only the revision's two", quotes)
		}
	}
	if reports != 1 {
		t.Fatalf("the thread holds %d reports, want 1", reports)
	}

	missingFound, missingReplaced, err := st.ReplaceResearchReportTurn(ctx, second, uuid.New())
	if err != nil {
		t.Fatalf("a missing report turn failed the revision: %v", err)
	}
	if missingFound || missingReplaced {
		t.Fatal("a missing report turn reported as present")
	}
}

func TestARewriteOfTheSameWidthReplacesTheReportTurn(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "same-width-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	conv, err := st.StartResearchThread(ctx, owner, "q")
	if err != nil {
		t.Fatal(err)
	}
	jobID := uuid.New()
	first := ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchReport, Content: "the first report",
		Payload: map[string]any{"job_id": jobID.String()},
		Citations: []StoredCitation{
			{N: 1, ChunkID: 11, DocumentID: 42, Title: "A", Kind: "book", Quote: "quoted loosely"},
		},
	}
	if _, err := st.AppendResearchTurn(ctx, first); err != nil {
		t.Fatal(err)
	}
	corrected := ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchReport, Content: "the corrected report",
		Payload: map[string]any{"job_id": jobID.String()},
		Citations: []StoredCitation{
			{N: 1, ChunkID: 11, DocumentID: 42, Title: "A", Kind: "book", Quote: "quoted fairly"},
		},
	}
	found, replaced, err := st.ReplaceResearchReportTurn(ctx, corrected, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if !found || !replaced {
		t.Fatalf("found = %v replaced = %v: a drafting fix keeps the same citations, so a tie "+
			"must still replace", found, replaced)
	}

	detail, err := st.GetConversation(ctx, owner, conv)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range detail.Messages {
		if msg.Kind != MessageKindResearchReport {
			continue
		}
		if msg.Content != "the corrected report" {
			t.Fatalf("content = %q, want the correction", msg.Content)
		}
		for _, c := range msg.Citations {
			if c.Quote != "quoted fairly" {
				t.Fatalf("citation quote = %q, want the corrected one", c.Quote)
			}
		}
	}
}

func TestTheCitationOffsetIgnoresTheReportsOwnOldNumbers(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "citation-offset-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	conv, err := st.StartResearchThread(ctx, owner, "q")
	if err != nil {
		t.Fatal(err)
	}
	jobID := uuid.New()
	if _, err := st.AppendResearchTurn(ctx, ResearchTurn{
		ConversationID: conv, Kind: MessageKindResearchReport, Content: "r",
		Payload: map[string]any{"job_id": jobID.String()},
		Citations: []StoredCitation{
			{N: 1, ChunkID: 11, DocumentID: 42, Title: "A", Kind: "book"},
			{N: 30, ChunkID: 12, DocumentID: 43, Title: "B", Kind: "book"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := st.HighestCitationNumberExcluding(ctx, conv, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("offset = %d, want 0: a revision must not inherit its own old numbers", got)
	}
	all, err := st.HighestCitationNumber(ctx, conv)
	if err != nil {
		t.Fatal(err)
	}
	if all != 30 {
		t.Fatalf("the unfiltered highest = %d, want 30", all)
	}
}

func TestTheWidestRevisionIsTheFinalReport(t *testing.T) {
	ctx := context.Background()
	st := testStore
	restore := allowUsage(t, st)
	defer restore()
	owner := "widest-report-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(ctx, "DELETE FROM conversations WHERE owner_subject = $1", owner)
	})

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	wide := report.Report{Summary: "wide", Sources: []report.Source{
		{ChunkID: 11, DocumentID: 42, Title: "A", Kind: "book"},
		{ChunkID: 12, DocumentID: 43, Title: "B", Kind: "book"},
	}}
	narrow := report.Report{Summary: "narrow", Sources: []report.Source{
		{ChunkID: 13, DocumentID: 44, Title: "C", Kind: "book"},
	}}
	if err := st.SaveReport(ctx, job.ID, 1, wide, "", ""); err != nil {
		t.Fatalf("save wide: %v", err)
	}
	if err := st.SaveReport(ctx, job.ID, 2, narrow, "", ""); err != nil {
		t.Fatalf("save narrow: %v", err)
	}

	got, err := st.LatestReport(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Summary != "wide" {
		t.Fatalf("final report = %q, want the one citing more evidence", got.Summary)
	}
	if len(got.Sources) != 2 {
		t.Fatalf("sources = %d, want the wider set", len(got.Sources))
	}
}
