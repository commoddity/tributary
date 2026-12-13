package research

import (
	"fmt"
	"slices"
	"strings"
)

func checkShape(plan Plan, draft writeDraft) error {
	switch plan.Method {
	case methodCompareSources:
		return checkPerWork(plan, draft)
	case "build-a-timeline":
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

func checkPerWork(plan Plan, draft writeDraft) error {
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
		if !declared[strings.ToLower(work)] {
			missing = append(missing, work)
		}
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
	periods := planPeriods(plan)
	if len(periods) < 2 {
		return draft
	}
	rank := make(map[string]int, len(periods))
	for at, period := range periods {
		rank[strings.ToLower(period)] = at
	}
	out := draft
	out.Sections = slices.Clone(draft.Sections)
	slices.SortStableFunc(out.Sections, func(a, b draftSection) int {
		return rankOf(rank, a) - rankOf(rank, b)
	})
	return out
}

func rankOf(rank map[string]int, section draftSection) int {
	if at, ok := rank[strings.ToLower(strings.TrimSpace(section.Period))]; ok {
		return at
	}
	return len(rank)
}
