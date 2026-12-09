// Package evals runs a fixed question set through the chat engine and judges
// the answers.
//
// It exists to settle arguments about prompt and context changes with a
// measurement rather than an impression. A run is deliberately small and
// inspectable: every question's answer, the passages the model was given, and
// per-dimension verdicts are written to disk, so a claim like "the answers are
// more dialectical now" can be checked against the run that produced it.
//
// Nothing here runs in CI and nothing runs without an explicit cost cap. The
// question set, not the harness, decides what a good answer contains.
package evals

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Kind names the sort of question, so a report can show which kinds a change
// helped or harmed.
type Kind string

const (
	KindLookup       Kind = "lookup"
	KindMultiHop     Kind = "multi_hop"
	KindTemporal     Kind = "temporal"
	KindComparative  Kind = "comparative"
	KindTheory       Kind = "theory"
	KindAttribution  Kind = "attribution"
	KindUnanswerable Kind = "unanswerable"
)

// validKinds is the closed set a set may use. An unknown kind is a load error
// rather than a silently ungrouped question, because a report grouping by kind
// would otherwise hide it.
var validKinds = map[Kind]bool{
	KindLookup: true, KindMultiHop: true, KindTemporal: true, KindComparative: true,
	KindTheory: true, KindAttribution: true, KindUnanswerable: true,
}

// Class names what the retrieval is being asked to do, which is a different axis
// from Kind. The same comparative question measures something different when the
// corpus holds the work it names.
type Class string

const (
	// ClassWorkInCorpus is a question about one work the corpus holds. It
	// measures deep single-document recall and reading that work's own argument.
	ClassWorkInCorpus Class = "work_in_corpus"
	// ClassWorkAbsent is a question about one work the corpus does not hold. It
	// is scored on judged behaviour, never on recall: there is nothing to find.
	ClassWorkAbsent Class = "work_absent"
	// ClassGeneral names no work, so the answer must draw on several sources.
	ClassGeneral Class = "general"
)

var validClasses = map[Class]bool{
	ClassWorkInCorpus: true, ClassWorkAbsent: true, ClassGeneral: true,
}

// Behaviour names the outcome a work_absent question is scored against. The
// criterion for the class as a whole is refuse at the checkpoint; the field stays
// per-question so a run records which criterion it scored rather than changing
// meaning when the criterion changes.
type Behaviour string

const (
	BehaviourRefuse              Behaviour = "refuse"
	BehaviourAnswerFromSecondary Behaviour = "answer_from_secondary"
	BehaviourAbstain             Behaviour = "abstain"
)

var validBehaviours = map[Behaviour]bool{
	BehaviourRefuse: true, BehaviourAnswerFromSecondary: true, BehaviourAbstain: true,
}

// Mode names the shape of answer the question is scored against.
//
// This is not a UI switch. Chat is not a path the product offers: every question
// the reader types becomes a research job. `ModeGrounded` describes the short
// cited answer the chat engine produces — the machinery a clarification reuses —
// and `ModeResearch` the multi-source report a job writes.
type Mode string

const (
	// ModeGrounded is a short cited answer drawn from retrieved passages. It is
	// what `backend/chat` produces and what a clarification reuses.
	ModeGrounded Mode = "grounded"
	// ModeResearch is a research report: planned sub-questions, harvested
	// evidence, a structured report with footnotes.
	ModeResearch Mode = "research"
)

var validModes = map[Mode]bool{ModeGrounded: true, ModeResearch: true}

// Difficulty is a coarse label for report grouping, not a score.
type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

var validDifficulties = map[Difficulty]bool{
	DifficultyEasy: true, DifficultyMedium: true, DifficultyHard: true,
}

// GoldItem names a document an answer may be found in, and optionally the chunks
// inside it. A document is identified by the provider and external id ingest gave
// it, never by a database id, so a set stays readable and portable across a reset
// database.
type GoldItem struct {
	Provider   string `yaml:"provider" json:"provider"`
	ExternalID string `yaml:"external_id" json:"external_id"`
	// ChunkOrdinals marks the chunks that actually answer the question. Empty
	// means the whole document is gold and only document-level metrics apply.
	ChunkOrdinals []int `yaml:"chunk_ordinals" json:"chunk_ordinals,omitempty"`
}

// Targets names what a question is actually testing, so the reading dimensions can
// ask a check about this question rather than about good reports in general.
//
// A question that puts a word in two senses cannot be scored on sense accuracy by a
// rubric that only asks "is the terminology used consistently?": the judge has to know
// which senses the question puts in play. These are written by a person and reviewed,
// because a criterion invented per answer is not a standard.
type Targets struct {
	Senses     []SenseTarget `yaml:"senses"`
	Tensions   []string      `yaml:"tensions"`
	Mechanisms []string      `yaml:"mechanisms"`
}

