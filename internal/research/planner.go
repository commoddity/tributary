package research

import (
	"context"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
)

const planPromptFile = "research_plan.prompt"

// DraftPlan asks the utility model for a plan, validates it, and retries once
// when the first draft is invalid. It reads facet names so the skeleton can
// use the corpus vocabulary. It does not search. Retrieval waits for approval.
func DraftPlan(ctx context.Context, m model.Model, loader prompts.Loader, facets search.Facets, question, method string, methods []string) (Plan, error) {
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
	prompt := text + "\n\nQuestion:\n" + question + "\nMethod: " + method + "\nTopics:\n" + facetLines(facets)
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
		Messages:  []model.Message{{Role: "user", Content: prompt}},
		MaxTokens: 8000,
		Role:      model.RoleUtility,
	})
	if err != nil {
		return Plan{}, err
	}
	// A reasoning model can spend the whole budget thinking and return no text
	// at all. Say that, rather than reporting a JSON error for an empty string.
	if strings.TrimSpace(resp.Text) == "" {
		return Plan{}, fmt.Errorf("research: the model returned no text (finish reason %q); raise the output budget", resp.FinishReason)
	}
	return ParsePlan(resp.Text, methods)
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
