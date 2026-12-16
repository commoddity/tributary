package research

import (
	"fmt"
	"slices"
	"strings"
)

func checkShape(plan Plan, draft writeDraft, unread map[string]bool) error {
	switch shapeFor(plan.Method).sectionKey {
	case sectionKindWork:
		return checkPerWork(plan, draft, unread)
	case sectionKindPeriod:
		return checkPeriods(plan, draft)
	default:
		return nil
	}
}

func compareWorks(plan Plan) []string {
	out := make([]string, 0, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		if isSourceKind(concept.Kind) {
			out = append(out, strings.TrimSpace(concept.Term))
		}
	}
	return out
}

func checkPerWork(plan Plan, draft writeDraft, unread map[string]bool) error {
	required := compareWorks(plan)
	if len(required) < 2 {
		return nil
	}
	declared := make(map[string]bool, len(draft.Sections))
	for _, section := range draft.Sections {
		if work := strings.TrimSpace(section.Work); work != "" {
			declared[strings.ToLower(work)] = true
		}
	}
	missing := make([]string, 0, len(required))
	for _, work := range required {
		key := strings.ToLower(work)
		if declared[key] || unread[key] {
			continue
		}
		missing = append(missing, work)
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("%w: compare-sources needs one section per work, and none of these was one: %s",
		ErrWrongShape, strings.Join(missing, "; "))
}

func planPeriods(plan Plan) []string {
	out := make([]string, 0, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		if isPeriodKind(concept.Kind) {
			out = append(out, strings.TrimSpace(concept.Term))
		}
	}
	return out
}

func checkPeriods(plan Plan, draft writeDraft) error {
	periods := planPeriods(plan)
	if len(periods) < 2 {
		return nil
	}
	known := make(map[string]bool, len(periods))
	for _, period := range periods {
		known[strings.ToLower(period)] = true
	}
	seen := make(map[string]bool, len(draft.Sections))
	for _, section := range draft.Sections {
		declared := strings.ToLower(strings.TrimSpace(section.Period))
		if declared == "" {
			continue
		}
		if !known[declared] {
			return fmt.Errorf("%w: the section %q declares period %q, which the plan does not hold",
				ErrWrongShape, section.Title, section.Period)
		}
		if seen[declared] {
			return fmt.Errorf("%w: two sections both speak for the period %q", ErrWrongShape, section.Period)
		}
		seen[declared] = true
	}
	missing := make([]string, 0, len(periods))
	for _, period := range periods {
		if !seen[strings.ToLower(period)] {
			missing = append(missing, period)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: a timeline needs a section per period the plan declares, and these had none: %s",
			ErrWrongShape, strings.Join(missing, "; "))
	}
	return nil
}

func orderSections(plan Plan, draft writeDraft) writeDraft {
	out := draft
	out.Sections = slices.Clone(draft.Sections)
	switch shapeFor(plan.Method).sectionKey {
	case sectionKindWork:
		out.Sections = sortByWork(plan, out.Sections)
	case sectionKindPeriod:
		out.Sections = sortByPeriod(plan, out.Sections)
	default:
		out.Sections = sortBySubQuestion(plan, out.Sections)
	}
	return out
}

func sortByWork(plan Plan, sections []draftSection) []draftSection {
	rank := rankOfValues(compareWorks(plan))
	slices.SortStableFunc(sections, func(a, b draftSection) int {
		return rankOfWork(rank, a) - rankOfWork(rank, b)
	})
	return sections
}

func sortByPeriod(plan Plan, sections []draftSection) []draftSection {
	rank := rankOfValues(planPeriods(plan))
	if len(rank) < 2 {
		return sections
	}
	slices.SortStableFunc(sections, func(a, b draftSection) int {
		return rankOf(rank, a) - rankOf(rank, b)
	})
	return sections
}

func sortBySubQuestion(plan Plan, sections []draftSection) []draftSection {
	rank := make(map[string]int, len(plan.SubQuestions))
	for at, sub := range plan.SubQuestions {
		rank[sub.ID] = at
	}
	slices.SortStableFunc(sections, func(a, b draftSection) int {
		return rankOfSubQuestion(rank, a) - rankOfSubQuestion(rank, b)
	})
	return sections
}

func rankOfValues(values []string) map[string]int {
	out := make(map[string]int, len(values))
	for at, value := range values {
		out[strings.ToLower(strings.TrimSpace(value))] = at
	}
	return out
}

func rankOfWork(rank map[string]int, section draftSection) int {
	if at, ok := rank[strings.ToLower(strings.TrimSpace(section.Work))]; ok {
		return at
	}
	return len(rank)
}

func rankOfSubQuestion(rank map[string]int, section draftSection) int {
	if at, ok := rank[section.SubQuestionID]; ok {
		return at
	}
	return len(rank)
}

func rankOf(rank map[string]int, section draftSection) int {
	if at, ok := rank[strings.ToLower(strings.TrimSpace(section.Period))]; ok {
		return at
	}
	return len(rank)
}
