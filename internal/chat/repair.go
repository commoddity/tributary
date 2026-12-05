package chat

import (
	"strings"
)

// RepairCitationForm rewrites the citation-form faults a draft can have without
// changing its meaning.
//
// It exists because the naming rule is partly mechanical, and a model told the
// rule still broke it in every measured run: it wrote "the passages" in the
// closing limitation, and opened paragraphs with a bare marker. Both are
// rewritable without knowing anything about the subject, so the code does them
// instead of paying for another generation.
//
// It deliberately fixes only what it can do faithfully:
//
//   - "the passages"/"the corpus"/"the sources" become the works actually cited,
//     named from the passages the model was given.
//   - A sentence that opens with a bare marker is joined to the sentence before
//     it, so the marker follows a claim instead of leading one.
//
// It does not expand a deficient first mention. That was tried: substituting the
// passage's "Author, *Title*" for a bare surname works on a single citation but
// corrupts a sentence that lists several works ("... *Capital I*, E. Ahmet Tonak
// and Sungur Savran, *The World in Economic Depression*, ... support is a sharing
// of ground"), and there is no reliable way to tell a list from prose. A missing
// title is reported by AttributionIssues and judged by the rubric instead of
// being patched badly.
func RepairCitationForm(draft string, passages []Passage) (string, int) {
	if draft == "" || len(passages) == 0 {
		return draft, 0
	}
	out, vague := repairVagueSubjects(draft, passages)
	out, leads := repairLeadingMarkers(out)
	return out, vague + leads
}

// repairVagueSubjects replaces "the passages" and its relatives with the works
// the answer actually cites.
//
// The substitution is skipped when the cited-work list is long *and* the phrase
// is being used as a list subject: "The relation *Capital III*, *Capital I*,
// E. Ahmet Tonak and Sungur Savran … support is a sharing of ground" is a sentence
// nobody would write. Up to four works the swap reads correctly, which covers the
// measured failures ("these texts do not make one argument", "## Where the sources
// stop").
func repairVagueSubjects(draft string, passages []Passage) (string, int) {
	named, count := citedWorks(draft, passages)
	if named == "" || count > 4 {
		return draft, 0
	}
	var b strings.Builder
	fixes := 0
	for _, line := range strings.Split(draft, "\n") {
		rewritten := replaceVagueSubjectsLine(line, named)
		if rewritten != line {
			fixes++
		}
		b.WriteString(rewritten)
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n") + trailingNewline(draft), fixes
}

func trailingNewline(s string) string {
	if strings.HasSuffix(s, "\n") {
		return "\n"
	}
	return ""
}

// replaceVagueSubjectsLine rewrites one line.
//
// The substitution is a plain noun-phrase swap. An earlier version tried a
// "neither X nor Y" form for the closing limitation and produced "neither *Capital*
// and *Accumulation* do not settle the point" — a double negative. A plain
// substitution reads correctly in both the affirmative and the negative case, so
// that is what it does.
func replaceVagueSubjectsLine(line, named string) string {
	if checkedSources.MatchString(line) {
		return line
	}
	return vagueSubject.ReplaceAllStringFunc(line, func(string) string {
		return named
	})
}

// citedWorks names the distinct works an answer cites, in the order their first
// marker appears, joined for prose. It also returns the count, so a caller can
// decide whether the list is short enough to substitute.
//
// Distinct works, not distinct passages: the same book is often supplied as two
// passages, and citing both would otherwise inflate the count and defeat the
// substitution — a measured answer citing six works produced a list of eight.
func citedWorks(draft string, passages []Passage) (string, int) {
	byN := make(map[int]Passage, len(passages))
	for _, p := range passages {
		byN[p.Number] = p
	}
	seenPassage := make(map[int]struct{}, len(passages))
	seenWork := make(map[string]struct{}, len(passages))
	var names []string
	for _, ref := range ParseCitations(draft) {
		if _, dup := seenPassage[ref.N]; dup {
			continue
		}
		seenPassage[ref.N] = struct{}{}
		p, ok := byN[ref.N]
		if !ok {
			continue
		}
		key := p.Title
		if key == "" {
			key = WorkName(p)
		}
		if _, dup := seenWork[key]; dup {
			continue
		}
		seenWork[key] = struct{}{}
		names = append(names, WorkName(p))
	}
	switch len(names) {
	case 0:
		return "", 0
	case 1:
		return names[0], 1
	case 2:
		return names[0] + " and " + names[1], 2
	default:
		return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1], len(names)
	}
}

