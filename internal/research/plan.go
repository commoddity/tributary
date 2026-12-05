package research

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Relations is the only vocabulary a skeleton may use.
var Relations = []string{
	"contradicts", "mediates", "reproduces", "determines",
	"transforms_into", "presupposes", "expresses",
}

const (
	minSubQuestions  = 3
	maxSubQuestions  = 7
	maxQuestionRunes = 4000
	maxQueryRunes    = 500
)

// Plan is the object a person reviews before any passage is retrieved.
type Plan struct {
	Version      string        `json:"version"`
	Method       string        `json:"method"`
	SubQuestions []SubQuestion `json:"sub_questions"`
	Concepts     []Concept     `json:"concepts"`
	Relations    []Relation    `json:"relations"`
}

// SubQuestion is one line of inquiry and the queries harvest will run later.
type SubQuestion struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Queries []string `json:"queries"`
}

// Concept is one node. The same term may appear twice when the senses differ.
type Concept struct {
	ID     string `json:"id"`
	Term   string `json:"term"`
	Kind   string `json:"kind"`
	Period string `json:"period,omitempty"`
	Sense  string `json:"sense,omitempty"`
}

// Relation links two concept ids with a closed predicate.
type Relation struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Relation string `json:"relation"`
}

// Validate checks a plan against the method names the loader knows.
// It does not merge concepts that share a term.
func Validate(plan Plan, methods []string) error {
	if plan.Version == "" {
		return fmt.Errorf("research: plan version is empty")
	}
	if !slices.Contains(methods, plan.Method) {
		return fmt.Errorf("research: unknown method %q", plan.Method)
	}
	n := len(plan.SubQuestions)
	if n < minSubQuestions || n > maxSubQuestions {
		return fmt.Errorf("research: plan has %d sub-questions", n)
	}
	seenQ := map[string]bool{}
	for _, q := range plan.SubQuestions {
		if q.ID == "" || seenQ[q.ID] || strings.TrimSpace(q.Text) == "" {
			return fmt.Errorf("research: sub-question %q is invalid", q.ID)
		}
		seenQ[q.ID] = true
		if len(q.Queries) == 0 {
			return fmt.Errorf("research: sub-question %q has no query", q.ID)
		}
		for _, query := range q.Queries {
			if strings.TrimSpace(query) == "" || utf8.RuneCountInString(query) > maxQueryRunes {
				return fmt.Errorf("research: sub-question %q has an invalid query", q.ID)
			}
		}
	}
	ids := map[string]Concept{}
	senses := map[string]bool{}
	for _, c := range plan.Concepts {
		if c.ID == "" || strings.TrimSpace(c.Term) == "" {
			return fmt.Errorf("research: concept %q is invalid", c.ID)
		}
		if _, ok := ids[c.ID]; ok {
			return fmt.Errorf("research: duplicate concept id %q", c.ID)
		}
		key := c.Term + "\x00" + c.Sense
		if senses[key] {
			return fmt.Errorf("research: duplicate concept %q sense %q", c.Term, c.Sense)
		}
		senses[key] = true
		ids[c.ID] = c
	}
	for _, rel := range plan.Relations {
		if !slices.Contains(Relations, rel.Relation) {
			return fmt.Errorf("research: unknown relation %q", rel.Relation)
		}
		if _, ok := ids[rel.From]; !ok {
			return fmt.Errorf("research: relation from unknown concept %q", rel.From)
		}
		if _, ok := ids[rel.To]; !ok {
			return fmt.Errorf("research: relation to unknown concept %q", rel.To)
		}
	}
	return nil
}

// ParsePlan decodes model output and validates it. A model may wrap the object
// in a code fence or a sentence, so the object is located first; the harvest and
// writer parsers already do this, and requiring a bare response rejected every
// real plan while passing every scripted test.
func ParsePlan(raw string, methods []string) (Plan, error) {
	body, err := jsonObject(raw)
	if err != nil {
		return Plan{}, fmt.Errorf("research: plan json: %w", err)
	}
	var plan Plan
	if err := json.Unmarshal(body, &plan); err != nil {
		return Plan{}, fmt.Errorf("research: plan json: %w", err)
	}
	if err := Validate(plan, methods); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

// jsonObject returns the outermost {...} in text, ignoring any prose or code
// fence around it.
func jsonObject(text string) ([]byte, error) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, errors.New("no JSON object in the answer")
	}
	return []byte(text[start : end+1]), nil
}
