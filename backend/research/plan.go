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
	minSubQuestions = 2
	// maxSubQuestions is a safety ceiling, not a plan shape. The planner is told
	// to use as many sub-questions as the question genuinely needs, so the count
	// follows the topic's complexity; a cap of seven was a shape, and it forced a
	// complex question to merge parts of itself. This is only here to stop a
	// runaway response spending a job's whole budget before it retrieves
	// anything, and it is high enough that a real question never meets it.
	maxSubQuestions  = 20
	maxQuestionRunes = 4000
	maxQueryRunes    = 500
	// A plan is a checkpoint a person reads, not a database. A real run
	// produced fifteen concepts and twelve relations, which is why the review
	// screen read as a form. These caps keep the planner to what a question
	// actually turns on; anything it cannot state in these is not a plan a
	// person can check.
	maxConcepts  = 8
	maxRelations = 6
	// maxSources bounds the works and people a plan reads, apart from its ideas.
	// Separate from maxConcepts because they are different things to a reader: a
	// question can turn on more works than it turns on ideas, and adding the book
	// it is about must not be refused for want of concept room.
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
	//
	// Off by default, because a work a reader adds from the checkpoint means "read
	// this as well": the plan's ideas still deserve the whole corpus, and a work with
	// two chunks would otherwise become the report's entire shelf. On, the reader has
	// asked for the narrower question and gets it, even for one work.
	FocusOnly bool `json:"focus_only,omitempty"`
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
	ID   string `json:"id"`
	Term string `json:"term"`
	Kind string `json:"kind"`
	// Gloss is the few words a diagram node shows. It exists so the drawing does
	// not simply restate the bullet above it: `sense` is a full clause written
	// for a reader deciding whether the plan is pointed right, and at 150px wide
	// that clause wrapped to five lines and was clipped. A gloss is the same idea
	// compressed to what fits a box.
	Gloss  string `json:"gloss,omitempty"`
	Period string `json:"period,omitempty"`
	Sense  string `json:"sense,omitempty"`
	// AddedByReader marks a work the reader added at the checkpoint, as opposed to
	// one the planner proposed.
	//
	// It has to live on the plan: whether a work may be removed is a property of
	// the plan, not of the page. Storing it in component state meant the
	// distinction survived until the next reload and then vanished, so every work
	// looked planner-chosen and a reader who had added one saw it described as
	// "from the plan" — accurate about the stored plan and wrong about how it got
	// there.
	AddedByReader bool `json:"added_by_reader,omitempty"`
}

