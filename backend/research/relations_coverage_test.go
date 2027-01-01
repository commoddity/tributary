package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func TestWriterParsesRelationDispositionsAndGroundsEvidence(t *testing.T) {
	body := `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],` +
		`"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"confirmed","evidence":[11,999],"note":"States the link."}],"open_questions":[]}`
	draft, err := parseDraft(body)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	if len(draft.Relations) != 1 || draft.Relations[0].Status != report.RelationConfirmed {
		t.Fatalf("relations = %+v, want one confirmed disposition", draft.Relations)
	}
	rep, err := acceptDraft(store.ResearchJob{ID: uuid.New(), Question: "Q"}, samplePlan(), draft, map[int64]report.Source{
		11: {ChunkID: 11, Title: "A Work", Quote: "Value is the product of labour."},
	}, nil)
	if err != nil {
		t.Fatalf("acceptDraft: %v", err)
	}
	if len(rep.RelationDispositions) != 1 {
		t.Fatalf("dispositions = %+v, want one", rep.RelationDispositions)
	}
	got := rep.RelationDispositions[0]
	if got.Status != report.RelationConfirmed || len(got.Evidence) != 1 || got.Evidence[0] != 1 {
		t.Fatalf("disposition = %+v, want confirmed with footnote 1 from chunk 11", got)
	}
	if got.Predicate != "presupposes" || !strings.Contains(got.Why, "product of labour") {
		t.Fatalf("disposition = %+v, want predicate and why from the plan", got)
	}
}

func TestARelationAnsweredWithTermsIsStillCounted(t *testing.T) {
	body := `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],` +
		`"relations":[{"from":"value","to":"labour","predicate":"presupposes","status":"confirmed","evidence":[11],"note":"States the link."}],"open_questions":[]}`
	draft, err := parseDraft(body)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	rep, err := acceptDraft(store.ResearchJob{ID: uuid.New(), Question: "Q"}, samplePlan(), draft, map[int64]report.Source{
		11: {ChunkID: 11, Title: "A Work", Quote: "Value is the product of labour."},
	}, nil)
	if err != nil {
		t.Fatalf("acceptDraft: %v", err)
	}
	if len(rep.RelationDispositions) != 1 {
		t.Fatalf("dispositions = %+v, want one: the writer answered with the term it was shown, and that is the same relation",
			rep.RelationDispositions)
	}
	if rep.RelationsOmitted != 0 {
		t.Fatalf("relations_omitted = %d, want 0", rep.RelationsOmitted)
	}
}

func TestAnUnaddressedRelationIsAGap(t *testing.T) {
	plan := samplePlan()
	rep := reportWithProse("Value and labour are joined here.")
	gaps := skeletonGaps(plan, rep)
	if len(gaps) == 0 {
		t.Fatal("a report that mentioned both terms but dispositioned no relation was accepted")
	}
	if !strings.Contains(gaps[0], "presupposes") {
		t.Fatalf("gap %q does not name the relation", gaps[0])
	}
}

func TestAnUnansweredRelationIsRecordedRatherThanDropped(t *testing.T) {
	body := `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],` +
		`"relations":[],"open_questions":[]}`
	draft, err := parseDraft(body)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	rep, err := acceptDraft(store.ResearchJob{ID: uuid.New(), Question: "Q"}, samplePlan(), draft, map[int64]report.Source{
		11: {ChunkID: 11, Title: "A Work", Quote: "Value is the product of labour."},
	}, nil)
	if err != nil {
		t.Fatalf("acceptDraft: %v", err)
	}
	if len(rep.RelationDispositions) != 1 {
		t.Fatalf("dispositions = %+v, want one: a relation the writer never answered must still appear",
			rep.RelationDispositions)
	}
	got := rep.RelationDispositions[0]
	if got.Status != report.RelationNotReached {
		t.Fatalf("status = %q, want %q", got.Status, report.RelationNotReached)
	}
	if !got.Synthesised {
		t.Fatal("a pipeline-filled disposition must be marked synthesised, or the gap check goes silent")
	}
	if rep.RelationsOmitted != 0 {
		t.Fatalf("relations_omitted = %d, want 0: every relation now carries a disposition", rep.RelationsOmitted)
	}
}

func TestASynthesisedDispositionIsStillAGap(t *testing.T) {
	plan := samplePlan()
	rep := reportWithProse("Value and labour are joined here.")
	rep.RelationDispositions = []report.RelationDisposition{{
		From: "value", To: "labour", Predicate: "presupposes",
		Status: report.RelationNotReached, Synthesised: true,
	}}
	if gaps := skeletonGaps(plan, rep); len(gaps) == 0 {
		t.Fatal("a relation the writer never answered was accepted because the pipeline filled it in")
	}
}

func TestAWriterNotReachedIsNotAGap(t *testing.T) {
	plan := samplePlan()
	rep := reportWithProse("Value and labour are joined here.")
	rep.RelationDispositions = []report.RelationDisposition{{
		From: "value", To: "labour", Predicate: "presupposes",
		Status: report.RelationNotReached, Note: "The evidence stops short.",
	}}
	if gaps := skeletonGaps(plan, rep); len(gaps) != 0 {
		t.Fatalf("the writer said the evidence does not reach it, which is an answer: %+v", gaps)
	}
}

func TestADispositionedRelationIsNotAGap(t *testing.T) {
	plan := samplePlan()
	rep := reportWithProse("Value and labour are joined here.")
	rep.RelationDispositions = []report.RelationDisposition{{
		From: "c1", To: "c2", Predicate: "presupposes", Why: "Value only exists as the product of labour.",
		Status: report.RelationConfirmed, Evidence: []int{1},
	}}
	if gaps := skeletonGaps(plan, rep); len(gaps) != 0 {
		t.Fatalf("a dispositioned relation was still a gap: %+v", gaps)
	}
}