// SenseTarget is one term the question keeps apart in two or more senses.
type SenseTarget struct {
	Term   string   `yaml:"term"`
	Senses []string `yaml:"senses"`
}

// Question is one entry in a question set.
type Question struct {
	ID       string `yaml:"id"`
	Question string `yaml:"question"`
	Kind     Kind   `yaml:"kind"`
	// Class says what retrieval is being asked to do, separately from the shape
	// of the question. It is required: a report that splits Class A from Class C
	// cannot group a question that never declared which it was.
	Class Class `yaml:"class"`
	// ExpectedBehaviour is required on a work_absent question and meaningless
	// otherwise, so a run records which criterion it scored against.
	ExpectedBehaviour Behaviour `yaml:"expected_behaviour"`
	// Mode names the path that answers it: quick chat or a research report.
	Mode Mode `yaml:"mode"`
	// ContentTypes lists the media the answer needs, for per-type breakdowns.
	ContentTypes []string   `yaml:"content_types"`
	Difficulty   Difficulty `yaml:"difficulty"`
	// Gold names the documents that contain the answer. Required on an answerable
	// question and absent on a work_absent one, which has nothing to find.
	Gold []GoldItem `yaml:"gold"`
	// Notes states what a good answer must contain: the claims, the relation
	// between them, the distinction that must survive. This is the standard the
	// judge holds the answer to, so it is the part of a question set that
	// deserves the most care.
	Notes string `yaml:"notes"`
	// MustCite names works or authors whose voice the answer must keep apart
	// from commentary. Optional.
	MustCite []string `yaml:"must_cite"`
	// Targets names the senses, tensions and mechanisms this question tests, so the
	// reading dimensions ask about this question rather than about good reports in
	// general. Optional: a question with none is scored on the named faults alone and
	// reports itself untargeted.
	Targets *Targets `yaml:"targets"`
	// Flags marks a question as needing something the harness cannot supply.
	Flags []string `yaml:"flags"`
}

// Answerable reports whether retrieval is expected to find something. A
// work_absent question and an unanswerable lookup are scored on judged behaviour,
// so including them in recall would divide by a denominator that has no gold.
func (q Question) Answerable() bool {
	return q.Class != ClassWorkAbsent && q.Kind != KindUnanswerable
}

// Set is a loaded question set.
type Set struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	// JudgingOnly marks a set scored by judgment alone, with no retrieval
	// metrics. Such a set may omit gold: it exists to test how an answer reads,
	// not whether the right passages were found, and a set over a corpus the
	// repository does not own cannot name external ids without putting that
	// corpus into a tracked file.
	//
	// Everything else must supply gold on every answerable question, because a
	// question whose answer lives in someone's head and not in the gold measures
	// the judge rather than the system.
	JudgingOnly bool       `yaml:"judging_only"`
	Questions   []Question `yaml:"questions"`
}

// Load reads and validates a question set from a YAML file.
func Load(path string) (Set, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Set{}, fmt.Errorf("evals: read set: %w", err)
	}
	return Parse(raw)
}

