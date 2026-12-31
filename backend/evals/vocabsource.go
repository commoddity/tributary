package evals

import (
	"encoding/json"
	"fmt"
	"strings"
)

// CollectionsBrief is the shape of an operator-curated collections pull. Only
// the shape is known here; no domain contents are embedded in this package.
type CollectionsBrief struct {
	Collections []Collection `json:"collections"`
}

type Collection struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Items       []Item `json:"items"`
}

type Item struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Author      string   `json:"author,omitempty"`
	Description string   `json:"description,omitempty"`
	Summary     string   `json:"summary,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
	Type        string   `json:"type,omitempty"`
	SiteName    string   `json:"site_name,omitempty"`
	URL         string   `json:"url,omitempty"`
}

// SuggestionEntry is one example question from the suggestion pool.
type SuggestionEntry struct {
	Question string   `json:"question"`
	Claim    string   `json:"claim,omitempty"`
	Works    []string `json:"works,omitempty"`
}

// SuggestionSnapshot is the shape of a suggestion-pool snapshot keyed by
// corpus fingerprint.
type SuggestionSnapshot struct {
	Fingerprint string                       `json:"fingerprint"`
	Methods     map[string][]SuggestionEntry `json:"methods"`
}

// SeedQuestion is a candidate question for a vocabulary paired eval set, with
// its provenance and the words it is meant to exercise.
type SeedQuestion struct {
	ID       string
	Question string
	Source   string
	Works    []string
	Terms    []string
}

// ParseCollectionsBrief reads a collections JSON shape.
func ParseCollectionsBrief(raw []byte) (CollectionsBrief, error) {
	var brief CollectionsBrief
	if err := json.Unmarshal(raw, &brief); err != nil {
		return CollectionsBrief{}, fmt.Errorf("evals: parse collections brief: %w", err)
	}
	if len(brief.Collections) == 0 {
		return CollectionsBrief{}, fmt.Errorf("evals: collections brief has no collections")
	}
	return brief, nil
}

// ParseSuggestionSnapshot reads a suggestion-pool snapshot.
func ParseSuggestionSnapshot(raw []byte) (SuggestionSnapshot, error) {
	var snap SuggestionSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return SuggestionSnapshot{}, fmt.Errorf("evals: parse suggestions snapshot: %w", err)
	}
	return snap, nil
}

// SeedQuestionsFromCollections drafts seed questions from collection framings,
// weighted toward collections: one question per collection that names its
// member works. It is deterministic and neutral.
func SeedQuestionsFromCollections(brief CollectionsBrief, limit int) []SeedQuestion {
	if limit <= 0 {
		limit = 20
	}
	out := make([]SeedQuestion, 0, len(brief.Collections))
	for _, c := range brief.Collections {
		if len(out) >= limit {
			break
		}
		title := strings.TrimSpace(c.Title)
		if title == "" {
			continue
		}
		works := make([]string, 0, len(c.Items))
		for _, item := range c.Items {
			if t := strings.TrimSpace(item.Title); t != "" {
				works = append(works, t)
			}
		}
		q := fmt.Sprintf("What do the works in the collection %q argue about %s?", title, strings.TrimSpace(c.Summary))
		if strings.TrimSpace(c.Summary) == "" {
			q = fmt.Sprintf("What do the works in the collection %q argue?", title)
		}
		out = append(out, SeedQuestion{
			ID:       "col-" + slugify(firstNonBlank(c.Slug, title)),
			Question: q,
			Source:   "collection",
			Works:    works,
		})
	}
	return out
}

// SeedQuestionsFromSuggestions drafts seed questions from a suggestion
// snapshot, one per suggestion across all methods, as the coverage supplement.
func SeedQuestionsFromSuggestions(snap SuggestionSnapshot) []SeedQuestion {
	methods := make([]string, 0, len(snap.Methods))
	for m := range snap.Methods {
		methods = append(methods, m)
	}
	sortStrings(methods)
	out := make([]SeedQuestion, 0)
	for _, method := range methods {
		for i, s := range snap.Methods[method] {
			question := strings.TrimSpace(s.Question)
			if question == "" {
				continue
			}
			works := make([]string, 0, len(s.Works))
			for _, w := range s.Works {
				if t := strings.TrimSpace(w); t != "" {
					works = append(works, t)
				}
			}
			out = append(out, SeedQuestion{
				ID:       fmt.Sprintf("pool-%s-%d", slugify(method), i+1),
				Question: question,
				Source:   "pool:" + method,
				Works:    works,
			})
		}
	}
	return out
}

// VocabEvalSet converts seed questions into a runnable research question set.
// Gold works are resolved through a supplied title->gold map; unmapped works
// are flagged in notes, never guessed.
func VocabEvalSet(name string, seeds []SeedQuestion, goldByTitle map[string][]GoldItem, limit int) Set {
	if limit <= 0 {
		limit = 20
	}
	set := Set{Name: name, Description: "Paired vocabulary evaluation seed set."}
	goldResolved := false
	seen := map[string]bool{}
	for _, seed := range seeds {
		if len(set.Questions) >= limit {
			break
		}
		if seed.ID == "" || seen[seed.ID] {
			continue
		}
		seen[seed.ID] = true
		q := Question{
			ID:       seed.ID,
			Question: seed.Question,
			Kind:     KindTheory,
			Class:    ClassGeneral,
			Mode:     ModeResearch,
			Method:   "literature-review",
		}
		var unmatched []string
		for _, work := range seed.Works {
			if gold, ok := goldByTitle[strings.ToLower(strings.TrimSpace(work))]; ok {
				q.Gold = append(q.Gold, gold...)
				goldResolved = true
			} else {
				unmatched = append(unmatched, work)
			}
		}
		if len(unmatched) > 0 {
			q.Notes = "unmapped works: " + strings.Join(unmatched, "; ")
		}
		if strings.TrimSpace(q.Notes) == "" {
			q.Notes = "seed from " + seed.Source
		}
		set.Questions = append(set.Questions, q)
	}
	if !goldResolved {
		set.JudgingOnly = true
	}
	return set
}

// SnapshotSuggestions builds the suggestion snapshot document from a store's
// method->suggestion map and the corpus fingerprint.
func SnapshotSuggestions(fingerprint string, methods map[string][]SuggestionEntry) SuggestionSnapshot {
	return SuggestionSnapshot{Fingerprint: fingerprint, Methods: methods}
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func firstNonBlank(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
