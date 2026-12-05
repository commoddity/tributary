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
	// A plan is a checkpoint a person reads, not a database. A real run
	// produced fifteen concepts and twelve relations, which is why the review
	// screen read as a form. These caps keep the planner to what a question
	// actually turns on; anything it cannot state in these is not a plan a
	// person can check.
	maxConcepts  = 8
	maxRelations = 6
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
//
// The aliases are not decoration. The prompt asks for "the question text" and
// "search queries", and a real provider answers with `question` and
// `search_queries`; a scripted fake using the struct's own field names hid
// that, so every real plan decoded to empty sub-questions and failed
// validation with "sub-question is invalid".
type SubQuestion struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Queries []string `json:"queries"`
	// Rationale is why this line of inquiry is worth a sub-agent, in a
	// sentence a person can check. The queries stay server-side: they are
	// model instructions, and showing them made the checkpoint read as
	// technical noise rather than a plan.
	Rationale string `json:"rationale,omitempty"`
	// Scope is the work this sub-question is confined to, filled in at harvest
	// time from the plan's concepts. It is not part of the stored plan: it is
	// derived when the job runs, so it never drifts from the corpus.
	Scope string `json:"-"`
}

// UnmarshalJSON accepts `question`, `search_queries` and `why` as well as the
// canonical names.
func (s *SubQuestion) UnmarshalJSON(raw []byte) error {
	var alias struct {
		ID        string   `json:"id"`
		Text      string   `json:"text"`
		Question  string   `json:"question"`
		Queries   []string `json:"queries"`
		Search    []string `json:"search_queries"`
		Rationale string   `json:"rationale"`
		Why       string   `json:"why"`
	}
	if err := json.Unmarshal(raw, &alias); err != nil {
		return err
	}
	s.ID = alias.ID
	s.Text = firstNonEmpty(alias.Text, alias.Question)
	s.Rationale = firstNonEmpty(alias.Rationale, alias.Why)
	if len(alias.Queries) > 0 {
		s.Queries = alias.Queries
	} else {
		s.Queries = alias.Search
	}
	return nil
}

// Concept is one node. The same term may appear twice when the senses differ.
// `type` is accepted as a synonym for `kind`, for the same reason as above.
type Concept struct {
	ID     string `json:"id"`
	Term   string `json:"term"`
	Kind   string `json:"kind"`
	Period string `json:"period,omitempty"`
	Sense  string `json:"sense,omitempty"`
}

// UnmarshalJSON accepts `type` as well as `kind`.
func (c *Concept) UnmarshalJSON(raw []byte) error {
	var alias struct {
		ID     string `json:"id"`
		Term   string `json:"term"`
		Kind   string `json:"kind"`
		Type   string `json:"type"`
		Period string `json:"period"`
		Sense  string `json:"sense"`
	}
	if err := json.Unmarshal(raw, &alias); err != nil {
		return err
	}
	c.ID = alias.ID
	c.Term = alias.Term
	c.Kind = firstNonEmpty(alias.Kind, alias.Type)
	c.Period = alias.Period
	c.Sense = alias.Sense
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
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
		if strings.TrimSpace(q.Text) == "" {
			return fmt.Errorf("research: sub-question %q has no text", q.ID)
		}
		if len(q.Queries) == 0 {
			return fmt.Errorf("research: sub-question %q has no query", q.ID)
		}
		// The rationale is the only part of a sub-question a reader sees besides
		// the question, because the queries are model instructions. A plan
		// without one renders as a bare list, which is what made the checkpoint
		// look like a form.
		if strings.TrimSpace(q.Rationale) == "" {
			return fmt.Errorf("research: sub-question %q has no rationale", q.ID)
		}
		for _, query := range q.Queries {
			if strings.TrimSpace(query) == "" || utf8.RuneCountInString(query) > maxQueryRunes {
				return fmt.Errorf("research: sub-question %q has an invalid query", q.ID)
			}
		}
	}
	ids := map[string]Concept{}
	senses := map[string]bool{}
	if len(plan.Concepts) > maxConcepts {
		return fmt.Errorf("research: plan has %d concepts, the most a checkpoint shows is %d", len(plan.Concepts), maxConcepts)
	}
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
	if len(plan.Relations) > maxRelations {
		return fmt.Errorf("research: plan has %d relations, the most a checkpoint shows is %d", len(plan.Relations), maxRelations)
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
