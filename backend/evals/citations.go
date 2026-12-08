// Whether a report's citations resolve to a place a reader can open.
//
// This is the check a benchmark can report without needing a rubric: a count of references
// resolving to a named chapter or section, against zero for a system with no retrieval. It is a
// property of the citation payload, not of the prose, so it is counted in code and cannot be
// argued with by a model.
//
// The distinction it makes is real. A citation that names a work and a page-range is checkable; a
// citation that names only a title sends a reader to a whole book. A suite that reports a high
// faithfulness score while half its citations resolve to nothing is reporting the wrong thing.
package evals

import "strings"

// CitationResolvability counts how many of a run's citations point at a locatable place.
type CitationResolvability struct {
	// Total is every citation offered: one per passage the answer was given, since a passage the
	// answer did not cite is not a citation.
	Total int `json:"total"`
	// WithSection counts citations carrying a structural locator — a chapter or section path.
	WithSection int `json:"with_section"`
	// WithLink counts citations carrying a deep link a reader can follow.
	WithLink int `json:"with_link"`
	// WithText counts citations whose passage text was stored, so the claim can be checked
	// against what the citation points at rather than against the writer's summary of it.
	WithText int `json:"with_text"`
}

// Resolves reports whether every citation offered a locator.
func (c CitationResolvability) Resolves() bool { return c.Total > 0 && c.WithSection == c.Total }

// Rate is the proportion of citations carrying a section path, or zero when nothing was cited.
func (c CitationResolvability) Rate() float64 {
	if c.Total == 0 {
		return 0
	}
	return float64(c.WithSection) / float64(c.Total)
}

// Add accumulates another answer's counts.
func (c *CitationResolvability) Add(o CitationResolvability) {
	c.Total += o.Total
	c.WithSection += o.WithSection
	c.WithLink += o.WithLink
	c.WithText += o.WithText
}

// CitationResolvabilityOf counts one answer's citations.
//
// A citation with no section path is the finding, not an error: a work with no internal structure
// recorded — a short article stored as one section — legitimately has none, and the count says so
// rather than refusing to run.
func CitationResolvabilityOf(a Answer) CitationResolvability {
	out := CitationResolvability{Total: len(a.Passages)}
	for _, p := range a.Passages {
		if len(sectionPath(p.Section)) > 0 {
			out.WithSection++
		}
		if strings.TrimSpace(p.DeepLink) != "" {
			out.WithLink++
		}
		if strings.TrimSpace(p.Text) != "" {
			out.WithText++
		}
	}
	return out
}

// CitationResolvabilityOfAll counts every answer a run produced.
func CitationResolvabilityOfAll(answers []Answer) CitationResolvability {
	var out CitationResolvability
	for _, a := range answers {
		if a.Err != "" {
			continue
		}
		out.Add(CitationResolvabilityOf(a))
	}
	return out
}

// sectionPath drops empty elements, so a path recorded as [""] counts as no path rather than as
// a one-element one.
func sectionPath(path []string) []string {
	out := make([]string, 0, len(path))
	for _, p := range path {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
