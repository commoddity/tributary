package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

const (
	statusPromptFile         = "research_status.prompt"
	statusPlanningPromptFile = "research_status_planning.prompt"
	statusInitializingText   = "Initializing..."
	statusMaxTokens          = 700
	statusPlanningMaxTokens  = 700
	statusPlanningAttempts   = 2
	statusLineLimit          = 6
	statusLineMaxRunes       = 110
)

func planningStatusText(method string) string {
	switch method {
	case "literature-review":
		return "Building the in-depth research plan and sketching questions…"
	case "compare-sources":
		return "Framing the comparison and sketching questions for each source…"
	case "build-a-timeline":
		return "Ordering the periods and sketching timeline questions…"
	case "simple-retrieval":
		return "Reading the question and finding the works that answer it…"
	default:
		return "Working out how to answer this…"
	}
}

type statusRequest struct {
	phase      string
	specific   string
	plan       *Plan
	question   string
	method     string
	scope      store.JobScope
	focusWorks []string
	focusOnly  bool
}

type statusCache struct {
	mu    sync.Mutex
	lines map[uuid.UUID]map[string][]string
}

func (s *Service) prepareStatus(ctx context.Context, job store.ResearchJob, plan *Plan, phase string) []string {
	if s.Model == nil {
		return nil
	}
	if cached := s.cachedStatusLines(job.ID, phase); len(cached) > 0 {
		return cached
	}
	lines := s.generateStatusLines(ctx, statusRequest{phase: phase, plan: plan, question: job.Question})
	if len(lines) == 0 {
		return nil
	}
	s.rememberStatusLines(job.ID, phase, lines)
	return lines
}

func (s *Service) preparePlanningStatus(ctx context.Context, job store.ResearchJob) []string {
	if s.Model == nil {
		return nil
	}
	if cached := s.cachedStatusLines(job.ID, "planning"); len(cached) > 0 {
		s.publishPlanningProgress(job, map[string]any{"flavour": cached, "flavour_key": "planning"})
		return cached
	}
	s.publishPlanningProgress(job, map[string]any{
		"text":    statusInitializingText,
		"flavour": []string{statusInitializingText},
	})
	lines := s.generateStatusLines(ctx, statusRequest{
		phase:      "planning",
		question:   job.Question,
		method:     job.Method,
		scope:      job.Scope,
		focusWorks: job.FocusWorks,
		focusOnly:  job.FocusOnly,
	})
	if len(lines) == 0 {
		return nil
	}
	s.rememberStatusLines(job.ID, "planning", lines)
	s.publishPlanningProgress(job, map[string]any{
		"text":        planningStatusText(job.Method),
		"flavour":     lines,
		"flavour_key": "planning",
	})
	return lines
}

// PlanningStatusContext is the optional context the planning status prompt can
// ground its method and scope step in.
type PlanningStatusContext struct {
	Method     string
	Scope      store.JobScope
	FocusWorks []string
	FocusOnly  bool
}

// PlanningStatus returns question-specific status lines for the planning phase
// so the reader sees flavour before the job and its event stream exist.
func (s *Service) PlanningStatus(ctx context.Context, question string, extra PlanningStatusContext) []string {
	question = strings.TrimSpace(question)
	if question == "" || s.Model == nil {
		return []string{}
	}
	lines := s.generateStatusLines(ctx, statusRequest{
		phase:      "planning",
		question:   question,
		method:     extra.Method,
		scope:      extra.Scope,
		focusWorks: extra.FocusWorks,
		focusOnly:  extra.FocusOnly,
	})
	if len(lines) == 0 {
		return []string{}
	}
	return lines
}

func (s *Service) publishPlanningProgress(job store.ResearchJob, extra map[string]any) {
	if s.Hub == nil {
		return
	}
	detail := map[string]any{
		"job_id": job.ID.String(),
		"state":  string(Planning),
		"phase":  "planning_draft",
	}
	for k, v := range extra {
		detail[k] = v
	}
	s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: detail})
}

