package research

import (
	"context"
	"fmt"
	"strings"

	"encoding/json"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

const planPromptFile = "research_plan.prompt"

// Continuation is the finished report a follow-up extends, as the planner needs
// it: a follow-up says "these restrictions" and only the parent says which ones.
type Continuation struct {
	Question string
	// Summary is the parent's own summary, clipped: it is the antecedent of
	// whatever the follow-up names without spelling out.
	Summary string
	// Works are the titles the parent cited, in citation order. They keep the
	// new search inside the literature the earlier report actually read.
	Works []string
}

// continuationBlock is the prompt section that answers "what does 'these' mean".
func continuationBlock(c *Continuation) string {
	if c == nil || strings.TrimSpace(c.Question) == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nThis turn continues a finished report, so the question is about that report.\n")
	b.WriteString("The earlier question was: ")
	b.WriteString(strings.TrimSpace(c.Question))
	b.WriteString("\n")
	if summary := strings.TrimSpace(c.Summary); summary != "" {
		b.WriteString("That report concluded: ")
		b.WriteString(clip(summary, 1200))
		b.WriteString("\n")
	}
	if len(c.Works) > 0 {
		b.WriteString("It cited these works: ")
		b.WriteString(strings.Join(c.Works, "; "))
		b.WriteString("\n")
	}
	b.WriteString("A pronoun or a bare noun in the new question refers to that subject, not to the corpus at large. " +
		"Write each sub-question so it can be answered without the earlier report: spell out what \"these\", \"such\" and \"that\" stand for, " +
		"and keep the search inside the earlier report's subject and works.")
	return b.String()
}

// DraftPlan asks the utility model for a plan, validates it, and retries once
// when the first draft is invalid. It reads facet names so the skeleton can
// use the corpus vocabulary. It does not search. Retrieval waits for approval.
func DraftPlan(ctx context.Context, m model.Model, loader prompts.Loader, facets search.Facets, question, method string, methods []string, focusWorks []string, parent *Continuation) (Plan, error) {
	if strings.TrimSpace(question) == "" || utf8Len(question) > maxQuestionRunes {
		return Plan{}, fmt.Errorf("research: question length")
	}
	if !contains(methods, method) {
		return Plan{}, fmt.Errorf("research: unknown method %q", method)
	}
	text, err := loader.Text(planPromptFile)
	if err != nil {
		return Plan{}, err
	}
	version, err := loader.Version(planPromptFile)
	if err != nil {
		return Plan{}, err
	}
	prompt := text + continuationBlock(parent) + "\n\nQuestion:\n" + question + "\nMethod: " + method +
		"\nWhat the library holds:\n" + facetLines(facets)
	if len(focusWorks) > 0 {
		prompt += "\nThe reader asked to read these works, so the plan must name them:\n- " +
			strings.Join(focusWorks, "\n- ")
	}
	plan, err := completePlan(ctx, m, prompt, methods)
	if err == nil {
		plan.Version = version
		return plan, nil
	}
	retry := prompt + "\n\nThe previous draft was rejected: " + err.Error() + "\nReturn a corrected JSON object."
	plan, err = completePlan(ctx, m, retry, methods)
	if err != nil {
		return Plan{}, err
	}
	plan.Version = version
	return plan, nil
}

func completePlan(ctx context.Context, m model.Model, prompt string, methods []string) (Plan, error) {
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages:   []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:  24_000,
		Role:       model.RoleUtility,
		AllowShort: true,
	})
	if err != nil {
		return Plan{}, err
	}
	if strings.TrimSpace(resp.Text) == "" {
		return Plan{}, fmt.Errorf("research: the model returned no text (finish reason %q); raise the output budget", resp.FinishReason)
	}
	if resp.FinishReason == "length" && !strings.HasSuffix(strings.TrimSpace(resp.Text), "}") {
		return Plan{}, fmt.Errorf("research: the plan was cut off at the output budget (finish reason %q); raise it", resp.FinishReason)
	}
	return ParsePlan(resp.Text, methods)
}

// revisePlanPromptFile is the instruction for applying a spoken change to a
// plan a person has already read.
const revisePlanPromptFile = "research_revise_plan.prompt"

func RevisePlan(ctx context.Context, m model.Model, loader prompts.Loader, current Plan, instruction string, methods []string) (Plan, error) {
	if m == nil {
		return Plan{}, fmt.Errorf("research: model not configured")
	}
	text, err := loader.Text(revisePlanPromptFile)
	if err != nil {
		return Plan{}, err
	}
	raw, err := json.Marshal(current)
	if err != nil {
		return Plan{}, err
	}
	prompt := text + "\n\nCurrent plan:\n" + string(raw) + "\n\nWhat they want changed:\n" + instruction
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages:   []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:  8_000,
		Role:       model.RoleUtility,
		AllowShort: true,
	})
	if err != nil {
		return Plan{}, err
	}
	if strings.TrimSpace(resp.Text) == "" {
		return Plan{}, fmt.Errorf("research: the model returned no text (finish reason %q)", resp.FinishReason)
	}
	revised, err := ParsePlan(resp.Text, methods)
	if err != nil {
		return Plan{}, err
	}
	revised.Version = current.Version
	return revised, nil
}

func facetLines(facets search.Facets) string {
	var b strings.Builder
	for _, topic := range facets.Topics {
		b.WriteString("- ")
		b.WriteString(topic.Name)
		b.WriteByte('\n')
	}
	for _, source := range facets.Sources {
		b.WriteString("- ")
		b.WriteString(source.Name)
		b.WriteByte('\n')
	}
	if len(facets.Kinds) > 0 {
		b.WriteString("\nWhat the library holds, by kind:\n")
		for _, k := range facets.Kinds {
			fmt.Fprintf(&b, "- %s: %d\n", k.Kind, k.Count)
		}
	}
	if b.Len() == 0 {
		return "(none)\n"
	}
	return b.String()
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
