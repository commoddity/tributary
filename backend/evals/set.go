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

// Question is one entry in a question set.
type Question struct {
	ID       string `yaml:"id"`
	Question string `yaml:"question"`
	Kind     Kind   `yaml:"kind"`
	// Notes states what a good answer must contain: the claims, the relation
	// between them, the distinction that must survive. This is the standard the
	// judge holds the answer to, so it is the part of a question set that
	// deserves the most care.
	Notes string `yaml:"notes"`
	// MustCite names works or authors whose voice the answer must keep apart
	// from commentary. Optional.
	MustCite []string `yaml:"must_cite"`
	// Flags marks a question as needing something the harness cannot supply.
	Flags []string `yaml:"flags"`
}

// Set is a loaded question set.
type Set struct {
	Name        string     `yaml:"name"`
	Description string     `yaml:"description"`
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
// denominator of every score in the report.
func Parse(raw []byte) (Set, error) {
	var set Set
	if err := yaml.Unmarshal(raw, &set); err != nil {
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
		if strings.TrimSpace(q.Notes) == "" {
			return Set{}, fmt.Errorf("%s: missing notes, which are what the judge scores against", where)
		}
	}
	return set, nil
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