func (s *Service) rememberStatusLines(jobID uuid.UUID, phase string, lines []string) {
	if len(lines) == 0 {
		return
	}
	s.statusCache.mu.Lock()
	defer s.statusCache.mu.Unlock()
	if s.statusCache.lines == nil {
		s.statusCache.lines = make(map[uuid.UUID]map[string][]string)
	}
	if s.statusCache.lines[jobID] == nil {
		s.statusCache.lines[jobID] = make(map[string][]string)
	}
	s.statusCache.lines[jobID][phase] = append([]string{}, lines...)
}

func (s *Service) cachedStatusLines(jobID uuid.UUID, phase string) []string {
	s.statusCache.mu.Lock()
	defer s.statusCache.mu.Unlock()
	if s.statusCache.lines == nil {
		return nil
	}
	return append([]string{}, s.statusCache.lines[jobID][phase]...)
}

func (s *Service) attachStatusLines(jobID uuid.UUID, phase string, detail map[string]any) {
	if detail == nil || phase == "" {
		return
	}
	if lines := s.cachedStatusLines(jobID, phase); len(lines) > 0 {
		detail["flavour"] = lines
		detail["flavour_key"] = phase
	}
}

func (s *Service) generateStatusLines(ctx context.Context, req statusRequest) []string {
	if s.Model == nil {
		return nil
	}
	zero := 0.0
	promptFile := statusPromptFile
	maxTokens := statusMaxTokens
	if req.phase == "planning" {
		promptFile = statusPlanningPromptFile
		maxTokens = statusPlanningMaxTokens
	}
	prompt := s.statusPromptFrom(promptFile, req)
	if prompt == "" {
		return nil
	}
	attempts := 1
	if req.phase == "planning" {
		attempts = statusPlanningAttempts
	}
	for attempt := 0; attempt < attempts; attempt++ {
		resp, err := s.Model.Generate(ctx, model.GenerateRequest{
			Messages:    []model.Message{{Role: "user", Content: prompt}},
			MaxTokens:   maxTokens,
			Role:        model.RoleUtility,
			AllowShort:  true,
			NoThinking:  true,
			Temperature: &zero,
		})
		if err != nil {
			continue
		}
		if lines := parseStatusLines(resp.Text); len(lines) > 0 {
			return lines
		}
	}
	if req.phase == "planning" && s.Log != nil {
		s.Log.Warn("research", "outcome", "failure", "operation", "planning_status")
	}
	return nil
}

func (s *Service) statusPrompt(req statusRequest) string {
	return s.statusPromptFrom(statusPromptFile, req)
}

func (s *Service) statusPromptFrom(promptFile string, req statusRequest) string {
	body, err := s.Loader.Text(promptFile)
	if err != nil || strings.TrimSpace(body) == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(body)
	b.WriteString("\n\n")
	if q := strings.TrimSpace(req.question); q != "" {
		fmt.Fprintf(&b, "Question: %s\n", q)
	}
	fmt.Fprintf(&b, "Phase: %s\n", req.phase)
	if req.specific != "" {
		fmt.Fprintf(&b, "Specific task: %s\n", req.specific)
	}
	if method := strings.TrimSpace(req.method); method != "" {
		fmt.Fprintf(&b, "Method: %s\n", method)
	}
	if scope := statusScopeSummary(req.scope); scope != "" {
		fmt.Fprintf(&b, "Scope: %s\n", scope)
	}
	if works := compactStatusStrings(req.focusWorks); works != "" {
		fmt.Fprintf(&b, "Focus works: %s\n", works)
	}
	if req.focusOnly {
		b.WriteString("Focus only: searches are confined to the focus works\n")
	}
	if req.plan != nil {
		if len(req.plan.Concepts) > 0 {
			b.WriteString("Concepts:\n")
			for _, concept := range req.plan.Concepts {
				kind := strings.TrimSpace(concept.Kind)
				if kind == "" {
					kind = "concept"
				}
				term := strings.TrimSpace(concept.Term)
				if term == "" {
					continue
				}
				fmt.Fprintf(&b, "- %s (%s)\n", term, kind)
			}
		}
		if len(req.plan.Relations) > 0 {
			b.WriteString("Relations:\n")
			terms := make(map[string]string, len(req.plan.Concepts))
			for _, concept := range req.plan.Concepts {
				terms[strings.TrimSpace(concept.ID)] = strings.TrimSpace(concept.Term)
			}
			for _, relation := range req.plan.Relations {
				from := terms[strings.TrimSpace(relation.From)]
				to := terms[strings.TrimSpace(relation.To)]
				if from == "" {
					from = strings.TrimSpace(relation.From)
				}
				if to == "" {
					to = strings.TrimSpace(relation.To)
				}
				if from == "" || to == "" {
					continue
				}
				fmt.Fprintf(&b, "- %s %s %s\n", from, strings.TrimSpace(relation.Relation), to)
			}
		}
		if len(req.plan.SubQuestions) > 0 {
			b.WriteString("Sub-questions:\n")
			for _, sub := range req.plan.SubQuestions {
				if text := strings.TrimSpace(sub.Text); text != "" {
					fmt.Fprintf(&b, "- %s\n", text)
				}
			}
		}
	}
	return b.String()
}

