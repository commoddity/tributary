package research

import "testing"

func TestLegitimateFollowUpsStillPass(t *testing.T) {
	parents := map[string]*Continuation{
		"anti-terror": {
			Question: "What happened to civil liberties in countries that adopted anti-terror laws originally written for a different conflict?",
			Works:    []string{"UN demands answers from UK on terror law abuse"},
		},
		"single work": {
			Question: "How does the novel argue that reform from within cannot succeed?",
			Works:    []string{"The Social Cancer"},
		},
		"short question": {
			Question: "How did detention change?",
		},
	}

	cases := []struct {
		parent string
		name   string
		plan   Plan
	}{
		{
			parent: "anti-terror",
			name:   "asks which mechanisms moved the powers",
			plan: Plan{Version: "v1", SubQuestions: []SubQuestion{{
				ID: "sq1", Text: "What mechanisms let anti-terror powers migrate to protest policing?",
				Queries: []string{"anti-terror powers protest policing mechanism"},
			}}},
		},
		{
			parent: "anti-terror",
			name:   "asks about courts and oversight",
			plan: Plan{Version: "v1", SubQuestions: []SubQuestion{{
				ID: "sq1", Text: "Which courts reviewed anti-terror detention and what did they find?",
				Queries: []string{"anti-terror detention court review"},
			}}},
		},
		{
			parent: "single work",
			name:   "asks about a character",
			plan: Plan{Version: "v1", SubQuestions: []SubQuestion{{
				ID: "sq1", Text: "How does the novel use Crisostomo to test reform?",
				Queries: []string{"novel Crisostomo reform"},
			}}},
		},
		{
			parent: "short question",
			name:   "asks about a period",
			plan: Plan{Version: "v1", SubQuestions: []SubQuestion{{
				ID: "sq1", Text: "How did detention change after the statute was amended?",
				Queries: []string{"detention change amended statute"},
			}}},
		},
	}

	for _, c := range cases {
		t.Run(c.parent+"/"+c.name, func(t *testing.T) {
			parent := parents[c.parent]
			if shared := sharedQuestionWords(c.plan, parent); len(shared) == 0 {
				t.Fatalf("fixture is wrong: no shared words at all, shared %v", shared)
			}
			if !keepsParentSubject(c.plan, parent) {
				t.Fatalf("a legitimate follow-up was refused; shared %v", sharedQuestionWords(c.plan, parent))
			}
		})
	}
}
