package clarify

import (
	"regexp"
	"strings"
)

// AttributionIssue names one place an answer breaks the naming rule.
type AttributionIssue struct {
	// N is the passage number the offending marker referenced.
	N int
	// Reason is a short code, for logs and for counting across answers.
	Reason string
}

// Reason codes.
const (
	// ReasonLeader means a sentence opens with a bare marker, as in
	// "[1] says the collective worker is capital's own product." The reader
	// learns nothing until they click, and the prose does not say whose claim
	// it is.
	ReasonLeader = "marker_leads_sentence"
	// ReasonVagueSubject means the prose says "the passages" or "the corpus"
	// where a named work belongs, as in "The passages establish that…".
	ReasonVagueSubject = "vague_subject"
)

// sentenceStart is the punctuation that opens a new sentence in model prose.
// It is deliberately conservative: a marker after a semicolon, a colon or a
// dash is mid-sentence and fine, and treating those as sentence starts would
// flag ordinary writing.
var (
	// leaderPattern matches a marker that opens the answer.
	leaderPattern = regexp.MustCompile(`^\[(\d+)\]`)
	// afterStop matches sentence-ending punctuation, optional closing quotes, and
	// whitespace, immediately before a marker — but only when the punctuation
	// ends a sentence of the answer's own prose. A marker right after a closing
	// quotation mark is the "quote then marker" citation form, which is correct,
	// so a quote-terminated span is excluded.
	afterStop = regexp.MustCompile(`[.!?]["'”’)]*\s+\[(\d+)\]`)
	// headingLine matches an ATX heading, where a leading marker is a label
	// rather than a sentence subject and reads acceptably.
	headingLine = regexp.MustCompile(`^\s*#{1,6}\s`)
	// vagueSubject matches "the passages" and its relatives where a name belongs.
	// The prompt forbids the phrasing; the model keeps using it, so it is counted
	// rather than trusted. Two exceptions are handled by the checks below: a
	// closing limitation, and an honest reference to what was actually searched.
	vagueSubject = regexp.MustCompile(`(?i)\b(the|these|those|both)\s+(passages?|corpus|sources?|readings?|texts?)\b`)
	// limitingSentence recognises the closing "what the corpus does not establish"
	// move, where speaking of the corpus as a whole is accurate.
	//
	// The verb list has to cover how a report actually states a limit. Measured on the
	// stored reports, a narrower list missed "cannot be assessed", "do not provide",
	// "cannot be settled", "does not resolve" and "do not reconcile", so seven honest
	// limitations still counted as citation faults.
	limitingSentence = regexp.MustCompile(`(?i)\b(does not|do not|not|never|cannot|unable to|insufficient)\b` +
		`.*\b(establish|show|support|contain|cover|say|settle|give|assess|provide|resolve|` +
		`reconcile|explain|supply|test|determine|confirm|decide|answer|judge)`)
	// checkedSources matches "the texts I have checked" and similar, which states
	// what was searched rather than hiding a name. Replacing it with titles would
	// make the sentence false.
	checkedSources = regexp.MustCompile(`(?i)\b(the|these|those)\s+(texts?|sources?|works?)\s+(I|we)\s+(have\s+)?(checked|searched|read|examined)\b`)
	// anyMarker matches a citation marker anywhere on a line.
	//
	// A line that carries one is synthesis: the reader can follow the link, so "these
	// passages suggest" is not an unsupported claim. Measured on the stored reports,
	// 32 of 50 lines this rule flagged cited a marker, which made the dimension
	// report 13 of 14 real reports as failing on ordinary prose.
	anyMarker = regexp.MustCompile(`\[\d{1,9}\]`)
)

// AttributionIssues reports where an answer breaks the citation naming rule.
//
// Two faults are mechanical enough for a substring check: a marker must not open a
// sentence, and an uncited line must not say "the passages" where a work belongs.
// Whether the first mention of a work gives the author in full and the title, and
// later mentions the surname alone, is a judgment about prose that a substring check
// cannot make — the judge scores that, and this function must not pretend to.
//
// The check exists because the prompt alone did not hold: an answer passed
// verification with every marker valid while opening sentences with "[1]" and "[2]"
// throughout, which is exactly the shape readers objected to.
func AttributionIssues(answer string) []AttributionIssue {
	var out []AttributionIssue
	inFence := false
	for _, line := range strings.Split(answer, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			continue
		}
		if inFence || trim == "" {
			continue
		}
		// A heading may carry a marker as a label, and it names what follows rather
		// than making a claim, so neither rule counts it.
		isHeading := headingLine.MatchString(line)
		if !isHeading {
			if m := leaderPattern.FindStringSubmatch(trim); m != nil {
				if n := atoi(m[1]); n > 0 {
					out = append(out, AttributionIssue{N: n, Reason: ReasonLeader})
				}
				continue
			}
			for _, m := range afterStop.FindAllStringSubmatchIndex(line, -1) {
				// Skip the marker if it is closing a quotation: `!" [10]` is the
				// correct quote-then-marker form, not a sentence that opens with a
				// number.
				if closesQuote(line, m[0], m[1]) {
					continue
				}
				if n := atoi(line[m[2]:m[3]]); n > 0 {
					out = append(out, AttributionIssue{N: n, Reason: ReasonLeader})
				}
			}
		}
		// The vague-subject rule only counts a line with no citation on it. A cited
		// line is synthesis the reader can follow, and counting those made the check
		// report ordinary prose as a citation fault.
		if !isHeading && !anyMarker.MatchString(line) &&
			vagueSubject.MatchString(line) &&
			!limitingSentence.MatchString(line) &&
			!checkedSources.MatchString(line) {
			out = append(out, AttributionIssue{Reason: ReasonVagueSubject})
		}
	}
	return out
}
