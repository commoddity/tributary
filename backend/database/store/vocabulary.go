package store

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// VocabularyKind is a closed set of vocabulary term kinds.
var VocabularyKind = map[string]bool{
	"concept": true, "period": true, "actor": true, "place": true, "work": true,
}

// VocabularyPredicate is the closed relation predicate set, matching
// research.Relations.
var VocabularyPredicate = map[string]bool{
	"contradicts": true, "mediates": true, "reproduces": true, "determines": true,
	"transforms_into": true, "presupposes": true, "expresses": true,
}

const (
	maxVocabularySlugRunes     = 80
	maxVocabularyTermRunes     = 120
	maxVocabularyLabelRunes    = 160
	maxVocabularyGlossRunes    = 300
	maxVocabularySenseRunes    = 1_200
	maxVocabularyPeriodRunes   = 300
	maxVocabularyDisambigRunes = 500
	maxVocabularyWhyRunes      = 400
)

// VocabularySense is one distinct meaning of a term.
type VocabularySense struct {
	Label          string `json:"label" yaml:"label"`
	Gloss          string `json:"gloss,omitempty" yaml:"gloss"`
	Sense          string `json:"sense,omitempty" yaml:"sense"`
	Period         string `json:"period,omitempty" yaml:"period"`
	Disambiguation string `json:"disambiguation,omitempty" yaml:"disambiguation"`
}

// VocabularyTerm is one concept, period, actor, place or work with its senses.
type VocabularyTerm struct {
	Slug   string            `json:"slug" yaml:"slug"`
	Term   string            `json:"term" yaml:"term"`
	Kind   string            `json:"kind" yaml:"kind"`
	Senses []VocabularySense `json:"senses,omitempty" yaml:"senses"`
}

// VocabularyRelation is a hint linking two terms by a closed predicate.
type VocabularyRelation struct {
	From      string `json:"from" yaml:"from"`
	Predicate string `json:"predicate" yaml:"predicate"`
	To        string `json:"to" yaml:"to"`
	Why       string `json:"why,omitempty" yaml:"why"`
}

// VocabularyDocument is a vocabulary file: terms and relation hints.
type VocabularyDocument struct {
	Terms     []VocabularyTerm     `json:"terms" yaml:"terms"`
	Relations []VocabularyRelation `json:"relations,omitempty" yaml:"relations"`
}

// VocabularyCandidate is a matched term with its senses and relations, ready to
// seed a plan prompt.
type VocabularyCandidate struct {
	Slug      string               `json:"slug"`
	Term      string               `json:"term"`
	Kind      string               `json:"kind"`
	Senses    []VocabularySense    `json:"senses,omitempty"`
	Relations []VocabularyRelation `json:"relations,omitempty"`
}

// ImportResult counts the terms and relations written by an import.
type ImportResult struct {
	Terms     int `json:"terms"`
	Relations int `json:"relations"`
}

// ValidateVocabularyDocument checks a vocabulary document before any write and
// names the first offending field.
func ValidateVocabularyDocument(doc VocabularyDocument) error {
	if len(doc.Terms) == 0 {
		return fmt.Errorf("vocabulary: no terms")
	}
	slugs := map[string]bool{}
	for i, t := range doc.Terms {
		if err := validateTerm(t); err != nil {
			return fmt.Errorf("vocabulary: terms[%d]: %w", i, err)
		}
		if slugs[t.Slug] {
			return fmt.Errorf("vocabulary: terms[%d]: duplicate slug %q", i, t.Slug)
		}
		slugs[t.Slug] = true
	}
	for i, r := range doc.Relations {
		if err := validateRelation(r, slugs); err != nil {
			return fmt.Errorf("vocabulary: relations[%d]: %w", i, err)
		}
	}
	return nil
}