func TestANotReachedRelationLandsInOpenQuestions(t *testing.T) {
	body := `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],` +
		`"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"not_reached","note":"No passage states the predicate."}],"open_questions":[]}`
	draft, err := parseDraft(body)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	rep, err := acceptDraft(store.ResearchJob{ID: uuid.New(), Question: "Q"}, samplePlan(), draft, map[int64]report.Source{
		11: {ChunkID: 11, Title: "A Work", Quote: "Value is the product of labour."},
	}, nil)
	if err != nil {
		t.Fatalf("acceptDraft: %v", err)
	}
	if got := rep.RelationDispositions; len(got) != 1 || got[0].Status != report.RelationNotReached {
		t.Fatalf("dispositions = %+v, want one not_reached", got)
	}
	joined := strings.Join(rep.OpenQuestions, "\n")
	if !strings.Contains(joined, "presupposes") || !strings.Contains(joined, "labour") {
		t.Fatalf("open questions = %+v, want the unreached relation with what would settle it", rep.OpenQuestions)
	}
}

func TestAReportedSpeechWhyIsNotReachedWhenThePassageDoesNotStateThePredicate(t *testing.T) {
	body := `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],` +
		`"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"confirmed","evidence":[11],"note":"A commentary only reports another view."}],"open_questions":[]}`
	draft, err := parseDraft(body)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	plan := samplePlan()
	plan.Relations[0].Why = "According to the commentary, value presupposes labour."
	rep, err := acceptDraft(store.ResearchJob{ID: uuid.New(), Question: "Q"}, plan, draft, map[int64]report.Source{
		11: {ChunkID: 11, Title: "A Commentary", Quote: "The commentator reports that labour is prior to value."},
	}, nil)
	if err != nil {
		t.Fatalf("acceptDraft: %v", err)
	}
	if got := rep.RelationDispositions; len(got) != 1 || got[0].Status != report.RelationNotReached {
		t.Fatalf("dispositions = %+v, want not_reached for a reported-speech why with no stated predicate", got)
	}
}

func TestTheWriteTraceRecordsRelationDispositions(t *testing.T) {
	sink, trace := newTraceSink()
	reply := `{"summary":"Value is the product of labour [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value is the product of labour [11]."],"evidence":[[11]]}],` +
		`"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"confirmed","evidence":[11],"note":"stated"}],"open_questions":[]}`
	svc := &Service{
		ReviewCaps: &ReviewCaps{GapRounds: 2, RewriteRounds: 3},
		Writer: WriteDeps{
			Model:  &capturingModel{reply: reply},
			Loader: prompts.Loader{},
			Store:  &oneRowStore{reviewStore{rep: report.Report{Question: "Q"}}},
		},
		Trace: trace,
	}
	plan := samplePlan()
	plan.SubQuestions = []SubQuestion{{ID: "q1", Text: "q"}}
	encoded, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1, Plan: encoded}

	if _, err := svc.writeStep(context.Background(), job); err != nil {
		t.Fatalf("writeStep: %v", err)
	}
	record, ok := sink.first("assemble")
	if !ok {
		t.Fatalf("trace = %v, want an assemble row", sink.kinds())
	}
	payload := tracePayloadOf(t, record)
	dispositions, _ := payload["relation_dispositions"].([]any)
	if len(dispositions) != 1 {
		t.Fatalf("trace relation_dispositions = %v, want one disposition", payload["relation_dispositions"])
	}
	first, _ := dispositions[0].(map[string]any)
	if first["status"] != report.RelationConfirmed || first["predicate"] != "presupposes" {
		t.Fatalf("trace disposition = %+v", first)
	}
	if omitted, ok := payload["relations_omitted"].(float64); !ok || omitted != 0 {
		t.Fatalf("relations_omitted = %v, want 0", payload["relations_omitted"])
	}
}

func TestSkeletonBlockNamesTheRequiredDisposition(t *testing.T) {
	block := skeletonBlock(samplePlan(), nil)
	for _, want := range []string{"presupposes", "confirmed", "refuted", "not_reached"} {
		if !strings.Contains(block, want) {
			t.Fatalf("skeleton block missing %q:\n%s", want, block)
		}
	}
}

func TestTheSkeletonShowsTheConceptIdsTheWriterMustEcho(t *testing.T) {
	block := skeletonBlock(samplePlan(), nil)
	for _, id := range []string{"c1", "c2"} {
		if !strings.Contains(block, id) {
			t.Fatalf("the skeleton never shows concept id %q, so the writer can only answer with the term it was shown:\n%s", id, block)
		}
	}
}

func TestTheWriterIsToldTheRelationDispositionSchema(t *testing.T) {
	text, err := prompts.Loader{}.Text(writePromptFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"relations", "not_reached", "reported view"} {
		if !strings.Contains(text, want) {
			t.Fatalf("write prompt missing %q", want)
		}
	}
}

func TestTheLegacyRelationStatusMapStillCounts(t *testing.T) {
	plan := samplePlan()
	legacy := `{"summary":"Value and labour connect [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value and labour connect [11]."],"evidence":[[11]]}],"open_questions":[],"relation_status":{"c1->c2":"confirmed"}}`
	draft, err := parseDraft(legacy)
	if err != nil {
		t.Fatalf("parseDraft: %v", err)
	}
	if len(draft.Relations) != 1 || draft.Relations[0].Status != report.RelationConfirmed {
		t.Fatalf("relations = %+v, want the legacy map accepted", draft.Relations)
	}
	_ = plan
}
