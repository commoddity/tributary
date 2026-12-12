package research

import (
	"testing"
)

func wideBibliographyParent() *Continuation {
	return &Continuation{
		Question: "What happened to civil liberties in countries that adopted anti-terror laws originally written for a different conflict?",
		Works: []string{
			"Why The Prairieland Nine Convictions Are a Warning to All Movements",
			"Volume 2, Issue 5: Pan-Africanism and the Alliance of the Sahel States",
			"Revealed: How Britain Weaponised Terrorism Laws Against Activists",
			"Chinese Canadians Organize For Democratic Rights and Against Modern Exclusion",
			"UN demands answers from UK on terror law abuse",
			"Former ambassador and Assange advocate Craig Murray detained under UK terror laws",
			"DC Uniparty kills House resolutions to end US emergency powers in Iraq, Syria, Libya and Yemen",
			"UK seeks to jail Palestine Action for 'terrorism' amid UK media blackout",
			"French MEP Rima Hassan targeted over Palestine solidarity post",
			"Civil Rights Are Being Destroyed Throughout The West In Service Of Israel",
			"As Genocide Unfolds, Chances of a Regional War Become Almost Unavoidable",
			"UK steps up war on whistleblower journalism with new National Security Act",
		},
	}
}

func sanctionsDriftPlan() Plan {
	return Plan{
		Version: "v1",
		Method:  "literature-review",
		SubQuestions: []SubQuestion{
			{ID: "sq1", Text: "What evidence does the literature offer for or against security-necessity claims in export controls on dual-use and strategic technologies?", Queries: []string{"export controls dual-use security necessity"}},
			{ID: "sq2", Text: "What positions does the corpus hold on whether independent evidence supports or refutes security-necessity claims for economic and financial sanctions?", Queries: []string{"sanctions security necessity evidence"}},
			{ID: "sq3", Text: "What evidence supports or refutes security-necessity claims for foreign investment screening?", Queries: []string{"investment screening security necessity"}},
		},
		Concepts: []Concept{
			{ID: "c1", Term: "export controls", Kind: "concept", Sense: "restrictions on dual-use goods"},
			{ID: "c2", Term: "economic sanctions", Kind: "concept", Sense: "coercive economic pressure"},
		},
	}
}

func TestAWideBibliographyDoesNotBuyADriftedPlan(t *testing.T) {
	parent := wideBibliographyParent()
	plan := sanctionsDriftPlan()

	shared := sharedSubjectWords(plan, parent)
	if len(shared) >= minSharedSubjectWords {
		t.Fatalf("the fixture no longer reproduces the defect: shared %v", shared)
	}
	if keepsParentSubject(plan, parent) {
		t.Fatalf("a sanctions plan passed as a follow-up of a counter-terror report; shared %v", shared)
	}
	if err := parentSubjectDrift(plan, parent); err == nil {
		t.Fatal("no drift error for a plan about another field")
	}
}

func TestAFunctionWordInACitedTitleIsNotASubject(t *testing.T) {
	for _, word := range []string{"against", "whether", "across", "between", "including"} {
		if got := subjectWords(word); len(got) != 0 {
			t.Fatalf("%q counted as a subject word: %v", word, got)
		}
	}
}

func TestAFollowUpMustShareTheQuestionsVocabulary(t *testing.T) {
	parent := &Continuation{
		Question: "How did anti-terror detention powers expand in Britain and India?",
		Works:    []string{"A Report on Something Else Entirely That Mentions Neither Power"},
	}
	onlyFromTitles := Plan{Version: "v1", SubQuestions: []SubQuestion{{
		ID: "sq1", Text: "What does the report on something else say about entirely separate matters?",
		Queries: []string{"report something else entirely"},
	}}}
	if keepsParentSubject(onlyFromTitles, parent) {
		t.Fatalf("a plan matching only the bibliography passed; shared %v", sharedSubjectWords(onlyFromTitles, parent))
	}
}