func validateTerm(t VocabularyTerm) error {
	if !isSlug(t.Slug) {
		return fmt.Errorf("slug %q is empty or invalid", t.Slug)
	}
	if utf8.RuneCountInString(t.Slug) > maxVocabularySlugRunes {
		return fmt.Errorf("slug %q is longer than %d runes", t.Slug, maxVocabularySlugRunes)
	}
	if strings.TrimSpace(t.Term) == "" {
		return fmt.Errorf("slug %q has an empty term", t.Slug)
	}
	if utf8.RuneCountInString(t.Term) > maxVocabularyTermRunes {
		return fmt.Errorf("term %q is longer than %d runes", t.Term, maxVocabularyTermRunes)
	}
	if !VocabularyKind[t.Kind] {
		return fmt.Errorf("term %q has unknown kind %q", t.Slug, t.Kind)
	}
	labels := map[string]bool{}
	for j, s := range t.Senses {
		label := strings.TrimSpace(s.Label)
		if label == "" {
			return fmt.Errorf("term %q sense[%d] has no label", t.Slug, j)
		}
		if utf8.RuneCountInString(label) > maxVocabularyLabelRunes {
			return fmt.Errorf("term %q sense label %q is longer than %d runes", t.Slug, label, maxVocabularyLabelRunes)
		}
		if labels[label] {
			return fmt.Errorf("term %q has duplicate sense label %q", t.Slug, label)
		}
		labels[label] = true
		if utf8.RuneCountInString(s.Gloss) > maxVocabularyGlossRunes {
			return fmt.Errorf("term %q sense %q gloss is longer than %d runes", t.Slug, label, maxVocabularyGlossRunes)
		}
		if utf8.RuneCountInString(s.Sense) > maxVocabularySenseRunes {
			return fmt.Errorf("term %q sense %q is longer than %d runes", t.Slug, label, maxVocabularySenseRunes)
		}
		if utf8.RuneCountInString(s.Period) > maxVocabularyPeriodRunes {
			return fmt.Errorf("term %q sense %q period is longer than %d runes", t.Slug, label, maxVocabularyPeriodRunes)
		}
		if utf8.RuneCountInString(s.Disambiguation) > maxVocabularyDisambigRunes {
			return fmt.Errorf("term %q sense %q disambiguation is longer than %d runes", t.Slug, label, maxVocabularyDisambigRunes)
		}
	}
	return nil
}

func validateRelation(r VocabularyRelation, slugs map[string]bool) error {
	if !VocabularyPredicate[r.Predicate] {
		return fmt.Errorf("unknown predicate %q", r.Predicate)
	}
	if !slugs[r.From] {
		return fmt.Errorf("relation from %q names a term not in the document", r.From)
	}
	if !slugs[r.To] {
		return fmt.Errorf("relation to %q names a term not in the document", r.To)
	}
	if utf8.RuneCountInString(r.Why) > maxVocabularyWhyRunes {
		return fmt.Errorf("why is longer than %d runes", maxVocabularyWhyRunes)
	}
	return nil
}

func isSlug(s string) bool {
	if s == "" || s != strings.TrimSpace(s) {
		return false
	}
	for _, r := range s {
		if r < 'a' || r > 'z' {
			if r < '0' || r > '9' {
				if r != '-' && r != '_' {
					return false
				}
			}
		}
	}
	return true
}