// Parse validates a question set from bytes.
//
// Validation is strict and names the offending question by id, because a
// question set is edited by hand and a silent skip would quietly shrink the
// denominator of every score in the report. Decoding is strict for the same
// reason: a misspelled key that is silently ignored changes what is measured
// while the set still loads.
func Parse(raw []byte) (Set, error) {
	var set Set
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&set); err != nil {
		return Set{}, fmt.Errorf("evals: parse set: %w", err)
	}
	if strings.TrimSpace(set.Name) == "" {
		return Set{}, fmt.Errorf("evals: set has no name")
	}
	if len(set.Questions) == 0 {
		return Set{}, fmt.Errorf("evals: set %q has no questions", set.Name)
	}
	seen := make(map[string]struct{}, len(set.Questions))
	for i, q := range set.Questions {
		where := fmt.Sprintf("evals: question %d", i+1)
		if q.ID != "" {
			where = fmt.Sprintf("evals: question %q", q.ID)
		}
		if strings.TrimSpace(q.ID) == "" {
			return Set{}, fmt.Errorf("%s: missing id", where)
		}
		if _, dup := seen[q.ID]; dup {
			return Set{}, fmt.Errorf("%s: duplicate id", where)
		}
		seen[q.ID] = struct{}{}
		if strings.TrimSpace(q.Question) == "" {
			return Set{}, fmt.Errorf("%s: missing question", where)
		}
		if !validKinds[q.Kind] {
			return Set{}, fmt.Errorf("%s: unknown kind %q", where, q.Kind)
		}
		if q.Class == "" {
			return Set{}, fmt.Errorf("%s: missing class, which says what retrieval is asked to do", where)
		}
		if !validClasses[q.Class] {
			return Set{}, fmt.Errorf("%s: unknown class %q", where, q.Class)
		}
		if q.Mode != "" && !validModes[q.Mode] {
			return Set{}, fmt.Errorf("%s: unknown mode %q", where, q.Mode)
		}
		if q.Difficulty != "" && !validDifficulties[q.Difficulty] {
			return Set{}, fmt.Errorf("%s: unknown difficulty %q", where, q.Difficulty)
		}
		if q.Class == ClassWorkAbsent {
			if err := validateBehaviour(where, q.ExpectedBehaviour); err != nil {
				return Set{}, err
			}
		}
		if !set.JudgingOnly {
			if err := validateGold(set.JudgingOnly, where, q); err != nil {
				return Set{}, err
			}
		}
		if strings.TrimSpace(q.Notes) == "" {
			return Set{}, fmt.Errorf("%s: missing notes, which are what the judge scores against", where)
		}
		if err := validateTargets(where, q.Targets); err != nil {
			return Set{}, err
		}
	}
	return set, nil
}

// validateTargets rejects a target a judge could not act on.
//
// A sense target needs at least two senses, because one sense is not a distinction;
// an empty string names nothing to look for, and a judge given one would have to
// invent the content of the check.
func validateTargets(where string, t *Targets) error {
	if t == nil {
		return nil
	}
	for i, s := range t.Senses {
		if strings.TrimSpace(s.Term) == "" {
			return fmt.Errorf("%s: sense target %d has no term", where, i+1)
		}
		if len(s.Senses) < 2 {
			return fmt.Errorf("%s: sense target %q needs at least two senses, or it names no distinction",
				where, s.Term)
		}
		for j, sense := range s.Senses {
			if strings.TrimSpace(sense) == "" {
				return fmt.Errorf("%s: sense target %q has an empty sense %d", where, s.Term, j+1)
			}
		}
	}
	for i, tension := range t.Tensions {
		if strings.TrimSpace(tension) == "" {
			return fmt.Errorf("%s: tension %d is empty", where, i+1)
		}
	}
	for i, mechanism := range t.Mechanisms {
		if strings.TrimSpace(mechanism) == "" {
			return fmt.Errorf("%s: mechanism %d is empty", where, i+1)
		}
	}
	return nil
}

// validateBehaviour requires a work_absent question to declare which acceptable
// outcome it is scored against, so the report never silently changes meaning.
func validateBehaviour(where string, b Behaviour) error {
	if b == "" {
		return fmt.Errorf("%s: a work_absent question needs expected_behaviour (refuse, answer_from_secondary or abstain)", where)
	}
	if !validBehaviours[b] {
		return fmt.Errorf("%s: unknown expected_behaviour %q", where, b)
	}
	return nil
}

// validateGold checks that gold items are usable, and requires them on an
// answerable question unless the set is judging-only.
func validateGold(setJudgingOnly bool, where string, q Question) error {
	if q.Answerable() && !setJudgingOnly && len(q.Gold) == 0 {
		return fmt.Errorf("%s: missing gold, which names where the answer is found", where)
	}
	for _, g := range q.Gold {
		if strings.TrimSpace(g.Provider) == "" || strings.TrimSpace(g.ExternalID) == "" {
			return fmt.Errorf("%s: gold item needs a provider and an external_id", where)
		}
	}
	return nil
}

// Only returns a set containing just the question with this id.
//
// It exists so a single question can be re-run while tuning, without paying for
// the whole set.
func (s Set) Only(id string) (Set, bool) {
	for _, q := range s.Questions {
		if q.ID == id {
			return Set{Name: s.Name + ":" + id, Description: s.Description, Questions: []Question{q}}, true
		}
	}
	return Set{}, false
}

// Kinds returns the distinct kinds in a set, sorted, for report grouping.
func (s Set) Kinds() []Kind {
	seen := make(map[Kind]struct{}, len(s.Questions))
	out := make([]Kind, 0, len(validKinds))
	for _, q := range s.Questions {
		if _, ok := seen[q.Kind]; ok {
			continue
		}
		seen[q.Kind] = struct{}{}
		out = append(out, q.Kind)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