// WorkName is the short prose name for a passage's work: its title in italics,
// or the author when the corpus recorded no title.
func WorkName(p Passage) string {
	if title := strings.TrimSpace(p.Title); title != "" {
		return "*" + title + "*"
	}
	if len(p.Authors) > 0 {
		return p.Authors[0]
	}
	return "the cited work"
}

// repairLeadingMarkers rewrites a sentence that opens with a marker so the marker
// follows a claim.
//
// Two shapes are handled, and neither changes what the sentence asserts:
//
//   - When a previous sentence exists, the two are joined and the marker is placed
//     after the first clause of the former opening sentence: "[2] shows the same
//     movement in the accounts" becomes "…, and [2] shows the same movement in the
//     accounts". The joining word keeps the grammar readable.
//   - With no previous sentence, the marker moves to follow the first clause.
func repairLeadingMarkers(draft string) (string, int) {
	lines := strings.Split(draft, "\n")
	fixed := 0
	var out []string
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "```") {
			out = append(out, line)
			continue
		}
		m := leaderPattern.FindStringSubmatch(trim)
		if m == nil {
			out = append(out, line)
			continue
		}
		rest := strings.TrimSpace(trim[len(m[0]):])
		if rest == "" {
			out = append(out, line)
			continue
		}
		rest = upperFirst(rest)
		// Look back past blank lines: paragraphs are separated by one, and the
		// previous sentence is still the thing the marker should follow.
		prevAt := len(out) - 1
		for prevAt >= 0 && strings.TrimSpace(out[prevAt]) == "" {
			prevAt--
		}
		if prevAt < 0 {
			out = append(out, moveMarkerInside(rest, m[1]))
			fixed++
			continue
		}
		prev := strings.TrimRight(out[prevAt], " \t")
		// Join with "and", which is a grammatical continuation and adds no words
		// of its own. The marker keeps its place in the clause.
		joined := prev
		if !strings.HasSuffix(joined, ".") && !strings.HasSuffix(joined, "!") && !strings.HasSuffix(joined, "?") {
			joined += ","
		} else {
			joined = strings.TrimSuffix(joined, ".")
		}
		out[prevAt] = joined + ", and [" + m[1] + "] " + lowerFirst(rest)
		// Drop the line the marker came from; its content moved up.
		fixed++
	}
	return strings.Join(out, "\n"), fixed
}

// moveMarkerInside puts a marker after the first clause of a sentence that has no
// preceding sentence to attach to.
func moveMarkerInside(sentence, n string) string {
	for _, sep := range []string{", ", "; ", " — "} {
		if i := strings.Index(sentence, sep); i > 0 {
			return sentence[:i] + " [" + n + "]" + sentence[i:]
		}
	}
	words := strings.Fields(sentence)
	if len(words) < 3 {
		return sentence + " [" + n + "]"
	}
	at := len(words) / 2
	return strings.Join(words[:at], " ") + " [" + n + "] " + strings.Join(words[at:], " ")
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
	}
	return string(r)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	// Only lower a first word that is not a proper noun we cannot recognise: a
	// leading marker or a lower-case article is safe, an author name is not.
	if len(r) > 1 && r[0] >= 'A' && r[0] <= 'Z' && r[1] >= 'A' && r[1] <= 'Z' {
		return s
	}
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 'a' - 'A'
	}
	return string(r)
}