// UnmarshalJSON accepts the field names a provider actually uses.
//
// This is the third time this parser has lost data to naming drift: `question`
// for `text`, `type` for `kind`, and now the concept's own name. A real plan
// arrived with eight concepts and every `term` empty because the model wrote
// `name`, so nothing on the page had a label. Accepting the plausible aliases is
// cheaper than another debugging round, and `Validate` refuses a plan that ends
// up with no terms at all.
func (c *Concept) UnmarshalJSON(raw []byte) error {
	var alias struct {
		ID     string `json:"id"`
		Term   string `json:"term"`
		Name   string `json:"name"`
		Label  string `json:"label"`
		Title  string `json:"title"`
		Kind   string `json:"kind"`
		Type   string `json:"type"`
		Gloss  string `json:"gloss"`
		Short  string `json:"short"`
		Period string `json:"period"`
		Sense  string `json:"sense"`
		// AddedByReader was missing here while the struct had it, so a plan the
		// client wrote with the flag set decoded without it: every work then looked
		// planner-chosen and the checkpoint offered no removal. This is the fourth
		// time this parser has lost a field — three to naming drift, this one to
		// plain omission — which is why TestConceptRoundTripKeepsEveryField exists.
		AddedByReader bool `json:"added_by_reader"`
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
	// The predicate alone ("mediates") names the kind of link but not the
	// argument: a reader can see that two things are connected and still not know
	// what is being said about them.
	Why string `json:"why,omitempty"`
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
	// Drop a concept with no id or no term before validating.
	//
	// The model occasionally emits an id with an empty term, which makes the
	// concept meaningless but leaves the rest of the plan sound. Rejecting the
	// whole plan cost a full retry — about fifty seconds — to fix one broken
	// entry. Dropping it is honest: a nameless concept is not something a reader
	// could check, and the relations that needed it fail validation below, which
	// is the part that matters.
	kept := plan.Concepts[:0]
	for _, c := range plan.Concepts {
		if c.ID == "" || strings.TrimSpace(c.Term) == "" {
			continue
		}
		kept = append(kept, c)
	}
	// Every concept losing its name is not a thin plan, it is a decoding
	// failure: a real plan arrived with eight concepts all named "", so the page
	// rendered eight unlabelled boxes. Say that instead of storing nothing
	// useful, because "the model used a field name we do not read" is a code bug
	// and "the model wrote a bad plan" is a prompt bug, and they are fixed in
	// different places.
	if len(plan.Concepts) > 0 && len(kept) == 0 {
		return fmt.Errorf("research: every concept in the plan had an empty term; the response used an unexpected field name")
	}
	plan.Concepts = kept
	ids := map[string]Concept{}
	senses := map[string]bool{}
	// Ideas and sources are capped separately.
	//
	// They share one cap today, and that is what made "add this work" fail on a
	// plan that already held eight concepts: there was no room, the prompt tells
	// the model to make the smallest change that comes closest, and the smallest
	// change was none. A source is not an idea — a reader can add the book their
	// question is about without the argument getting more complicated — so the
	// idea cap keeps the checkpoint readable and the source cap bounds the rest.
	ideas, sources := 0, 0
	for _, c := range plan.Concepts {
		if isSourceKind(c.Kind) {
			sources++
			continue
		}
		ideas++
	}
	if ideas > maxConcepts {
		return fmt.Errorf("research: plan has %d ideas, the most a checkpoint shows is %d", ideas, maxConcepts)
	}
	if sources > maxSources {
		return fmt.Errorf("research: plan has %d sources, the most a checkpoint shows is %d", sources, maxSources)
	}
	// compare-sources is the one method whose name makes a promise the plan can
	// visibly break: it says the report sets sources beside each other, and a plan
	// with one work cannot. Every other method describes a shape of writing rather
	// than a minimum input, so this is the only such rule.
	//
	// Sources here counts named works, not "the corpus". A plan with no named work
	// searches everything, which is a legitimate comparison between whatever the
	// corpus holds — so the rule is one named work or none, never exactly one.
	if plan.Method == methodCompareSources && sources == 1 {
		return fmt.Errorf("research: compare-sources needs at least two works to compare, or none to compare against the whole corpus")
	}
	// Note: no "must name a source" rule here.
	//
	// The planner legitimately produces plans with no named work — an open
	// question searches the whole corpus rather than one book — so a plan with
	// zero sources is valid and is what most questions get. The rule that matters
	// is that an *edit* cannot remove the last source from a plan that had one,
	// which the checkpoint enforces when it offers the control. A validator cannot
	// distinguish "planned with no work" from "had every work removed", so it is
	// the wrong layer for it.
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
	// A gloss is required for every idea, because the diagram draws it and a box
	// with only a term restates the bullet above it. A work or an actor is not
	// drawn at all, so it needs none.
	//
	// Over-length is clipped rather than rejected: the field exists either way,
	// and turning "the model wrote three sentences" into a fifty-second retry
	// would trade a cosmetic fault for a real one.
	for i := range plan.Concepts {
		if isSourceKind(plan.Concepts[i].Kind) {
			continue
		}
		plan.Concepts[i].Gloss = clipRunes(strings.TrimSpace(plan.Concepts[i].Gloss), maxGlossRunes)
		if plan.Concepts[i].Gloss == "" {
			return fmt.Errorf("research: concept %q has no gloss", plan.Concepts[i].Term)
		}
	}
	// Drop a relation whose endpoint is not a concept in this plan.
	//
	// The model invents endpoints — `c3`, `colonial_extraction`,
	// `c_colonial_extraction` for the same idea — so a relation regularly names
	// something the concept list does not contain. Rejecting the plan for that
	// cost a full retry every time, and the rest of the plan was sound. Dropping
	// the relation is honest: a claim between two things where one does not exist
	// cannot be drawn or checked.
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
		// Why a relation holds is the part a reader can disagree with: the
		// predicate only says what kind of link it is. Clipped rather than
		// rejected for the same reason as the gloss.
		plan.Relations[i].Why = clipRunes(strings.TrimSpace(rel.Why), maxWhyRunes)
		if plan.Relations[i].Why == "" {
			return fmt.Errorf("research: relation %q -> %q has no explanation", rel.From, rel.To)
		}
	}
	return nil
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
