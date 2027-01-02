// Mechanical checks shared by the clarification and research report paths:
// sentence splitting, specific grounding, quote verification and citation presence.
package clarify

import (
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/reading"
)

// GroundingFinding names one ungrounded or structurally weak item in prose.
type GroundingFinding struct {
	Reason string
	Value  string
}

const (
	// GroundingFigure means a year, figure, count or percentage is absent from the
	// passages cited on that sentence.
	GroundingFigure = "ungrounded_figure"
	// GroundingQuote means a quotation is absent from the passages cited on that
	// sentence.
	GroundingQuote = "ungrounded_quote"
)

var (
	// inferenceMarker matches language marking a sentence as reasoning rather than
	// a finding: such a sentence need not cite a passage.
	inferenceMarker = regexp.MustCompile(`(?i)\b(this implies|which implies|implies that|suggests that|` +
		`read together|taken together|by implication|cannot settle|do not settle|` +
		`does not settle|leaves open|left open|remains open|unclear whether)\b`)
	// transitionSentence matches prose that only connects or frames.
	transitionSentence = regexp.MustCompile(`(?i)^\s*(in contrast|by contrast|however|moreover|furthermore|` +
		`meanwhile|conversely|on the other hand|taken together|as a result)\b`)
	// headingPrefix matches an ATX or standalone bold heading line.
	headingPrefix = regexp.MustCompile(`^\s*(#{1,6}\s|\*\*[^*]+\*\*\s*$)`)
	// quotedSpanPattern matches double-quoted spans long enough to verify.
	quotedSpanPattern = regexp.MustCompile(`"([^"\n]{20,400})"`)
	// figureTokenPattern matches years, decimals, comma-grouped counts and percentages.
	figureTokenPattern = regexp.MustCompile(`\b(\d{4}|\d[\d,]*\.\d+%?|\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?%)`)
	// vagueContradictionSubject matches "the passages", "the corpus" and relatives.
	vagueContradictionSubject = regexp.MustCompile(`(?i)\b(the|these|those|both)\s+(passages?|corpus|sources?|readings?|texts?)\b`)
	reportedSpeechClaim       = regexp.MustCompile(`(?i)\b(reports?|reported|reporting|according to|as quoted by)\b`)
	namedViewClaim            = regexp.MustCompile(`(?i)\bin\s+(.+?)(?:'s|’s)\s+view\b`)
	// markerToken matches one bracketed citation marker.
	markerToken = regexp.MustCompile(`\[\d{1,9}\]`)
	// attributedName matches a capitalised name used as the author of a claim:
	// "Hecht's account", "Rodney argues", "as Lauesen reads it".
	attributedName = regexp.MustCompile(`\b([A-Z][a-z]{2,})(?:'s|’s)?\s+(?:account|argument|analysis|reading|work|book|study|history|thesis|framework|critique|essay|chapter|report|observes|argues|writes|notes|records|shows|finds|adds|explains|describes|reads|calls|contends|maintains|suggests|reports|documents|identifies|locates|traces)\b`)
	// nameInPassage accepts a name as present when the passage carries it, with or
	// without a trailing plural or possessive.
	nameBoundary = regexp.MustCompile(`[^a-z]`)
)

// UngroundedName reports whether a sentence attributes a claim to a surname that
// the passages cited on that sentence do not carry. A name whose stem matches an
// author the passage names is accepted, so "Hecht's" covers "Hecht" and
// "Nkrumah's" covers "Nkrumah"; a different surname is a fabrication.
func UngroundedName(sentence string, citedAuthors []string, citedTexts []string) string {
	if len(citedTexts) == 0 && len(citedAuthors) == 0 {
		return ""
	}
	joined := strings.ToLower(strings.Join(citedTexts, " "))
	known := make([]string, 0, len(citedAuthors))
	for _, author := range citedAuthors {
		known = append(known, strings.ToLower(strings.TrimSpace(author)))
	}
	seen := make(map[string]bool)
	for _, m := range attributedName.FindAllStringSubmatch(sentence, -1) {
		name := m[1]
		lower := strings.ToLower(name)
		if seen[lower] || genericName(lower) {
			continue
		}
		seen[lower] = true
		if namePresent(lower, joined, known) {
			continue
		}
		return name
	}
	return ""
}

func genericName(lower string) bool {
	switch lower {
	case "the", "this", "that", "these", "those", "his", "her", "their", "its",
		"one", "each", "both", "some", "such", "another", "other", "same",
		"first", "second", "third", "later", "earlier", "recent", "modern",
		"western", "soviet", "chinese", "british", "american", "african":
		return true
	}
	return false
}

