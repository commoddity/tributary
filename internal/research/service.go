package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/store"
)

// ErrNotFound is a missing job or a job owned by someone else.
var ErrNotFound = errors.New("research: job not found")

// ErrPlanInvalid means the model did not produce a valid plan. The job stays
// in planning.
var ErrPlanInvalid = errors.New("research: plan invalid")

// View is what the API returns. It does not include the question.
type View struct {
	ID     uuid.UUID
	State  string
	Method string
	Plan   json.RawMessage
	Error  string
}

// FacetLister supplies corpus names for the skeleton. It does not retrieve passages.
type FacetLister interface {
	ListFacets(ctx context.Context) (search.Facets, error)
}

// Service creates a job and runs the planning step.
type Service struct {
	Engine  *Engine
	Model   model.Model
	Loader  prompts.Loader
	Facets  search.Facets
	Ground  FacetLister
	Methods []string
	once    sync.Once
}

// Start creates a job and drafts a plan. An empty method uses literature-review
// when that method is loaded.
func (s *Service) Start(ctx context.Context, owner, question, method string) (View, error) {
	if method == "" {
		method = "literature-review"
	}
	if err := s.preflight(question, method); err != nil {
		return View{}, err
	}
	s.ensureStep()
	job, err := s.Engine.Create(ctx, owner, question, method)
	if err != nil {
		return View{}, err
	}
	if _, err := s.Engine.RunOnce(ctx, "planner"); err != nil {
		got, gerr := s.Engine.Backend.Get(ctx, job.ID)
		if gerr != nil {
			return View{}, err
		}
		return viewOf(got), fmt.Errorf("%w: %v", ErrPlanInvalid, err)
	}
	got, err := s.Engine.Backend.Get(ctx, job.ID)
	if err != nil {
		return View{}, err
	}
	return viewOf(got), nil
}

// Get returns the job when owner matches. Anyone else gets ErrNotFound.
func (s *Service) Get(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return View{}, ErrNotFound
	}
	if err != nil {
		return View{}, err
	}
	if job.Owner != owner {
		return View{}, ErrNotFound
	}
	return viewOf(job), nil
}

func (s *Service) preflight(question, method string) error {
	if question == "" || utf8Len(question) > maxQuestionRunes {
		return fmt.Errorf("research: question length")
	}
	if !contains(s.Methods, method) {
		return fmt.Errorf("research: unknown method %q", method)
	}
	return nil
}

func (s *Service) ensureStep() {
	s.once.Do(func() {
		if s.Engine.Steps == nil {
			s.Engine.Steps = map[State]Step{}
		}
		s.Engine.Steps[Planning] = s.planStep
	})
}

func (s *Service) planStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Model == nil {
		return StepResult{}, fmt.Errorf("research: model not configured")
	}
	facets := s.Facets
	if s.Ground != nil {
		if got, err := s.Ground.ListFacets(ctx); err == nil {
			facets = got
		}
	}
	plan, err := DraftPlan(ctx, s.Model, s.Loader, facets, job.Question, job.Method, s.Methods)
	if err != nil {
		return StepResult{}, err
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return StepResult{}, err
	}
	return StepResult{Next: AwaitingReview, Plan: raw}, nil
}

func viewOf(job store.ResearchJob) View {
	plan := json.RawMessage(job.Plan)
	if len(plan) == 0 {
		plan = json.RawMessage(`{}`)
	}
	return View{ID: job.ID, State: job.State, Method: job.Method, Plan: plan, Error: job.Error}
}
