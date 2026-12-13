// Whether a plan edit redrafts its arrows, and what the redraft is. An arrow is a derived
// claim, so it cannot outlive the plan; every assertion a plan makes counts, on save only.
package research

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// relationsPromptFile is the instruction for redrafting the arrows of a changed plan.
const relationsPromptFile = "research_plan_relations.prompt"

// relationsMaxTokens leaves a reasoning model room to think before it writes the object.
const relationsMaxTokens = 8_000

func ideasOf(plan Plan) []Concept {
	out := make([]Concept, 0, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		if !isSourceKind(concept.Kind) {
			out = append(out, concept)
		}
	}
	return out
}

func planChanged(stored, incoming Plan) bool {
	if len(stored.Concepts) != len(incoming.Concepts) {
		return true
	}
	byID := make(map[string]Concept, len(stored.Concepts))
	for _, concept := range stored.Concepts {
		byID[concept.ID] = concept
	}
	for _, next := range incoming.Concepts {
		prev, ok := byID[next.ID]
		if !ok {
			return true
		}
		if prev.Term != next.Term || prev.Sense != next.Sense || prev.Kind != next.Kind {
			return true
		}
	}
	if len(stored.SubQuestions) != len(incoming.SubQuestions) {
		return true
	}
	text := make(map[string]string, len(stored.SubQuestions))
	for _, sub := range stored.SubQuestions {
		text[sub.ID] = sub.Text
	}
	for _, sub := range incoming.SubQuestions {
		if before, ok := text[sub.ID]; !ok || before != sub.Text {
			return true
		}
	}
	return false
}

func rederiveRelations(ctx context.Context, m model.Model, loader prompts.Loader, question string, plan Plan) (Plan, error) {
	ideas := ideasOf(plan)
	if len(ideas) < 2 || m == nil {
		plan.Relations = nil
		return plan, nil
	}
	text, err := loader.Text(relationsPromptFile)
	if err != nil {
		return plan, err
	}
	var b strings.Builder
	for _, idea := range ideas {
		fmt.Fprintf(&b, "- id=%s %s", idea.ID, idea.Term)
		if kind := strings.TrimSpace(idea.Kind); kind != "" && kind != "concept" {
			fmt.Fprintf(&b, " (%s)", kind)
		}
		if sense := strings.TrimSpace(idea.Sense); sense != "" {
			fmt.Fprintf(&b, ": %s", sense)
		}
		b.WriteByte('\n')
	}
	prompt := text + "\n\nThe ideas, as the reader now has them:\n" + b.String() +
		"\nThe question: " + question
	if strings.TrimSpace(plan.Method) != "" {
		prompt += "\nMethod: " + plan.Method
	}
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages:  []model.Message{{Role: "user", Content: prompt}},
		MaxTokens: relationsMaxTokens, Role: model.RoleUtility,
		AllowShort: true, ReasoningEffort: model.ReasoningEffortLow,
	})
	if err != nil {
		return plan, err
	}
	body, err := jsonObject(resp.Text)
	if err != nil {
		return plan, fmt.Errorf("research: the relation rewrite returned no object (finish reason %q): %w%s",
			resp.FinishReason, err, clip(resp.Text, 300))
	}
	var answer struct {
		Relations []Relation `json:"relations"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return plan, fmt.Errorf("research: the relation rewrite is not JSON: %w", err)
	}
	known := make(map[string]bool, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		known[concept.ID] = true
	}
	kept := make([]Relation, 0, len(answer.Relations))
	for _, rel := range answer.Relations {
		rel.Relation = strings.TrimSpace(rel.Relation)
		rel.Why = clipRunes(strings.TrimSpace(rel.Why), maxWhyRunes)
		switch {
		case rel.From == rel.To:
			continue
		case !known[rel.From] || !known[rel.To]:
			continue
		case !slices.Contains(Relations, rel.Relation):
			continue
		case rel.Why == "":
			continue
		}
		kept = append(kept, rel)
		if len(kept) == maxRelations {
			break
		}
	}
	plan.Relations = kept
	return plan, nil
}