func namePresent(lower, joined string, known []string) bool {
	stem := strings.TrimSuffix(strings.TrimSuffix(lower, "s"), "'")
	if stem == "" {
		return true
	}
	for _, author := range known {
		if strings.Contains(author, stem) || strings.Contains(stem, author) {
			return true
		}
	}
	for start := 0; ; {
		at := strings.Index(joined[start:], stem)
		if at < 0 {
			return false
		}
		at += start
		end := at + len(stem)
		beforeOK := at == 0 || !nameBoundary.MatchString(joined[at-1:at])
		afterOK := end >= len(joined) || !nameBoundary.MatchString(joined[end:end+1])
		if beforeOK && afterOK {
			return true
		}
		start = at + 1
	}
}

// SplitSentences splits a paragraph at terminal punctuation, keeping punctuation,
// closing quotes and citation markers attached to their sentence. Headings stay
// whole, and a quotation spanning sentences is not cut in two.
func SplitSentences(text string) []string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}
	if headingPrefix.MatchString(trimmed) {
		return []string{trimmed}
	}
	runes := []rune(trimmed)
	var out []string
	var b strings.Builder
	inQuote := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		b.WriteRune(r)
		if r == '"' {
			inQuote = !inQuote
			continue
		}
		if inQuote || (r != '.' && r != '!' && r != '?') {
			continue
		}
		if r == '.' && isAbbreviation(runes, i) {
			continue
		}
		j := i
		for j+1 < len(runes) && strings.ContainsRune("\"'”’)]", runes[j+1]) {
			j++
			b.WriteRune(runes[j])
			if runes[j] == '"' {
				inQuote = !inQuote
			}
		}
		k := j + 1
		if k < len(runes) && runes[k] != ' ' && runes[k] != '\t' && runes[k] != '\n' {
			i = j
			continue
		}
		for k < len(runes) && (runes[k] == ' ' || runes[k] == '\t' || runes[k] == '\n') {
			k++
		}
		if k >= len(runes) {
			break
		}
		if !startsSentence(runes[k]) && runes[k] != '[' {
			i = j
			continue
		}
		var tail []rune
		for k < len(runes) && runes[k] == '[' {
			end := k + 1
			for end < len(runes) && runes[end] >= '0' && runes[end] <= '9' {
				end++
			}
			if end >= len(runes) || runes[end] != ']' {
				break
			}
			tail = append(tail, runes[k:end+1]...)
			k = end + 1
			for k < len(runes) && (runes[k] == ' ' || runes[k] == '\t' || runes[k] == '\n') {
				k++
			}
		}
		b.WriteString(string(tail))
		if part := strings.TrimSpace(b.String()); part != "" {
			out = append(out, part)
		}
		b.Reset()
		i = k - 1
	}
	if tail := strings.TrimSpace(b.String()); tail != "" {
		out = append(out, tail)
	}
	if len(out) == 0 {
		return []string{trimmed}
	}
	return out
}

var sentenceAbbreviations = map[string]bool{
	"e.g": true, "i.e": true, "cf": true, "vs": true, "etc": true,
	"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true,
	"st": true, "no": true, "vol": true, "ch": true, "pp": true,
	"u.s": true, "u.k": true, "u.n": true, "jr": true, "sr": true,
}

func isAbbreviation(runes []rune, dot int) bool {
	end := dot
	start := dot
	for start > 0 && (isLetter(runes[start-1]) || runes[start-1] == '.') {
		start--
	}
	word := strings.ToLower(strings.TrimSuffix(string(runes[start:end]), "."))
	if sentenceAbbreviations[word] {
		return true
	}
	if len([]rune(word)) == 1 && dot > 0 && runes[dot-1] >= 'A' && runes[dot-1] <= 'Z' {
		return true
	}
	if isDottedAbbreviation(runes, dot) {
		return true
	}
	return false
}

