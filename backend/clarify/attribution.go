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
	ReasonLeader = "marker_leads_sentence"
	// ReasonVagueSubject means the prose says "the passages" or "the corpus"
	// where a named work belongs, as in "The passages establish that…".
	ReasonVagueSubject = "vague_subject"
)

// sentenceStart is the punctuation that opens a new sentence in model prose.
var (
	// leaderPattern matches a marker that opens the answer.
	leaderPattern = regexp.MustCompile(`^\[(\d+)\]`)
	afterStop     = regexp.MustCompile(`[.!?]["'”’)]*\s+\[(\d+)\]`)
	// headingLine matches an ATX heading, where a leading marker is a label
	// rather than a sentence subject and reads acceptably.
	headingLine = regexp.MustCompile(`^\s*#{1,6}\s`)
	// questionHeading opens a section of open questions: a question is not a claim,
	// so it needs no citation and a vague noun in it is not evasion.
	questionHeading = regexp.MustCompile(`(?i)^\s*#{1,6}\s+(open questions|what the corpus did not answer)\b`)
	// vagueSubject matches "the passages" and its relatives where a name belongs.
	vagueSubject = regexp.MustCompile(`(?i)\b(the|these|those|both)\s+(passages?|corpus|sources?|readings?|texts?)\b`)
	// boldLeadIn matches a line that is only a bold label, which names a section
	// rather than opening a claim, the same way an ATX heading does.
	boldLeadIn = regexp.MustCompile(`^\s*(\*\*|__)[^*_]+(\*\*|__)`)
	// evidenceFrame marks prose that states what the supplied evidence contains. It
	// names the boundary of the evidence set instead of substituting for a work.
	evidenceFrame = regexp.MustCompile(`(?i)\b(in|from|among|across)\s+(the\s+)?(evidence|passages?|sources?|corpus|texts?)\s+(given|supplied|provided|here|above|below)\b` +
		`|\b(in|from)\s+(the\s+)?(evidence|passages?|sources?)\s+(given|supplied|provided)\b`)
	limitingSentence = regexp.MustCompile(`(?i)\b(does not|do not|did not|not|never|cannot|unable to|insufficient|without)\b` +
		`.*\b(establish|show|support|contain|cover|say|settle|give|assess|provide|resolve|` +
		`reconcile|explain|supply|test|determine|confirm|decide|answer|judge|examine|` +
		`adjudicat|choos|separat|dat|attribut|mention|discuss|address|raise|elaborat|spell out|detail)`)
	checkedSources = regexp.MustCompile(`(?i)\b(the|these|those)\s+(texts?|sources?|works?)\s+(I|we)\s+(have\s+)?(checked|searched|read|examined)\b`)
	// anyMarker matches a citation marker anywhere on a line.
	anyMarker = regexp.MustCompile(`\[\d{1,9}\]`)
)

// AttributionIssues reports where an answer breaks the citation naming rule.
func AttributionIssues(answer string) []AttributionIssue {
	var out []AttributionIssue
	inFence := false
	inQuestions := false
	for _, line := range strings.Split(answer, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			continue
		}
		if inFence || trim == "" {
			continue
		}
		isHeading := headingLine.MatchString(line)
		if isHeading {
			inQuestions = questionHeading.MatchString(line)
		} else if inQuestions {
			continue
		}
		if !isHeading {
			if m := leaderPattern.FindStringSubmatch(trim); m != nil {
				if n := atoi(m[1]); n > 0 {
					out = append(out, AttributionIssue{N: n, Reason: ReasonLeader})
				}
				continue
			}
			for _, m := range afterStop.FindAllStringSubmatchIndex(line, -1) {
				if closesQuote(line, m[0], m[1]) {
					continue
				}
				if n := atoi(line[m[2]:m[3]]); n > 0 {
					out = append(out, AttributionIssue{N: n, Reason: ReasonLeader})
				}
			}
		}
		if !isHeading && !boldLeadIn.MatchString(trim) && !anyMarker.MatchString(line) &&
			vagueSubject.MatchString(line) &&
			!limitingSentence.MatchString(line) &&
			!checkedSources.MatchString(line) &&
			!evidenceFrame.MatchString(line) {
			out = append(out, AttributionIssue{Reason: ReasonVagueSubject})
		}
	}
	return out
}
