package research

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/skills"
)

// Relations is the only vocabulary a skeleton may use.
var Relations = []string{
	"contradicts", "mediates", "reproduces", "determines",
	"transforms_into", "presupposes", "expresses",
}

const (
	minSubQuestions  = 2
	maxSubQuestions  = 20
	maxQuestionRunes = 4000
	maxQueryRunes    = 500
	maxConcepts      = 8
	maxRelations     = 6
	// maxSources bounds the works and people a plan reads, apart from its ideas.
	maxSources = 12
	// methodCompareSources is the one method with an enforced input requirement.
	// Spelled here rather than imported because the planner already hard-codes the
	// default method name in the same package.
	methodCompareSources = "compare-sources"
	// maxGlossRunes bounds the diagram node text. Six words at roughly six
	// characters each is what fits two lines of a 152px box; the field is one
	// phrase, not a second definition.
	maxGlossRunes = 64
	// maxWhyRunes bounds a relation's explanation to a sentence. Long enough for
	// the claim ("the surplus drained here is what keeps the structure in
	// place"), short enough that six of them do not become a second report.
	maxWhyRunes = 220
)

// Plan is the object a person reviews before any passage is retrieved.
type Plan struct {
	Version      string        `json:"version"`
	Method       string        `json:"method"`
	SubQuestions []SubQuestion `json:"sub_questions"`
	Concepts     []Concept     `json:"concepts"`
	Relations    []Relation    `json:"relations"`
	// FocusOnly confines every search to the plan's named works.
	FocusOnly bool `json:"focus_only,omitempty"`
}

// SubQuestion is one line of inquiry and the queries harvest will run later.
type SubQuestion struct {
	ID          string   `json:"id"`
	Text        string   `json:"text"`
	Queries     []string `json:"queries"`
	Rationale   string   `json:"rationale,omitempty"`
	PinnedWorks []string `json:"pinned_works,omitempty"`
	PinnedIDs   []int64  `json:"-"`
	// Scope is the work this sub-question is confined to, filled in at harvest
	// time from the plan's concepts. It is not part of the stored plan: it is	// derived when the job runs, so it never drifts from the corpus.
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
	ID            string `json:"id"`
	Term          string `json:"term"`
	Kind          string `json:"kind"`
	Gloss         string `json:"gloss,omitempty"`
	Period        string `json:"period,omitempty"`
	Sense         string `json:"sense,omitempty"`
	AddedByReader bool   `json:"added_by_reader,omitempty"`
}

// UnmarshalJSON accepts the field names a provider actually uses.
func (c *Concept) UnmarshalJSON(raw []byte) error {
	var alias struct {
		ID            string `json:"id"`
		Term          string `json:"term"`
		Name          string `json:"name"`
		Label         string `json:"label"`
		Title         string `json:"title"`
		Kind          string `json:"kind"`
		Type          string `json:"type"`
		Gloss         string `json:"gloss"`
		Short         string `json:"short"`
		Period        string `json:"period"`
		Sense         string `json:"sense"`
		AddedByReader bool   `json:"added_by_reader"`
	}
	if err := json.Unmarshal(raw, &alias); err != nil {
		return err
	}
	c.ID = alias.ID
	c.Term = firstNonEmpty(alias.Term, alias.Name, alias.Label, alias.Title)
	c.Kind = firstNonEmpty(alias.Kind, alias.Type)
	c.Gloss = firstNonEmpty(alias.Gloss, alias.Short)
	c.Period = alias.Period
	c.Sense = alias.Sense
	c.AddedByReader = alias.AddedByReader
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
	// Why is one sentence on what this relation claims, shown under the arrow.
	Why string `json:"why,omitempty"`
}

// RequireScope refuses a scope that cannot satisfy its method's declaration.
func RequireScope(method string, reqs map[string]skills.Requirements, scope store.JobScope) error {
	req, ok := reqs[method]
	if !ok || !req.StatedRange || scope.RangeStated {
		return nil
	}
	return fmt.Errorf("research: %s", req.Message)
}

// Validate checks a plan against the method names the loader knows, using the
// requirements the shipped methods declare. It does not merge concepts that share
// a term.
func Validate(plan Plan, methods []string) error {
	return ValidateAgainst(plan, methods, skills.ShippedRequirements())
}