func isDottedAbbreviation(runes []rune, dot int) bool {
	if dot+2 < len(runes) && isLetter(runes[dot+1]) && runes[dot+2] == '.' {
		return true
	}
	return dot > 0 && runes[dot-1] == '.' && dot+2 < len(runes) && isLetter(runes[dot+1]) && runes[dot+2] == '.'
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func startsSentence(r rune) bool {
	return isLetter(r) || (r >= '0' && r <= '9') || r == '"' || r == '“' || r == '('
}

// SentenceIsExempt reports whether a sentence may carry no citation: a question
// or heading, a pure transition, an inference marked as reasoning, or a limiting
// sentence about what the evidence cannot show.
func SentenceIsExempt(sentence string) bool {
	trimmed := strings.TrimSpace(sentence)
	if trimmed == "" {
		return true
	}
	if strings.HasSuffix(trimmed, "?") || headingPrefix.MatchString(trimmed) {
		return true
	}
	if transitionSentence.MatchString(trimmed) || inferenceMarker.MatchString(trimmed) {
		return true
	}
	return limitingSentence.MatchString(trimmed) || checkedSources.MatchString(trimmed)
}

// SentenceGrounding checks one sentence against the combined text of the passages
// cited on it. Figures and quotations absent from those passages are returned as
// findings.
func SentenceGrounding(sentence string, citedTexts []string) []GroundingFinding {
	clean := markerToken.ReplaceAllString(sentence, " ")
	joined := strings.Join(citedTexts, " ")
	lowerJoined := strings.ToLower(joined)
	seen := make(map[string]bool, 6)
	var out []GroundingFinding
	add := func(reason, value string) {
		if value == "" || seen[reason+"\x00"+value] {
			return
		}
		seen[reason+"\x00"+value] = true
		out = append(out, GroundingFinding{Reason: reason, Value: value})
	}
	for _, fig := range figureTokenPattern.FindAllString(clean, -1) {
		if !figureInPassage(fig, lowerJoined) {
			add(GroundingFigure, fig)
		}
	}
	for _, m := range quotedSpanPattern.FindAllStringSubmatch(clean, -1) {
		q := strings.TrimSpace(m[1])
		if q == "" || strings.Contains(q, "[") {
			continue
		}
		if strings.Count(q, " ")+1 < minQuoteWords {
			continue
		}
		if !reading.QuoteAppears(q, joined) {
			add(GroundingQuote, q)
		}
	}
	return out
}

func figureInPassage(fig, lowerPassage string) bool {
	f := strings.ToLower(strings.TrimSpace(fig))
	if f == "" {
		return true
	}
	for start := 0; ; {
		at := strings.Index(lowerPassage[start:], f)
		if at < 0 {
			return false
		}
		at += start
		end := at + len(f)
		beforeOK := at == 0 || !isFigureRune(rune(lowerPassage[at-1]))
		afterOK := end >= len(lowerPassage) || !isFigureRune(rune(lowerPassage[end]))
		if beforeOK && afterOK {
			return true
		}
		start = at + 1
	}
}

func isFigureRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z')
}

// SentenceNeedsCitation reports whether a factual sentence carries no citation
// marker and is not covered by an exemption. A sentence whose cited passages
// resolved is not flagged.
func SentenceNeedsCitation(sentence string, resolved bool) bool {
	if resolved || SentenceIsExempt(sentence) {
		return false
	}
	return !markerToken.MatchString(sentence)
}

// VagueContradictionSubject reports whether a contradiction note names only "the
// passages" or "the corpus" rather than works or actors.
func VagueContradictionSubject(note string) bool {
	trimmed := strings.TrimSpace(note)
	if trimmed == "" {
		return false
	}
	return vagueContradictionSubject.MatchString(trimmed) && !limitingSentence.MatchString(trimmed)
}

// ReportedContradictionClaim reports whether a contradiction side only reports
// another author's view rather than asserting the claim itself.
func ReportedContradictionClaim(claim string, authors []string) bool {
	trimmed := strings.TrimSpace(claim)
	if trimmed == "" {
		return false
	}
	if reportedSpeechClaim.MatchString(trimmed) {
		return true
	}
	match := namedViewClaim.FindStringSubmatch(trimmed)
	if len(match) != 2 {
		return false
	}
	name := strings.ToLower(strings.TrimSpace(match[1]))
	if name == "" || name == "the author" || name == "the writer" || name == "the passage" || name == "the work" {
		return false
	}
	for _, author := range authors {
		folded := strings.ToLower(strings.TrimSpace(author))
		if folded == "" {
			continue
		}
		if strings.Contains(folded, name) || strings.Contains(name, folded) {
			return false
		}
	}
	return true
}

// SameEvidenceSides reports whether two contradiction sides cite identical
// passage-id sets.
func SameEvidenceSides(a, b []int64) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	as := make(map[int64]bool, len(a))
	for _, id := range a {
		as[id] = true
	}
	bs := make(map[int64]bool, len(b))
	for _, id := range b {
		bs[id] = true
	}
	if len(as) != len(bs) {
		return false
	}
	for id := range as {
		if !bs[id] {
			return false
		}
	}
	return true
}
