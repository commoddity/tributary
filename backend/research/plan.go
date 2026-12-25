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
	maxSources = 32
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
	// maxGlossaryEntries bounds a plan's key terms so the card stays readable.
	maxGlossaryEntries = 8
	// maxGlossaryDefinitionRunes keeps each plain definition to one short sentence.
	maxGlossaryDefinitionRunes = 240
)

// GlossaryEntry is one plain definition for an unfamiliar term in a plan or report.
type GlossaryEntry struct {
	Term       string `json:"term"`
	Definition string `json:"definition"`
}

// Plan is the object a person reviews before any passage is retrieved.
type Plan struct {
	Version      string          `json:"version"`
	Method       string          `json:"method"`
	SubQuestions []SubQuestion   `json:"sub_questions"`
	Concepts     []Concept       `json:"concepts"`
	Relations    []Relation      `json:"relations"`
	Glossary     []GlossaryEntry `json:"glossary,omitempty"`
	// FocusOnly confines every search to the plan's named works.
	FocusOnly        bool              `json:"focus_only,omitempty"`
	FocusSuggestions *FocusSuggestions `json:"focus_suggestions,omitempty"`
	ExcludedWorks    []string          `json:"excluded_works,omitempty"`
}

// SubQuestion is one line of inquiry and the queries harvest will run later.
type SubQuestion struct {
	ID          string   `json:"id"`
	Text        string   `json:"text"`
	Queries     []string `json:"queries"`
	Rationale   string   `json:"rationale,omitempty"`
	PinnedWorks []string `json:"pinned_works,omitempty"`
	PinnedIDs   []int64  `json:"-"`
	// ScopeTitles is the works this sub-question is confined to, filled in at harvest
	// time from the plan's concepts. It is not part of the stored plan: it is	// derived when the job runs, so it never drifts from the corpus.
	ScopeTitles []string `json:"-"`
	// Index and Total name where this sub-question sits in the plan's list,
	// filled in at harvest time for progress events. Neither is stored.
	Index int `json:"-"`
	Total int `json:"-"`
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
	_, err := ValidateAgainst(plan, methods, skills.ShippedRequirements())
	return err
}

// Normalize returns the plan the validator would accept, with the concepts and
// relations it filters out already gone and the glosses clipped. ParsePlan and
// the edit path store this rather than the parsed value: the validator takes a
// Plan by value, so a caller that ignored the result would store concepts the
// validator had already decided to drop.
func Normalize(plan Plan, methods []string) (Plan, error) {
	return ValidateAgainst(plan, methods, skills.ShippedRequirements())
}

