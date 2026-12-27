package research

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

func openQuestionService(t *testing.T) (*Service, *reportMem, uuid.UUID) {
	t.Helper()
	reports := &reportMem{last: report.Report{
		Question:      "Why did the term change?",
		OpenQuestions: []string{"Which edition?", "What would settle it?"},
		GeneratedAt:   time.Now().UTC(),
	}}
	ret := &perQueryRetriever{byQuery: map[string][]search.Hit{
		"framing effects on belief": {simpleHit(11, "book", "River Book")},
	}}
	mdl := &rewriteAwareModel{
		rewrite: `{"queries":["framing effects on belief","prior beliefs and wartime cues"]}`,
		judge:   func(string) string { return `{"keep":[]}` },
		write:   `{"intro":"","works":[]}`,
	}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	view, err := svc.Start(context.Background(), "owner", nil, false, "Why did the term change?", simpleRetrievalMethod)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	reports.last.OpenQuestions = []string{"Which edition?", "What would settle it?"}
	return svc, reports, view.ID
}

func TestSavingOpenQuestionEditsKeepsWhatTheServerAccepted(t *testing.T) {
	t.Parallel()
	svc, reports, jobID := openQuestionService(t)

	saved, err := svc.SaveOpenQuestionEdits(context.Background(), "owner", jobID, OpenQuestionEdit{
		Edited: map[string]string{
			"Which edition?": "  Which edition of the Critique?  ",
			"Not a question": "ignored",
		},
		Dismissed: []string{"What would settle it?", "Not a question"},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.Edited["Which edition?"] != "Which edition of the Critique?" {
		t.Fatalf("edited = %+v, want the trimmed rewrite", saved.Edited)
	}
	if _, ok := saved.Edited["Not a question"]; ok {
		t.Fatal("an edit for a question the report does not have was kept")
	}
	if len(saved.Dismissed) != 1 || saved.Dismissed[0] != "What would settle it?" {
		t.Fatalf("dismissed = %+v, want only the report's own question", saved.Dismissed)
	}
	if reports.last.OpenQuestionsEdited["Which edition?"] != "Which edition of the Critique?" {
		t.Fatalf("the store did not receive the edit: %+v", reports.last.OpenQuestionsEdited)
	}
	if len(reports.last.OpenQuestionsDismissed) != 1 {
		t.Fatalf("the store did not receive the dismissal: %+v", reports.last.OpenQuestionsDismissed)
	}
}

func TestDismissingAQuestionDropsItsEdit(t *testing.T) {
	t.Parallel()
	svc, _, jobID := openQuestionService(t)

	saved, err := svc.SaveOpenQuestionEdits(context.Background(), "owner", jobID, OpenQuestionEdit{
		Edited:    map[string]string{"Which edition?": "Which edition of the Critique?"},
		Dismissed: []string{"Which edition?"},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if len(saved.Edited) != 0 {
		t.Fatalf("edited = %+v, want the dismissed question's edit dropped", saved.Edited)
	}
	if len(saved.Dismissed) != 1 {
		t.Fatalf("dismissed = %+v, want one", saved.Dismissed)
	}
}

func TestABlankOrUnchangedRewriteIsIgnored(t *testing.T) {
	t.Parallel()
	svc, _, jobID := openQuestionService(t)

	saved, err := svc.SaveOpenQuestionEdits(context.Background(), "owner", jobID, OpenQuestionEdit{
		Edited: map[string]string{"Which edition?": "   ", "What would settle it?": "What would settle it?"},
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if len(saved.Edited) != 0 {
		t.Fatalf("edited = %+v, want nothing kept", saved.Edited)
	}
}