// ImportVocabulary validates and upserts a vocabulary document by slug in one
// transaction. Re-importing a slug replaces its senses and outgoing relations.
func (s *Store) ImportVocabulary(ctx context.Context, doc VocabularyDocument) (ImportResult, error) {
	if err := ValidateVocabularyDocument(doc); err != nil {
		return ImportResult{}, err
	}
	var result ImportResult
	err := s.WithinTx(ctx, func(q db.Querier) error {
		ids := map[string]int64{}
		for _, t := range doc.Terms {
			row, err := q.UpsertVocabularyTerm(ctx, db.UpsertVocabularyTermParams{
				Slug: t.Slug, Term: strings.TrimSpace(t.Term), Kind: t.Kind,
			})
			if err != nil {
				return fmt.Errorf("store: upsert vocabulary term %q: %w", t.Slug, err)
			}
			ids[t.Slug] = row.ID
			if err := q.DeleteVocabularySenses(ctx, row.ID); err != nil {
				return fmt.Errorf("store: replace vocabulary senses %q: %w", t.Slug, err)
			}
			for _, sense := range t.Senses {
				if err := q.InsertVocabularySense(ctx, db.InsertVocabularySenseParams{
					TermID:         row.ID,
					Label:          strings.TrimSpace(sense.Label),
					Gloss:          sense.Gloss,
					Sense:          sense.Sense,
					Period:         sense.Period,
					Disambiguation: sense.Disambiguation,
				}); err != nil {
					return fmt.Errorf("store: insert vocabulary sense %q: %w", t.Slug, err)
				}
			}
			if err := q.DeleteVocabularyRelations(ctx, row.ID); err != nil {
				return fmt.Errorf("store: replace vocabulary relations %q: %w", t.Slug, err)
			}
			result.Terms++
		}
		for _, r := range doc.Relations {
			if err := q.InsertVocabularyRelation(ctx, db.InsertVocabularyRelationParams{
				FromTermID: ids[r.From],
				Predicate:  r.Predicate,
				ToTermID:   ids[r.To],
				Why:        r.Why,
			}); err != nil {
				return fmt.Errorf("store: insert vocabulary relation %q -> %q: %w", r.From, r.To, err)
			}
			result.Relations++
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

// VocabTermID maps a slug to its id for tests that build relations.
func (s *Store) VocabTermID(ctx context.Context, slug string) (int64, error) {
	row, err := db.New(s.pool).GetVocabularyTermBySlug(ctx, slug)
	if err != nil {
		return 0, fmt.Errorf("store: vocabulary term %q: %w", slug, err)
	}
	return row.ID, nil
}

// ListVocabulary returns the whole vocabulary ordered by slug.
func (s *Store) ListVocabulary(ctx context.Context) (VocabularyDocument, error) {
	q := db.New(s.pool)
	terms, err := q.ListVocabularyTerms(ctx)
	if err != nil {
		return VocabularyDocument{}, fmt.Errorf("store: list vocabulary terms: %w", err)
	}
	senses, err := q.ListVocabularySenses(ctx)
	if err != nil {
		return VocabularyDocument{}, fmt.Errorf("store: list vocabulary senses: %w", err)
	}
	relations, err := q.ListVocabularyRelations(ctx)
	if err != nil {
		return VocabularyDocument{}, fmt.Errorf("store: list vocabulary relations: %w", err)
	}
	byID := map[int64]int{}
	doc := VocabularyDocument{Terms: make([]VocabularyTerm, 0, len(terms))}
	for _, t := range terms {
		byID[t.ID] = len(doc.Terms)
		doc.Terms = append(doc.Terms, VocabularyTerm{Slug: t.Slug, Term: t.Term, Kind: t.Kind})
	}
	for _, s := range senses {
		i, ok := byID[s.TermID]
		if !ok {
			continue
		}
		doc.Terms[i].Senses = append(doc.Terms[i].Senses, VocabularySense{
			Label: s.Label, Gloss: s.Gloss, Sense: s.Sense, Period: s.Period, Disambiguation: s.Disambiguation,
		})
	}
	slugByID := map[int64]string{}
	for _, t := range terms {
		slugByID[t.ID] = t.Slug
	}
	for _, r := range relations {
		doc.Relations = append(doc.Relations, VocabularyRelation{
			From: slugByID[r.FromTermID], Predicate: r.Predicate, To: slugByID[r.ToTermID], Why: r.Why,
		})
	}
	return doc, nil
}

// MatchVocabulary returns up to limit candidates for a question text using
// neutral term and sense matching. It returns no candidates for a blank
// question.
func (s *Store) MatchVocabulary(ctx context.Context, question string, limit int) ([]VocabularyCandidate, error) {
	query := strings.TrimSpace(question)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = DefaultVocabularyMatchLimit
	}
	q := db.New(s.pool)
	matched, err := q.MatchVocabularyTerms(ctx, db.MatchVocabularyTermsParams{
		Query: query, Tokens: vocabularyTokens(query), LimitCount: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("store: match vocabulary: %w", err)
	}
	if len(matched) == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(matched))
	names := make(map[int64]string, len(matched))
	out := make([]VocabularyCandidate, 0, len(matched))
	for _, m := range matched {
		ids = append(ids, m.ID)
		names[m.ID] = m.Slug
		out = append(out, VocabularyCandidate{Slug: m.Slug, Term: m.Term, Kind: m.Kind})
	}
	senses, err := q.VocabularySensesForTerms(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("store: vocabulary senses for match: %w", err)
	}
	byID := map[int64]int{}
	for i, m := range matched {
		byID[m.ID] = i
	}
	for _, s := range senses {
		if i, ok := byID[s.TermID]; ok {
			out[i].Senses = append(out[i].Senses, VocabularySense{
				Label: s.Label, Gloss: s.Gloss, Sense: s.Sense, Period: s.Period, Disambiguation: s.Disambiguation,
			})
		}
	}
	relations, err := q.VocabularyRelationsForTerms(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("store: vocabulary relations for match: %w", err)
	}
	for _, r := range relations {
		from, ok := names[r.FromTermID]
		if !ok {
			continue
		}
		to, ok := names[r.ToTermID]
		if !ok {
			continue
		}
		i := byID[r.FromTermID]
		out[i].Relations = append(out[i].Relations, VocabularyRelation{
			From: from, Predicate: r.Predicate, To: to, Why: r.Why,
		})
	}
	return out, nil
}

// DefaultVocabularyMatchLimit bounds how many vocabulary candidates reach the
// planner prompt.
const DefaultVocabularyMatchLimit = 6

func vocabularyTokens(question string) []string {
	fields := strings.FieldsFunc(strings.ToLower(question), func(r rune) bool {
		return r < 'a' || r > 'z' && (r < '0' || r > '9')
	})
	seen := map[string]bool{}
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if len(f) < 3 || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	return out
}

// Candidates attaches each term's senses and outgoing relations, for seeding a
// plan prompt without a database match.
func (d VocabularyDocument) Candidates() []VocabularyCandidate {
	out := make([]VocabularyCandidate, 0, len(d.Terms))
	for _, t := range d.Terms {
		c := VocabularyCandidate{Slug: t.Slug, Term: t.Term, Kind: t.Kind, Senses: t.Senses}
		for _, r := range d.Relations {
			if r.From == t.Slug {
				c.Relations = append(c.Relations, r)
			}
		}
		out = append(out, c)
	}
	return out
}