func statusScopeSummary(scope store.JobScope) string {
	parts := make([]string, 0, 4)
	if len(scope.Kinds) > 0 {
		parts = append(parts, "kinds "+strings.Join(scope.Kinds, ", "))
	}
	switch {
	case scope.NewsMode == store.NewsOnly:
		parts = append(parts, "journalism only")
	case scope.NewsMode == store.NewsExclude:
		parts = append(parts, "no journalism")
	case scope.NewsMode == "" && scope.RangeStated && !scope.IncludeJournalism:
		parts = append(parts, "no journalism")
	}
	if scope.PublishedAfter != nil || scope.PublishedBefore != nil {
		after := "start"
		if scope.PublishedAfter != nil {
			after = scope.PublishedAfter.UTC().Format("2006-01-02")
		}
		before := "present"
		if scope.PublishedBefore != nil {
			before = scope.PublishedBefore.UTC().Format("2006-01-02")
		}
		parts = append(parts, fmt.Sprintf("published %s to %s", after, before))
	}
	return strings.Join(parts, "; ")
}

func compactStatusStrings(items []string) string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, ", ")
}

func capitalizeStatusLine(line string) string {
	if line == "" {
		return ""
	}
	runes := []rune(line)
	first := runes[0]
	if first >= 'a' && first <= 'z' {
		runes[0] = first - 'a' + 'A'
	}
	return string(runes)
}

func parseStatusLines(text string) []string {
	if lines := collectStatusLines(jsonStatusLines(text)); len(lines) > 0 {
		return lines
	}
	return collectStatusLines(plainStatusLines(text))
}

func jsonStatusLines(text string) []string {
	if body, err := jsonObject(text); err == nil {
		var parsed struct {
			Lines []string `json:"lines"`
		}
		if json.Unmarshal(body, &parsed) == nil && len(parsed.Lines) > 0 {
			return parsed.Lines
		}
	}
	start := strings.Index(text, "[")
	end := strings.LastIndex(text, "]")
	if start < 0 || end <= start {
		return nil
	}
	var lines []string
	if json.Unmarshal([]byte(text[start:end+1]), &lines) != nil {
		return nil
	}
	return lines
}

func plainStatusLines(text string) []string {
	raw := strings.Split(text, "\n")
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		line := strings.TrimSpace(item)
		line = strings.TrimLeft(line, "-*•0123456789. ")
		if gerundStatusLine(line) {
			out = append(out, line)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

func gerundStatusLine(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}
	word := strings.ToLower(strings.Trim(fields[0], ".,;:"))
	return strings.HasSuffix(word, "ing")
}

func collectStatusLines(rawLines []string) []string {
	out := make([]string, 0, statusLineLimit)
	seen := make(map[string]bool, statusLineLimit)
	for _, raw := range rawLines {
		line := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
		line = strings.TrimSuffix(line, ".")
		line = strings.TrimSuffix(line, "…")
		line = capitalizeStatusLine(line)
		if line == "" || len([]rune(line)) > statusLineMaxRunes {
			continue
		}
		key := strings.ToLower(line)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, line)
		if len(out) == statusLineLimit {
			break
		}
	}
	return out
}