// ValidateAgainst checks a plan against a requirement set the caller resolved, so
// a service that loaded operator methods can pass their declarations too. Only the
// work-count requirement is checked here: a stated range is a property of the
// create request, so CheckScope enforces it where the scope is known.
func ValidateAgainst(plan Plan, methods []string, reqs map[string]skills.Requirements) error {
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
		if strings.TrimSpace(q.Rationale) == "" {
			return fmt.Errorf("research: sub-question %q has no rationale", q.ID)
		}
		for _, query := range q.Queries {
			if strings.TrimSpace(query) == "" || utf8.RuneCountInString(query) > maxQueryRunes {
				return fmt.Errorf("research: sub-question %q has an invalid query", q.ID)
			}
		}
	}
	kept := plan.Concepts[:0]
	for _, c := range plan.Concepts {
		if c.ID == "" || strings.TrimSpace(c.Term) == "" {
			continue
		}
		kept = append(kept, c)
	}
	if len(plan.Concepts) > 0 && len(kept) == 0 {
		return fmt.Errorf("research: every concept in the plan had an empty term; the response used an unexpected field name")
	}
	plan.Concepts = kept
	ids := map[string]Concept{}
	senses := map[string]bool{}
	ideas, sources, periods := 0, 0, 0
	for _, c := range plan.Concepts {
		if isSourceKind(c.Kind) {
			sources++
			continue
		}
		if isPeriodKind(c.Kind) {
			periods++
		}
		ideas++
	}
	if ideas > maxConcepts {
		return fmt.Errorf("research: plan has %d ideas, the most a checkpoint shows is %d", ideas, maxConcepts)
	}
	if sources > maxSources {
		return fmt.Errorf("research: plan has %d sources, the most a checkpoint shows is %d", sources, maxSources)
	}
	if req, ok := reqs[plan.Method]; ok && req.MinWorks > 0 && sources > 0 && sources < req.MinWorks {
		return fmt.Errorf("research: %s", req.Message)
	}
	if req, ok := reqs[plan.Method]; ok && req.MinPeriods > 0 && periods < req.MinPeriods {
		return fmt.Errorf("research: %s", req.PeriodMessage)
	}
	for _, c := range plan.Concepts {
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
	for _, sub := range plan.SubQuestions {
		for _, work := range sub.PinnedWorks {
			if !planNamesWork(plan, work) {
				return fmt.Errorf("research: sub-question %q pins %q, which the plan does not name", sub.ID, work)
			}
		}
	}
	for i := range plan.Concepts {
		if isSourceKind(plan.Concepts[i].Kind) {
			continue
		}
		plan.Concepts[i].Gloss = clipRunes(strings.TrimSpace(plan.Concepts[i].Gloss), maxGlossRunes)
		if plan.Concepts[i].Gloss == "" {
			return fmt.Errorf("research: concept %q has no gloss", plan.Concepts[i].Term)
		}
	}
	keptRelations := plan.Relations[:0]
	for _, rel := range plan.Relations {
		if _, ok := ids[rel.From]; !ok {
			continue
		}
		if _, ok := ids[rel.To]; !ok {
			continue
		}
		keptRelations = append(keptRelations, rel)
	}
	plan.Relations = keptRelations
	if len(plan.Relations) > maxRelations {
		return fmt.Errorf("research: plan has %d relations, the most a checkpoint shows is %d", len(plan.Relations), maxRelations)
	}
	for i, rel := range plan.Relations {
		if !slices.Contains(Relations, rel.Relation) {
			return fmt.Errorf("research: unknown relation %q", rel.Relation)
		}
		plan.Relations[i].Why = clipRunes(strings.TrimSpace(rel.Why), maxWhyRunes)
		if plan.Relations[i].Why == "" {
			return fmt.Errorf("research: relation %q -> %q has no explanation", rel.From, rel.To)
		}
	}
	return nil
}

func planNamesWork(plan Plan, term string) bool {
	want := strings.TrimSpace(term)
	if want == "" {
		return false
	}
	for _, c := range plan.Concepts {
		if isSourceKind(c.Kind) && strings.EqualFold(strings.TrimSpace(c.Term), want) {
			return true
		}
	}
	return false
}

// isSourceKind reports whether a concept names a work or a person rather than an
// idea. Kept beside the validator because the payload builder filters on the
// same distinction and the two must not drift.
func isSourceKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "work", "actor":
		return true
	}
	return false
}

func isPeriodKind(kind string) bool {
	return strings.ToLower(strings.TrimSpace(kind)) == "period"
}

// clipRunes shortens text to at most n runes, on a word boundary, and adds no
// ellipsis: the diagram's own height is what limits the reader's eye, not a
// truncated fragment presented as a whole sentence.
func clipRunes(text string, n int) string {
	if n <= 0 || utf8.RuneCountInString(text) <= n {
		return text
	}
	runes := []rune(text)
	cut := string(runes[:n])
	if at := strings.LastIndex(cut, " "); at > 0 {
		cut = cut[:at]
	}
	return strings.TrimSpace(cut)
}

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
