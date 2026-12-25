package research

import (
	"strings"
	"testing"
)

func timelinePlanWithPeriods(periods ...string) Plan {
	plan := samplePlan()
	plan.Method = "build-a-timeline"
	plan.Concepts = []Concept{
		{ID: "c1", Term: "extraction", Kind: "concept", Sense: "what drains the surplus", Gloss: "drains surplus"},
	}
	for i, period := range periods {
		plan.Concepts = append(plan.Concepts, Concept{
			ID: "p" + string(rune('1'+i)), Term: period, Kind: "period",
			Sense: "a formulation of the claim", Gloss: "a formulation",
		})
	}
	plan.Relations = nil
	return plan
}

func TestATimelineOrdersItsSectionsByThePlansPeriods(t *testing.T) {
	answer := `{"summary":"It changed [11].","sections":[
		{"period":"after independence","title":"Later","paragraphs":["It settled this way [11]."],"evidence":[[11]]},
		{"period":"before independence","title":"Earlier","paragraphs":["It started this way [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), timelinePlanWithPeriods("before independence", "after independence"))
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	ids := sectionIDs(rep)
	if len(ids) != 2 || ids[0] != "before independence" || ids[1] != "after independence" {
		t.Fatalf("the sections are not in the plan's period order: %+v", ids)
	}
}

func TestATimelineDraftThatMergesTwoPeriodsIsRepairedOnce(t *testing.T) {
	merged := `{"summary":"It changed [11].","sections":[
		{"period":"before independence","title":"Both periods","paragraphs":["It changed over time [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	svc := shapeService(merged, merged)
	svc.Model.(*scriptModel).repeat = merged

	if _, err := runWrite(t, svc, timelinePlanWithPeriods("before independence", "after independence")); err == nil {
		t.Fatal("a draft that stated two periods as one was stored")
	}
	if calls := svc.Model.(*scriptModel).calls; calls != 2 {
		t.Fatalf("the writer was called %d times, want one draft and one repair", calls)
	}
}

func TestATimelineSectionForAPeriodThePlanLacksIsRejected(t *testing.T) {
	answer := `{"summary":"It changed [11].","sections":[
		{"period":"before independence","title":"Earlier","paragraphs":["It started this way [11]."],"evidence":[[11]]},
		{"period":"after independence","title":"Later","paragraphs":["It settled this way [11]."],"evidence":[[11]]},
		{"period":"the middle years","title":"Invented","paragraphs":["Something [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	svc := shapeService(answer, answer)
	svc.Model.(*scriptModel).repeat = answer

	_, err := runWrite(t, svc, timelinePlanWithPeriods("before independence", "after independence"))
	if err == nil {
		t.Fatal("a section for a period the plan does not hold was stored")
	}
}

func TestATimelineNamesAPeriodWhoseSectionCarriedNoEvidenceAsOpen(t *testing.T) {
	answer := `{"summary":"It changed [11].","sections":[
		{"period":"before independence","title":"Earlier","paragraphs":["It started this way [11]."],"evidence":[[11]]},
		{"period":"after independence","title":"Later","paragraphs":["Nothing here [999]."],"evidence":[[999]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), timelinePlanWithPeriods("before independence", "after independence"))
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if len(rep.Sections) != 1 || rep.Sections[0].ID != "before independence" {
		t.Fatalf("sections = %+v, want only the period with evidence", rep.Sections)
	}
	if len(rep.OpenQuestions) != 1 || !strings.Contains(rep.OpenQuestions[0], "after independence") {
		t.Fatalf("open questions = %+v, want the missing period named", rep.OpenQuestions)
	}
	if !strings.Contains(rep.OpenQuestions[0], "The evidence holds no passage for the period") {
		t.Fatalf("open question = %q, want the canonical missing-period wording", rep.OpenQuestions[0])
	}
}
