package research

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

const skeletonPromptFile = "research_skeleton_alternatives.prompt"

// Skeleton is a plan's concepts and the relations between them without the
// sub-questions: the argument, which is what a reader chooses between.
type Skeleton struct {
	Name      string     `json:"name,omitempty"`
	Concepts  []Concept  `json:"concepts"`
	Relations []Relation `json:"relations"`
}

func (s Skeleton) signature() string {
	terms := make([]string, 0, len(s.Concepts))
	byID := make(map[string]string, len(s.Concepts))
	for _, concept := range s.Concepts {
		key := strings.ToLower(strings.TrimSpace(concept.Term)) + "\x00" + strings.ToLower(strings.TrimSpace(concept.Sense))
		terms = append(terms, key)
		byID[concept.ID] = key
	}
	slices.Sort(terms)
	edges := make([]string, 0, len(s.Relations))
	for _, rel := range s.Relations {
		from, okFrom := byID[rel.From]
		to, okTo := byID[rel.To]
		if !okFrom || !okTo {
			continue
		}
		edges = append(edges, from+"\x00"+rel.Relation+"\x00"+to)
	}
	slices.Sort(edges)
	return strings.Join(terms, "\n") + "\x01" + strings.Join(edges, "\n")
}

func (s *Service) draftAlternatives(ctx context.Context, question string, plan Plan, facets search.Facets, sections skills.Sections) ([]Skeleton, error) {
	if s.Model == nil {
		return nil, fmt.Errorf("research: model not configured")
	}
	text, err := s.Loader.Text(skeletonPromptFile)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(plan.Skeleton())
	if err != nil {
		return nil, err
	}
	prompt := text + "\n\nQuestion:\n" + question + "\nMethod: " + plan.Method +
		"\n\nThe plan's current skeleton:\n" + string(raw) +
		"\n\nWhat the library holds:\n" + facetLines(facets)
	if strings.TrimSpace(sections.Plan) != "" {
		prompt += "\nHow this method wants the plan shaped:\n" + strings.TrimSpace(sections.Plan) + "\n"
	}
	resp, err := s.Model.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}}, MaxTokens: 8_000,
		Role: model.RoleUtility, AllowShort: true,
	})
	if err != nil {
		return nil, err
	}
	body, err := jsonObject(resp.Text)
	if err != nil {
		return nil, fmt.Errorf("research: the skeleton draft returned no object: %w", err)
	}
	var answer struct {
		Alternatives []Skeleton `json:"alternatives"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("research: the skeleton draft is not JSON: %w", err)
	}
	stored := plan.Skeleton().signature()
	reqs := s.MethodRequirements()
	out := make([]Skeleton, 0, len(answer.Alternatives))
	for _, alternative := range answer.Alternatives {
		if alternative.signature() == stored {
			continue
		}
		normalized, ok := s.normalizeSkeleton(plan, alternative, reqs)
		if !ok {
			continue
		}
		out = append(out, normalized)
	}
	return out, nil
}

func (s *Service) normalizeSkeleton(plan Plan, alternative Skeleton, reqs map[string]skills.Requirements) (Skeleton, bool) {
	candidate := plan.clone()
	candidate.Concepts = alternative.Concepts
	candidate.Relations = alternative.Relations
	normalized, err := ValidateAgainst(candidate, s.MethodNames, reqs)
	if err != nil {
		return Skeleton{}, false
	}
	return Skeleton{Name: alternative.Name, Concepts: normalized.Concepts, Relations: normalized.Relations}, true
}

func markReaderAdditionsFromStored(stored, incoming Plan) Plan {
	was := make(map[string]bool, len(stored.Concepts))
	for _, concept := range stored.Concepts {
		was[concept.ID] = concept.AddedByReader
	}
	out := incoming
	out.Concepts = slices.Clone(incoming.Concepts)
	for i := range out.Concepts {
		flag, known := was[out.Concepts[i].ID]
		out.Concepts[i].AddedByReader = flag || !known
	}
	return out
}

// Skeleton is the plan's concepts and relations, as a choice a reader can take.
func (p Plan) Skeleton() Skeleton {
	return Skeleton{Concepts: p.Concepts, Relations: p.Relations}
}

func (p Plan) clone() Plan {
	out := p
	out.SubQuestions = slices.Clone(p.SubQuestions)
	out.Concepts = slices.Clone(p.Concepts)
	out.Relations = slices.Clone(p.Relations)
	return out
}

func checkAlternativesAllowed(state string) error {
	if state != string(AwaitingReview) {
		return store.ErrWrongState
	}
	return nil
}

// SkeletonAlternatives drafts other skeletons for a job awaiting review.
func (s *Service) SkeletonAlternatives(ctx context.Context, owner string, id uuid.UUID) ([]Skeleton, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if err != nil || job.Owner != owner {
		return nil, ErrNotFound
	}
	if err := checkAlternativesAllowed(job.State); err != nil {
		return nil, err
	}
	var plan Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil {
		return nil, err
	}
	facets := s.Facets
	if s.Ground != nil {
		if got, err := s.Ground.ListFacets(ctx); err == nil {
			facets = got
		}
	}
	return s.draftAlternatives(ctx, job.Question, plan, facets, s.methodSections()(plan.Method))
}
