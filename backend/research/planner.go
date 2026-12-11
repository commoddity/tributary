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

// DraftPlan asks the utility model for a plan, validates it, and retries once
// when the first draft is invalid. It reads facet names so the skeleton can
// use the corpus vocabulary. It does not search. Retrieval waits for approval.
func DraftPlan(ctx context.Context, m model.Model, loader prompts.Loader, facets search.Facets, question, method string, methods []string, focusWorks []string) (Plan, error) {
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
	prompt := text + "\n\nQuestion:\n" + question + "\nMethod: " + method +
		"\nWhat the library holds:\n" + facetLines(facets)
	// Works the reader pinned are part of the question, not a suggestion: the plan
	// must name them, or a follow-up answers something else and there is no checkpoint
	// to catch it.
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
		Messages: []model.Message{{Role: "user", Content: prompt}},
		// A plan naming several works needs room for a concept per work, a relation per pair
		// and a gloss on each. At 12,000 a question about the Gaza war and a second source ran
		// out mid-object, the retry landed in awaiting_review, and the question was lost. The
		// plan is the cheapest call in a job, so the budget is generous on purpose: a truncated
		// plan wastes the whole harvest.
		MaxTokens: 24_000,
		Role:      model.RoleUtility,
		// A structured caller: the answer is one JSON object, and ParsePlan
		// decides whether the shape is usable. Without this the chat length
		// floor rejected a valid plan whenever the model answered tersely, and
		// reported it as "near-empty answer" — the same trap the writer hit.
		AllowShort: true,
	})
	if err != nil {
		return Plan{}, err
	}
	// A reasoning model can spend the whole budget thinking and return no text
	// at all. Say that, rather than reporting a JSON error for an empty string.
	if strings.TrimSpace(resp.Text) == "" {
		return Plan{}, fmt.Errorf("research: the model returned no text (finish reason %q); raise the output budget", resp.FinishReason)
	}
	// A truncated object is a budget problem, not a malformed answer, and saying
	// so is the difference between "raise the limit" and a hunt for a parser bug.
	if resp.FinishReason == "length" && !strings.HasSuffix(strings.TrimSpace(resp.Text), "}") {
		return Plan{}, fmt.Errorf("research: the plan was cut off at the output budget (finish reason %q); raise it", resp.FinishReason)
	}
	return ParsePlan(resp.Text, methods)
}

// revisePlanPromptFile is the instruction for applying a spoken change to a
// plan a person has already read.
const revisePlanPromptFile = "research_revise_plan.prompt"

// RevisePlan applies one stated change to a plan. The model returns the whole
// plan; Validate then checks it, so a reply cannot produce a plan the planner
// itself would have been refused. The stored version is kept, so the
// checkpoint's stale-write guard still compares against what the reader saw.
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
		Messages:  []model.Message{{Role: "user", Content: prompt}},
		MaxTokens: 8_000,
		Role:      model.RoleUtility,
		// Structured, like the draft: the same length floor rejected valid
		// revisions for being terse.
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
	// Kinds decide what a plan may ask for. Measured: the planner requested "what criteria
	// do historians of political thought use" for a question whose corpus holds two primary
	// texts and no reception studies, because it was told the corpus's topics and sources
	// but never that it records books rather than commentary about them.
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
