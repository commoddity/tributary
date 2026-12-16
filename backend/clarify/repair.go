package clarify

import (
	"strings"
)

func RepairCitationForm(draft string, passages []Passage) (string, int) {
	if draft == "" || len(passages) == 0 {
		return draft, 0
	}
	out, vague := repairVagueSubjects(draft, passages)
	out, leads := repairLeadingMarkers(out)
	return out, vague + leads
}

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

// replaceVagueSubjectsLine rewrites a vague subject that opens a sentence or a
// heading. A mid-sentence reference such as "is the passage that…" stays as the
// model wrote it: substituting a work list there produces broken grammar.
func replaceVagueSubjectsLine(line, named string) string {
	if checkedSources.MatchString(line) {
		return line
	}
	isHeading := headingLine.MatchString(line)
	locs := vagueSubject.FindAllStringIndex(line, -1)
	if len(locs) == 0 {
		return line
	}
	var b strings.Builder
	last := 0
	for _, loc := range locs {
		if !subjectAtSentenceStart(line, loc[0], isHeading) {
			continue
		}
		b.WriteString(line[last:loc[0]])
		b.WriteString(named)
		last = loc[1]
	}
	if last == 0 {
		return line
	}
	b.WriteString(line[last:])
	return b.String()
}

func subjectAtSentenceStart(line string, start int, isHeading bool) bool {
	if isHeading {
		return true
	}
	prefix := strings.TrimSpace(line[:start])
	if prefix == "" {
		return true
	}
	last := prefix[len(prefix)-1]
	return last == '.' || last == '!' || last == '?' || last == ':' || last == ';'
}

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
		joined := prev
		if !strings.HasSuffix(joined, ".") && !strings.HasSuffix(joined, "!") && !strings.HasSuffix(joined, "?") {
			joined += ","
		} else {
			joined = strings.TrimSuffix(joined, ".")
		}
		out[prevAt] = joined + ", and [" + m[1] + "] " + lowerFirst(rest)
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
	if len(r) > 1 && r[0] >= 'A' && r[0] <= 'Z' && r[1] >= 'A' && r[1] <= 'Z' {
		return s
	}
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 'a' - 'A'
	}
	return string(r)
}
