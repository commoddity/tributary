package research

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

type recordingReports struct {
	saved []report.Report
}

func (r *recordingReports) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Study of Uneven Growth", SourceName: "Example Press", Quote: "It happened."},
	}, nil
}

func (r *recordingReports) SaveReport(_ context.Context, _ uuid.UUID, _ int, rep report.Report, _, _ string) error {
	r.saved = append(r.saved, rep)
	return nil
}

func (r *recordingReports) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func TestTheWriterIsNotSentThePlansWorksAsArgument(t *testing.T) {
	withWork := samplePlan()
	withWork.Concepts = append(withWork.Concepts, Concept{
		ID: "w1", Term: "A Study of Uneven Growth", Kind: "work",
	})
	block := skeletonBlock(withWork, nil)
	if strings.Contains(block, "A Study of Uneven Growth") {
		t.Fatalf("a work reached the argument block, where it reads as something to argue about:\n%s", block)
	}
}
func TestARejectedShapeIsNotStored(t *testing.T) {
	wrong := `{"summary":"They differ [11].","sections":[
		{"sub_question_id":"q1","title":"What one says","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	model := &scriptModel{texts: []string{wrong, wrong}}
	model.repeat = wrong
	reports := &recordingReports{}
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: "compare-sources", State: string(Writing),
	}
	deps := WriteDeps{Model: model, Loader: prompts.Loader{}, Store: reports}
	if _, err := Write(context.Background(), job, comparisonPlan(), 1, deps); !errors.Is(err, ErrWrongShape) {
		t.Fatalf("err = %v, want ErrWrongShape", err)
	}
	if len(reports.saved) != 0 {
		t.Fatalf("a wrongly shaped report reached the store: %+v", reports.saved)
	}
}

func TestCoverageCountsATermInsideALongerWordBecauseAMissedGapIsWorseThanAWastedRound(t *testing.T) {
	rep := reportWithProse("Labouring and valueless things appear here.")
	if gaps := skeletonGaps(samplePlan(), rep); len(gaps) != 0 {
		t.Fatalf("a term inside a longer word was not counted: %+v", gaps)
	}
}

func TestAReportThatNamesATermsWordsSeparatelyButNeverTheTermIsStillAGap(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "c1", Term: "economic extraction", Kind: "concept"},
		{ID: "c2", Term: "social contract", Kind: "concept"},
	}
	plan.Relations = []Relation{{From: "c1", To: "c2", Relation: "determines", Why: "Rents buy consent."}}
	rep := reportWithProse(
		"The sources disagree about extraction, and about contract, and settle neither.",
	)
	gaps := skeletonGaps(plan, rep)
	if len(gaps) == 0 {
		t.Fatal("'extraction' and 'contract' apart counted as naming the plan's two terms; " +
			"a loosened match would pass a report that never makes the argument")
	}
}

func reviewJobWithPlan(t *testing.T) store.ResearchJob {
	t.Helper()
	plan, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	return store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, Plan: plan}
}

func TestASkeletonGapReachesTheVerdictAndNotOnlyTheReviewersOwnList(t *testing.T) {
	sink, trace := newTraceSink()
	svc := &Service{
		Writer: WriteDeps{
			Model:  &reviewModel{reply: `{"unsupported":[],"gaps":[]}`},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		Trace: trace,
	}

	step, err := svc.reviewStep(context.Background(), reviewJobWithPlan(t))
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	record, ok := sink.first("review_verdict")
	if !ok {
		t.Fatalf("trace = %v, want a review_verdict row", sink.kinds())
	}
	recorded, _ := tracePayloadOf(t, record)["draft_notes"].([]any)
	joined := ""
	for _, gap := range recorded {
		text, _ := gap.(string)
		joined += text + "\n"
	}
	if !strings.Contains(joined, "presupposes") {
		t.Fatalf("the verdict recorded %q, want the plan's unanswered relation: a gap the trace omits "+
			"cannot be told from a review that found nothing", joined)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: an unaddressed arrow is a drafting defect, so a search "+
			"cannot find the answer", step.Next)
	}
}

func TestALastRoundSkeletonGapIsRecordedRatherThanFinishingAsACleanReview(t *testing.T) {
	sink, trace := newTraceSink()
	svc := &Service{
		Writer: WriteDeps{
			Model:  &reviewModel{reply: `{"unsupported":[],"gaps":[]}`},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		Trace: trace,
	}
	job := reviewJobWithPlan(t)
	job.ReviewRounds = 2

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: the round cap is spent", step.Next)
	}
	if step.Reason != "review_gaps_unresolved" {
		t.Fatalf("reason = %q, want review_gaps_unresolved: a report that never named a "+
			"declared relation's terms left the last round as if the review were clean", step.Reason)
	}
	record, ok := sink.first("review_verdict")
	if !ok {
		t.Fatalf("trace = %v, want a review_verdict row", sink.kinds())
	}
	if left, _ := tracePayloadOf(t, record)["unresolved"].([]any); len(left) == 0 {
		t.Fatal("the verdict recorded no unresolved gap on the round it stopped at")
	}
}

func TestAReportThatStopsAtTheRoundCapTellsTheReader(t *testing.T) {
	_, trace := newTraceSink()
	turns := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Writer: WriteDeps{
			Model:  &reviewModel{reply: `{"unsupported":[],"gaps":[]}`},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		Trace: trace, Conversations: turns,
	}
	job := reviewJobWithPlan(t)
	job.ReviewRounds = 2

	if _, err := svc.reviewStep(context.Background(), job); err != nil {
		t.Fatalf("reviewStep: %v", err)
	}

	var said string
	for _, turn := range turns.turns {
		if turn.Kind == store.MessageKindResearchProgress {
			said = turn.Content
		}
	}
	if said == "" {
		t.Fatal("the thread said nothing: a report that finished with open gaps read as a clean review")
	}
	if !strings.Contains(said, "Still open") {
		t.Fatalf("the sentence does not name what is left: %q", said)
	}
	if !strings.Contains(said, "two review rounds") {
		t.Fatalf("the sentence does not say why it stopped: %q", said)
	}
}

func TestAnUnresolvedSentenceNamesAtMostThreeGaps(t *testing.T) {
	gaps := []string{"one", "two", "three", "four", "five"}
	said := UnresolvedSentence(gaps)
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(said, want) {
			t.Fatalf("the sentence drops %q: %s", want, said)
		}
	}
	for _, unwanted := range []string{"four", "five"} {
		if strings.Contains(said, unwanted) {
			t.Fatalf("the sentence lists %q past the third: %s", unwanted, said)
		}
	}
	if !strings.Contains(said, "and 2 more") {
		t.Fatalf("the sentence does not count the rest: %s", said)
	}
}

func TestAnUnresolvedSentenceDoesNotPromiseASearch(t *testing.T) {
	said := UnresolvedSentence([]string{"a claim the evidence does not carry"})
	for _, wrong := range []string{"searched again", "search again", "will search"} {
		if strings.Contains(said, wrong) {
			t.Fatalf("the sentence says %q, but the list mixes gaps a search could fill with "+
				"drafting faults a rewrite would fix: %s", wrong, said)
		}
	}
	if !strings.Contains(said, "still had work to do") {
		t.Fatalf("the sentence does not say the review had work left: %s", said)
	}
}
