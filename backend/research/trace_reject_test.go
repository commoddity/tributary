package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

func TestARefusedFollowUpPlanIsInTheTrace(t *testing.T) {
	drifted, err := json.Marshal(sanctionsDriftPlan())
	if err != nil {
		t.Fatal(err)
	}

	mem := newMem()
	parent, err := mem.Create(context.Background(), "owner", "parent", "literature-review", uuid.Nil, nil, 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	sink, trace := newTraceSink()
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{string(drifted), string(drifted)}},
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
		Facets:      search.Facets{},
		Writer: WriteDeps{
			Loader: prompts.Loader{},
			Store: &reviewStore{rep: report.Report{
				Question: "What happened to civil liberties in countries that adopted anti-terror laws for another conflict?",
				Sources:  []report.Source{{Title: "UN demands answers from UK on terror law abuse"}},
			}},
		},
		Trace: trace,
	}
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", State: string(Planning), Method: "literature-review",
		Question:   "Please address these open questions: What independent evidence supports or refutes official security-necessity claims for each restriction?",
		FollowUpOf: parent.ID,
	}

	_, err = svc.planStep(context.Background(), job)
	if !errors.Is(err, ErrPlanOffTopic) {
		t.Fatalf("err = %v, want ErrPlanOffTopic", err)
	}

	record, ok := sink.first("plan_rejected")
	if !ok {
		t.Fatalf("the refusal is not in the trace: %v", sink.kinds())
	}
	if record.Stage != string(Planning) {
		t.Fatalf("stage = %q", record.Stage)
	}
	if message, _ := tracePayloadOf(t, record)["error"].(string); message == "" {
		t.Fatal("the refusal record carries no reason")
	}
}
