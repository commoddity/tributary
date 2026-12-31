package research

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"encoding/json"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

const planPromptFile = "research_plan.prompt"

// Continuation is the finished report a follow-up extends, as the planner needs it.
type Continuation struct {
	Question string
	// Summary is the parent's own summary, clipped: it is the antecedent of
	// whatever the follow-up names without spelling out.
	Summary string
	Works   []string
}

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
	return DraftPlanScoped(ctx, m, loader, facets, question, method, methods, focusWorks, parent, store.DefaultScope(), skills.Sections{}, nil)
}

// DraftPlanScoped is DraftPlan with the job's stored scope and the method's own
// planning section, so the planner does not ask for material the harvest will not
// search and reads only the advice written for its stage.
func DraftPlanScoped(ctx context.Context, m model.Model, loader prompts.Loader, facets search.Facets, question, method string, methods []string, focusWorks []string, parent *Continuation, scope store.JobScope, sections skills.Sections, vocabulary []store.VocabularyCandidate) (Plan, error) {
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
	prompt := text + continuationBlock(parent) + VocabularyBlock(vocabulary) + "\n\nQuestion:\n" + question + "\nMethod: " + method +
		"\nWhat the library holds:\n" + facetLines(facets) + scopeSentence(scope)
	if strings.TrimSpace(sections.Plan) != "" {
		prompt += "\nHow this method wants the plan shaped:\n" + strings.TrimSpace(sections.Plan) + "\n"
	}
	if req, ok := skills.ShippedRequirements()[method]; ok && req.MinPeriods > 1 {
		prompt += fmt.Sprintf("\nThis plan is refused unless it declares at least %d concepts with `kind: period`, "+
			"because a timeline needs periods to order. Each period is one concept, and its term is what the "+
			"source states, not a date you infer.\n", req.MinPeriods)
	}
	if len(focusWorks) > 0 {
		prompt += "\nThe reader asked to read these works, so the plan must name them:\n- " +
			strings.Join(focusWorks, "\n- ") +
			"\nName each one as a work concept. This does not license several titles in one sub-question: name one and refer to the rest by count and kind, as the rule above asks.\n"
	}
	plan, err := completePlan(ctx, m, prompt, methods)
	if err == nil {
		if drift := parentSubjectDrift(plan, parent); drift != nil {
			err = drift
		}
	}
	if err == nil {
		plan.Version = version
		return plan, nil
	}
	if errors.Is(err, model.ErrSubjectKeyMissing) {
		return Plan{}, err
	}
	retry := prompt + "\n\n" + planRetryCorrection(err)
	plan, err = completePlan(ctx, m, retry, methods)
	if err != nil {
		return Plan{}, err
	}
	if drift := parentSubjectDrift(plan, parent); drift != nil {
		return Plan{}, drift
	}
	plan.Version = version
	return plan, nil
}

func planRetryCorrection(err error) string {
	correction := "The previous draft was rejected: " + err.Error() + "\nReturn a corrected JSON object."
	if err != nil && strings.Contains(err.Error(), "at least two works") {
		correction += "\nname the works you will compare, not only the person"
	}
	return correction
}

func completePlan(ctx context.Context, m model.Model, prompt string, methods []string) (Plan, error) {
	zero := 0.0
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages:    []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:   24_000,
		Role:        model.RoleUtility,
		AllowShort:  true,
		NoThinking:  true,
		Temperature: &zero,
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
	zero := 0.0
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages:    []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:   8_000,
		Role:        model.RoleUtility,
		AllowShort:  true,
		NoThinking:  true,
		Temperature: &zero,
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

func scopeSentence(scope store.JobScope) string {
	var parts []string
	if len(scope.Kinds) > 0 {
		parts = append(parts, "kinds "+strings.Join(scope.Kinds, ", "))
	}
	if !scope.IncludeJournalism {
		parts = append(parts, "news outlets excluded")
	}
	if scope.NewsMode == "only" {
		parts = append(parts, "news outlets only")
	}
	if scope.PublishedAfter != nil || scope.PublishedBefore != nil {
		bounds := "publication dates "
		if scope.PublishedAfter != nil {
			bounds += "from " + scope.PublishedAfter.UTC().Format("2006-01-02") + " "
		}
		if scope.PublishedBefore != nil {
			bounds += "to " + scope.PublishedBefore.UTC().Format("2006-01-02")
		}
		parts = append(parts, strings.TrimSpace(bounds))
	}
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nWhat this question may read, beyond the corpus inventory above: ")
	b.WriteString(strings.Join(parts, "; "))
	b.WriteString(". Plan only questions the harvest can answer from that material, and do not name a work outside it.\n")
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
