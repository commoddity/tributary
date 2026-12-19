// Package research runs a question through plan, harvest, write and review.
package research

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/search"
)

// JobScopeRequest is a create's scope as sent. Nil Kinds resolves to every held
// kind except other; the bool pointers keep an omitted field distinct from an
// explicit false, since reading omitted as false would narrow every default.
type JobScopeRequest struct {
	Kinds             []string
	IncludeJournalism *bool
	NewsMode          string
	PublishedAfter    *time.Time
	PublishedBefore   *time.Time
	RangeStated       *bool
}

// ResolveJobScope turns a create's request into the ceiling the job will store.
// It refuses a shape the harvest could not search rather than storing it.
func ResolveJobScope(req JobScopeRequest, facets search.Facets) (store.JobScope, error) {
	kinds, err := resolveKinds(req.Kinds, facets)
	if err != nil {
		return store.JobScope{}, err
	}
	if req.PublishedAfter != nil && req.PublishedBefore != nil && req.PublishedAfter.After(*req.PublishedBefore) {
		return store.JobScope{}, ErrScopeInvertedRange
	}
	if !rangeStated(req.RangeStated) && (req.PublishedAfter != nil || req.PublishedBefore != nil) {
		return store.JobScope{}, ErrScopeRangeSilent
	}
	mode, err := resolveNewsMode(req)
	if err != nil {
		return store.JobScope{}, err
	}
	if err := checkNewsAgainstCorpus(mode, kinds, facets); err != nil {
		return store.JobScope{}, err
	}
	return store.JobScope{
		IncludeJournalism: mode != store.NewsExclude,
		NewsMode:          mode,
		Kinds:             kinds,
		PublishedAfter:    req.PublishedAfter,
		PublishedBefore:   req.PublishedBefore,
		RangeStated:       rangeStated(req.RangeStated),
	}, nil
}

func resolveNewsMode(req JobScopeRequest) (string, error) {
	switch req.NewsMode {
	case "":
		if req.IncludeJournalism != nil && !*req.IncludeJournalism {
			return store.NewsExclude, nil
		}
		return store.NewsAll, nil
	case store.NewsAll, store.NewsOnly, store.NewsExclude:
		return req.NewsMode, nil
	default:
		return "", ErrScopeUnknownNewsMode
	}
}

func checkNewsAgainstCorpus(mode string, kinds []string, facets search.Facets) error {
	if mode == store.NewsOnly && facets.Counts.Journalism == 0 {
		return ErrScopeNoJournalism
	}
	if mode != store.NewsExclude {
		return nil
	}
	if facets.Counts.Journalism == 0 {
		return nil
	}
	if len(kinds) == 0 || len(facets.Kinds) == 0 {
		return nil
	}
	var chosen int64
	for _, facet := range facets.Kinds {
		if !slices.Contains(kinds, facet.Kind) {
			continue
		}
		if facet.Count > 0 {
			chosen += facet.Count
		}
	}
	if chosen > 0 && chosen <= facets.Counts.Journalism {
		return ErrScopeOnlyJournalism
	}
	return nil
}

func newsExcluded(scope store.JobScope) bool {
	if scope.NewsMode == store.NewsExclude {
		return true
	}
	return scope.NewsMode == "" && !scope.IncludeJournalism
}

func newsOnly(scope store.JobScope) bool {
	return scope.NewsMode == store.NewsOnly
}

func rangeStated(stated *bool) bool {
	return stated == nil || *stated
}

func resolveKinds(chosen []string, facets search.Facets) ([]string, error) {
	held := make(map[string]bool, len(facets.Kinds))
	for _, facet := range facets.Kinds {
		if facet.Kind != string(contract.KindOther) && facet.Count > 0 {
			held[facet.Kind] = true
		}
	}
	if chosen == nil {
		out := make([]string, 0, len(held))
		for kind := range held {
			out = append(out, kind)
		}
		slices.Sort(out)
		if len(out) == 0 {
			return nil, ErrScopeEmptyKinds
		}
		return out, nil
	}
	if len(chosen) == 0 {
		return nil, ErrScopeEmptyKinds
	}
	seen := make(map[string]bool, len(chosen))
	out := make([]string, 0, len(chosen))
	for _, kind := range chosen {
		kind = strings.TrimSpace(kind)
		if seen[kind] {
			return nil, fmt.Errorf("%w: %s", ErrScopeRepeatedKind, kind)
		}
		seen[kind] = true
		if kind == string(contract.KindOther) {
			return nil, ErrScopeOtherKind
		}
		if !held[kind] {
			return nil, fmt.Errorf("%w: %s", ErrScopeUnknownKind, kind)
		}
		out = append(out, kind)
	}
	slices.Sort(out)
	return out, nil
}
