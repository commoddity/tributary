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
	"github.com/commoddity/tributary/backend/search"
)

func TestF12Proof_parentExpansionReachesHarvestAndWriter(t *testing.T) {
	parent := "The parent section opens the argument and carries the qualification the writer needs to state. " +
		strings.Repeat("The surrounding section develops the claim in full. ", 60)
	if len(parent) <= 2000 {
		t.Fatalf("proof fixture is %d chars, want over the old clip", len(parent))
	}
	row := store.EvidenceRow{
		ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "short harvest quote",
	}

	writer := &requestModel{text: `{"summary":"It argues [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["It argues [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	plan := samplePlan()
	plan.SubQuestions = []SubQuestion{{ID: "q1", Text: "q"}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, plan, 1, WriteDeps{
		Model: writer, Loader: prompts.Loader{},
		Store:       &reportMem{rows: []store.EvidenceRow{row}},
		PassageText: func(context.Context, int64) (string, bool) { return parent, true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.Contains(writer.req.Messages[0].Content, parent) {
		t.Fatal("the writer prompt does not carry the expanded parent passage")
	}
	if strings.Contains(writer.req.Messages[0].Content, "(clipped)") {
		t.Fatal("the writer prompt still clips the expanded passage")
	}
	if len(rep.Sources) != 1 || rep.Sources[0].Quote != parent {
		t.Fatalf("stored citation quote is not the unclipped writer passage")
	}
}

func TestF12Proof_parentExpansionReachesHarvestRead(t *testing.T) {
	parent := "The parent section carries the surrounding argument. " +
		strings.Repeat("The surrounding section develops the claim in full. ", 60)
	const chunkText = "short harvest quote"
	hit := search.Hit{ChunkIDs: []int64{11}, DocumentID: 1, Title: "A Work", Passage: chunkText}
	retriever := &expandRetriever{
		fakeRetriever: fakeRetriever{hits: []search.Hit{hit}},
		units:         map[int64]string{11: chunkText + " " + parent},
	}
	fake := &scriptModel{texts: []string{`[11]`, `[{"chunk_id":11,"quote":"short harvest quote","note":"n"}]`}, keepAllPrompts: true}
	mem := newEvidenceMem()
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if result.Evidence == 0 {
		t.Fatal("the harvest kept no evidence")
	}
	if !promptContains(fake.allPrompts, parent) {
		t.Fatal("the harvest read prompt does not carry the expanded parent passage")
	}
}

func TestF12Proof_syntheticVocabularySeedsThePlanOnlyWhenEnabled(t *testing.T) {
	doc := store.VocabularyDocument{
		Terms: []store.VocabularyTerm{{
			Slug: "zephyr", Term: "Zephyr", Kind: "concept",
			Senses: []store.VocabularySense{
				{Label: "gentle breeze", Gloss: "mild wind", Sense: "a mild westward wind", Period: "ancient"},
				{Label: "swift wind", Gloss: "strong gust", Sense: "a strong cold crosswind"},
			},
		}},
		Relations: []store.VocabularyRelation{{From: "zephyr", Predicate: "mediates", To: "halcyon", Why: "the wind marks the quiet era"}},
	}
	seeded := samplePlan()
	seeded.Concepts = []Concept{
		{ID: "c1", Term: "Zephyr", Kind: "concept", Sense: "a mild westward wind", Gloss: "mild wind"},
		{ID: "c2", Term: "Zephyr", Kind: "concept", Sense: "a strong cold crosswind", Gloss: "strong gust"},
	}
	seeded.Relations = nil
	raw, err := json.Marshal(seeded)
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(raw)}}
	plan, err := DraftPlanScoped(context.Background(), fake, prompts.Loader{}, search.Facets{}, "What did Zephyr mean?",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), doc.Candidates())
	if err != nil {
		t.Fatalf("draft plan: %v", err)
	}
	if !strings.Contains(fake.last, "Vocabulary candidates") || !strings.Contains(fake.last, "Zephyr") {
		t.Fatalf("the synthetic vocabulary did not seed the planner prompt")
	}
	if len(plan.Concepts) != 2 {
		t.Fatalf("sense split produced %d concepts, want 2", len(plan.Concepts))
	}
}

func TestF12Proof_laterNarrowerHarvestQuoteKeepsEarlierSpan(t *testing.T) {
	passage := "The river rises in spring. A later sentence records that the river falls in autumn."
	mem := newEvidenceMem()
	deps := HarvestDeps{Loader: prompts.Loader{}, Store: mem}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	sub := SubQuestion{ID: "sq1", Text: "what happened"}
	hit := search.Hit{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: passage}
	if _, _, _, err := readAndStore(context.Background(), withRead(deps, `[{"chunk_id":7,"quote":"The river rises in spring. A later sentence records that the river falls in autumn.","note":"both"}]`),
		"base", job, sub, "literature-review", nil, []search.Hit{hit}, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := readAndStore(context.Background(), withRead(deps, `[{"chunk_id":7,"quote":"The river rises in spring.","note":"spring only"}]`),
		"base", job, sub, "literature-review", nil, []search.Hit{hit}, 2); err != nil {
		t.Fatal(err)
	}
	if len(mem.saved) != 1 || !strings.Contains(mem.saved[0].Quote, "falls in autumn") {
		t.Fatalf("stored quote = %+v, want the earlier wider span kept", mem.saved)
	}
}

func TestF12Proof_reviewerReadsTheSameUnclippedPassage(t *testing.T) {
	parent := "The parent passage carries the qualification the reviewer must check. " +
		strings.Repeat("The surrounding section develops the claim in full. ", 60)
	reviewer := &requestModel{text: `{"unsupported":[],"gaps":[]}`}
	rep := report.Report{Question: "q"}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	deps := WriteDeps{
		Model: reviewer, Loader: prompts.Loader{},
		Store:       &reviewStore{rep: rep, rows: []store.EvidenceRow{{ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "short"}}},
		PassageText: func(context.Context, int64) (string, bool) { return parent, true },
	}
	if _, err := Review(context.Background(), job, Plan{SubQuestions: []SubQuestion{{ID: "q1", Text: "q"}}}, rep, deps); err != nil {
		t.Fatalf("Review: %v", err)
	}
	if !strings.Contains(reviewer.req.Messages[0].Content, parent) {
		t.Fatal("the reviewer prompt does not carry the expanded parent passage")
	}
	if strings.Contains(reviewer.req.Messages[0].Content, "(clipped)") {
		t.Fatal("the reviewer prompt still clips the expanded passage")
	}
}

func TestF12Proof_checkpointGatesWritingAndCarriesCoverage(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: "The river rises in spring and falls in autumn."},
	}}
	mem := newEvidenceMem()
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		PostHarvestCheckpoint: true,
		Harvest: HarvestDeps{
			Retriever: retriever,
			Model:     &scriptModel{texts: []string{`[7]`, `[{"chunk_id":7,"quote":"rises in spring","note":"the seasonal claim"}]`}},
			Loader:    prompts.Loader{},
			Store:     mem,
			Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		},
	}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review", Plan: raw}
	step, err := svc.harvestStep(context.Background(), job)
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next != AwaitingReview || step.Checkpoint != store.CheckpointPostHarvest {
		t.Fatalf("step Next=%s Checkpoint=%q, want awaiting_review/post_harvest", step.Next, step.Checkpoint)
	}
	paused := job
	paused.Checkpoint = store.CheckpointPostHarvest
	coverage := svc.coverageFor(context.Background(), paused)
	if coverage == nil || len(coverage.SubQuestions) == 0 {
		t.Fatal("no coverage built at the post-harvest pause")
	}
	first := coverage.SubQuestions[0]
	if len(first.Quotes) == 0 || first.Quotes[0] != "rises in spring" {
		t.Fatalf("coverage is missing the kept quote: %+v", first.Quotes)
	}
	if len(first.Notes) == 0 || first.Notes[0] != "the seasonal claim" {
		t.Fatalf("coverage is missing the harvest note: %+v", first.Notes)
	}
	if svc.postHarvestPauses(store.ResearchJob{Method: "literature-review", FollowUpOf: uuid.New()}) {
		t.Fatal("a follow-up entered the post-harvest checkpoint")
	}
	if svc.postHarvestPauses(store.ResearchJob{Method: simpleRetrievalMethod}) {
		t.Fatal("simple retrieval entered the post-harvest checkpoint")
	}
}

func TestF12Proof_relationsAndTensionsRouteEndToEnd(t *testing.T) {
	relations := &requestModel{text: `{"summary":"It connects [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["It connects [11]."],"evidence":[[11]]}],"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"not_reached","evidence":[11],"note":"no passage states the predicate"}],"open_questions":[]}`}
	plan := samplePlan()
	plan.SubQuestions = []SubQuestion{{ID: "q1", Text: "q"}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q", Method: "literature-review"}, plan, 1, WriteDeps{
		Model: relations, Loader: prompts.Loader{},
		Store: &reportMem{rows: []store.EvidenceRow{{ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "A statement of the relation."}}},
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(rep.RelationDispositions) != 1 || rep.RelationDispositions[0].Status != report.RelationNotReached {
		t.Fatalf("relation dispositions = %+v, want one not_reached", rep.RelationDispositions)
	}
	if !strings.Contains(strings.Join(rep.OpenQuestions, "\n"), "presupposes") {
		t.Fatalf("unreached relation did not land in open questions: %+v", rep.OpenQuestions)
	}

	svc, _ := reviewStepService(t, `{"unsupported":[],"gaps":[],"tensions":[{"claim":"later stage supplants the mechanism","needs_evidence":true,"chunk_ids":[7,9]}]}`)
	step, err := svc.reviewStep(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, ReviewRounds: 0})
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting {
		t.Fatalf("tension needing new evidence routed to %v, want harvesting", step.Next)
	}
}

func TestF12Proof_contradictionIntegrityAndMarkerDedupe(t *testing.T) {
	c := newCiter(map[int64]report.Source{
		1: {ChunkID: 1, Title: "A Commentary", Authors: []string{"A Commentator"}, Quote: "The commentator reports that labour is prior to value."},
		2: {ChunkID: 2, Title: "Another Work", Authors: []string{"Another Author"}, Quote: "Value does not need labour."},
	})
	if _, ok := buildContradiction(c, draftContradiction{
		ClaimA: "According to a commentary, labour is prior to value.", ClaimB: "Value does not need labour.",
		EvidenceA: []int64{1}, EvidenceB: []int64{2}, Note: "They disagree.",
	}); ok {
		t.Fatal("a reported-speech contradiction side was stored")
	}

	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "The river rises."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "The river falls."},
	}
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Sections = append(draft.Sections, draftSection{
		SubQuestionID: "q1", Title: "Early use",
		Paragraphs: []string{"The river rises in spring [11]. The river falls in autumn [11]. A second passage says so too [12]."},
		Evidence:   [][]int64{{11, 11, 12}},
	})
	reportOut, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, samplePlan(), draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(reportOut.Sections) != 1 || strings.Contains(reportOut.Sections[0].Blocks[0].Text, "autumn [1]") {
		t.Fatalf("a repeated literature-review marker survived on the next sentence: %+v", reportOut.Sections)
	}
}

func TestF12Proof_sufficiencyAndGapRounds(t *testing.T) {
	thin, reason := sufficiencyFor(SubQuestion{ID: "q1", Text: "What did the group hold?"}, []evidenceItem{
		{ChunkID: 7, Quote: "The scholar reports that the group believed the river belonged to the public."},
	}, 1, nil, []string{"Other Author"})
	if thin {
		t.Fatal("reported speech only made a sub-question sufficient")
	}
	if reason == "" {
		t.Fatal("an insufficient sub-question recorded no reason")
	}

	svc := gapTestService(`{"unsupported":[],"gaps":["no evidence covers the third sub-question"]}`, &ReviewCaps{GapRounds: 1, RewriteRounds: 1}, nil)
	step, err := svc.reviewStep(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "Q", BudgetUSD: 1.0, State: string(Reviewing)})
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting || step.Reason != reasonReviewGaps {
		t.Fatalf("review gap routed to %+v, want harvesting review_gaps", step)
	}
}