// ValidateAgainst checks a plan against a requirement set the caller resolved, so
// a service that loaded operator methods can pass their declarations too. Only the
// work-count requirement is checked here: a stated range is a property of the
// create request, so CheckScope enforces it where the scope is known. It returns
// the normalized plan so a caller can store what was checked.
func ValidateAgainst(plan Plan, methods []string, reqs map[string]skills.Requirements) (Plan, error) {
	if plan.Version == "" {
		return Plan{}, fmt.Errorf("research: plan version is empty")
	}
	if !slices.Contains(methods, plan.Method) {
		return Plan{}, fmt.Errorf("research: unknown method %q", plan.Method)
	}
	n := len(plan.SubQuestions)
	if n < minSubQuestions || n > maxSubQuestions {
		return Plan{}, fmt.Errorf("research: plan has %d sub-questions", n)
	}
	seenQ := map[string]bool{}
	for _, q := range plan.SubQuestions {
		if q.ID == "" || seenQ[q.ID] || strings.TrimSpace(q.Text) == "" {
			return Plan{}, fmt.Errorf("research: sub-question %q is invalid", q.ID)
		}
		seenQ[q.ID] = true
		if strings.TrimSpace(q.Text) == "" {
			return Plan{}, fmt.Errorf("research: sub-question %q has no text", q.ID)
		}
		if len(q.Queries) == 0 {
			return Plan{}, fmt.Errorf("research: sub-question %q has no query", q.ID)
		}
		if strings.TrimSpace(q.Rationale) == "" {
			return Plan{}, fmt.Errorf("research: sub-question %q has no rationale", q.ID)
		}
		for _, query := range q.Queries {
			if strings.TrimSpace(query) == "" || utf8.RuneCountInString(query) > maxQueryRunes {
				return Plan{}, fmt.Errorf("research: sub-question %q has an invalid query", q.ID)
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
		return Plan{}, fmt.Errorf("research: every concept in the plan had an empty term; the response used an unexpected field name")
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
		return Plan{}, fmt.Errorf("research: plan has %d ideas, the most a checkpoint shows is %d", ideas, maxConcepts)
	}
	if sources > maxSources {
		return Plan{}, fmt.Errorf("research: plan has %d sources, the most a checkpoint shows is %d", sources, maxSources)
	}
	if req, ok := reqs[plan.Method]; ok && req.MinWorks > 0 && sources > 0 && sources < req.MinWorks {
		return Plan{}, fmt.Errorf("research: %s", req.Message)
	}
	if req, ok := reqs[plan.Method]; ok && req.MinPeriods > 0 && periods < req.MinPeriods {
		return Plan{}, fmt.Errorf("research: %s", req.PeriodMessage)
	}
	for _, c := range plan.Concepts {
		if _, ok := ids[c.ID]; ok {
			return Plan{}, fmt.Errorf("research: duplicate concept id %q", c.ID)
		}
		key := c.Term + "\x00" + c.Sense
		if senses[key] {
			return Plan{}, fmt.Errorf("research: duplicate concept %q sense %q", c.Term, c.Sense)
		}
		senses[key] = true
		ids[c.ID] = c
	}
	for _, sub := range plan.SubQuestions {
		for _, work := range sub.PinnedWorks {
			if !planNamesWork(plan, work) {
				return Plan{}, fmt.Errorf("research: sub-question %q pins %q, which the plan does not name", sub.ID, work)
			}
		}
	}
	for i := range plan.Concepts {
		if isSourceKind(plan.Concepts[i].Kind) {
			continue
		}
		if strings.TrimSpace(plan.Concepts[i].Sense) == "" && strings.TrimSpace(plan.Concepts[i].Gloss) == "" {
			return Plan{}, fmt.Errorf("research: concept %q has no meaning", plan.Concepts[i].Term)
		}
		plan.Concepts[i].Gloss = diagramLabel(plan.Concepts[i])
	}
	keptRelations := plan.Relations[:0]
	for _, rel := range plan.Relations {
		if _, ok := ids[rel.From]; !ok {
			continue
		}
		if _, ok := ids[rel.To]; !ok {
			continue
		}
		if !slices.Contains(Relations, rel.Relation) {
			continue
		}
		keptRelations = append(keptRelations, rel)
	}
	plan.Relations = keptRelations
	if len(plan.Relations) > maxRelations {
		return Plan{}, fmt.Errorf("research: plan has %d relations, the most a checkpoint shows is %d", len(plan.Relations), maxRelations)
	}
	for i, rel := range plan.Relations {
		plan.Relations[i].Why = clipRunes(strings.TrimSpace(rel.Why), maxWhyRunes)
		if plan.Relations[i].Why == "" {
			return Plan{}, fmt.Errorf("research: relation %q -> %q has no explanation", rel.From, rel.To)
		}
	}
	plan.Glossary = normalizeGlossary(plan.Glossary)
	return plan, nil
}

func normalizeGlossary(entries []GlossaryEntry) []GlossaryEntry {
	if len(entries) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(entries))
	out := make([]GlossaryEntry, 0, len(entries))
	for _, entry := range entries {
		term := strings.TrimSpace(entry.Term)
		def := clipRunes(strings.TrimSpace(entry.Definition), maxGlossaryDefinitionRunes)
		if term == "" || def == "" {
			continue
		}
		key := strings.ToLower(term)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, GlossaryEntry{Term: term, Definition: def})
		if len(out) >= maxGlossaryEntries {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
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

func diagramLabel(c Concept) string {
	if label := clipRunes(strings.TrimSpace(c.Gloss), maxGlossRunes); label != "" {
		return label
	}
	return clipRunes(strings.TrimSpace(c.Sense), maxGlossRunes)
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
	plan, err = ValidateAgainst(plan, methods, skills.ShippedRequirements())
	if err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func jsonObject(text string) ([]byte, error) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, errors.New("no JSON object in the answer")
	}
	return []byte(text[start : end+1]), nil
}
