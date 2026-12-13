package research

import (
	"testing"
)

func TestASurveyOrdersItsSectionsByTheReadersSubQuestions(t *testing.T) {
	answer := `{"summary":"It was read both ways [11].","sections":[
		{"sub_question_id":"q2","title":"The revision","paragraphs":["It revised the term [11]."],"evidence":[[11]]},
		{"sub_question_id":"q1","title":"The first use","paragraphs":["It introduced the term [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), samplePlan())
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	ids := sectionIDs(rep)
	if len(ids) != 2 || ids[0] != "q1" || ids[1] != "q2" {
		t.Fatalf("a survey's sections do not follow the reader's order: %+v", ids)
	}
	for _, section := range rep.Sections {
		if section.ID == "" {
			t.Fatalf("a survey section lost its sub-question id: %+v", rep.Sections)
		}
	}
}

func TestASurveyWithNoDeclaredShapeIsNotRejected(t *testing.T) {
	answer := `{"summary":"It was read [11].","sections":[
		{"sub_question_id":"q1","title":"One line","paragraphs":["It read this way [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	if _, err := runWrite(t, shapeService(answer), samplePlan()); err != nil {
		t.Fatalf("a plain survey was rejected: %v", err)
	}
}

func TestAComparisonOrdersItsSectionsByThePlansWorks(t *testing.T) {
	answer := `{"summary":"They differ [11].","sections":[
		{"work":"Economic Development","title":"The other side","paragraphs":["It argues that [11]."],"evidence":[[11]]},
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), comparisonPlan())
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	ids := sectionIDs(rep)
	if len(ids) != 2 || ids[0] != "A Study of Uneven Growth" || ids[1] != "Economic Development" {
		t.Fatalf("the comparison does not follow the plan's work order: %+v", ids)
	}
}
