package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// TestService_Export_keepsTheQuestion is the regression for an export with no title.
func TestService_Export_keepsTheQuestion(t *testing.T) {
	const question = "What do these sources mean by a nation?"
	svc := &Service{
		Engine: &Engine{Backend: newMem()},
		Writer: WriteDeps{
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Summary: "an argument"}},
		},
	}
	job, err := svc.Engine.Create(context.Background(), "owner-1", question, "literature-review", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := svc.Export(context.Background(), "owner-1", job.ID)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if got.Question != question {
		t.Fatalf("question = %q, want %q: the export would have no title", got.Question, question)
	}
	if md := got.Markdown(); !strings.HasPrefix(md, "# "+question) {
		t.Fatalf("markdown does not open with the question:\n%s", md[:min(120, len(md))])
	}
}

// TestService_Export_refusesAnotherOwnersJob pins that carrying the question did not
// remove the ownership check it replaced.
func TestService_Export_refusesAnotherOwnersJob(t *testing.T) {
	svc := &Service{
		Engine: &Engine{Backend: newMem()},
		Writer: WriteDeps{
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Summary: "an argument"}},
		},
	}
	job, err := svc.Engine.Create(context.Background(), "owner-1", "Q", "literature-review", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Export(context.Background(), "owner-2", job.ID); err == nil {
		t.Fatal("another owner's job was exported")
	}
	if _, err := svc.Export(context.Background(), "owner-1", uuid.New()); err == nil {
		t.Fatal("an unknown job id was exported")
	}
}
