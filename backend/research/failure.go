package research

import (
	"fmt"
	"strings"
)

// UnresolvedSentence says a report finished while its review still had work to do. It does
// not say what the remedy would have been: the list mixes gaps a search could fill with
// drafting faults a rewrite would fix, so naming either one misdescribes the other.
func UnresolvedSentence(gaps []string) string {
	const most = 3
	shown, more := gaps, 0
	if len(shown) > most {
		shown, more = shown[:most], len(gaps)-most
	}
	var b strings.Builder
	b.WriteString("The report is written, but its own review still had work to do and a plan gets two review rounds. Still open: ")
	b.WriteString(strings.Join(shown, " "))
	if more > 0 {
		fmt.Fprintf(&b, " (and %d more)", more)
	}
	b.WriteString(".")
	return b.String()
}

// ReviewLoopSentence is the line shown before a review round's work, so a report that
// changes afterwards has a stated reason in the thread above it.
func ReviewLoopSentence(gaps []string) string {
	return fmt.Sprintf(
		"The draft is written, and its own review found %d %s it would search again for. "+
			"Reading for those now, then the report is rewritten.",
		len(gaps), plural(len(gaps), "point", "points"),
	)
}

// RewriteSentence is the line shown before a review round rewrites the draft from evidence
// it already has, so a report that changes afterwards has a stated reason in the thread.
func RewriteSentence(notes []string) string {
	return fmt.Sprintf(
		"The draft is written, and its own review found %d %s where it claimed more than the evidence "+
			"supports. Rewriting it from the evidence already gathered; no new search.",
		len(notes), plural(len(notes), "place", "places"),
	)
}

func methodShapeSentence(method string) string {
	switch shapeFor(method).sectionKey {
	case sectionKindWork:
		return "No comparison was written: the report did not give each work its own section, so it came back as a survey instead. Running it again writes the same shape, so the way forward is a question or works the evidence can compare."
	case sectionKindPeriod:
		return "No timeline was written: the report's sections did not match the periods the plan set. Running it again writes the same shape; changing the periods in the plan is the way forward."
	default:
		return "The report came back in a shape this method does not use, so it was not stored. Running it again writes the same shape."
	}
}

func compareUncoveredTail(reason string) string {
	const marker = "Other works in your library that cover this topic include:"
	if idx := strings.Index(reason, marker); idx >= 0 {
		tail := strings.TrimSpace(reason[idx+len(marker):])
		tail = strings.TrimSpace(strings.TrimSuffix(tail, "."))
		if tail != "" {
			return "Other works in your library that cover this topic include: " + tail + ". Choosing one of them is the way forward."
		}
	}
	return "Choosing works that do address the question, or letting the search also use the corpus, is the way forward."
}

// FailureSentence turns an engine error into a sentence a reader can act on.
func FailureSentence(method, reason string) string {
	lower := strings.ToLower(reason)
	switch {
	case strings.Contains(lower, "compare_work_uncovered"):
		return "No comparison was written because one of the works you named has no passages that address this question. " + compareUncoveredTail(reason)
	case strings.Contains(lower, "no report object"),
		strings.Contains(lower, "report json"),
		strings.Contains(lower, "unexpected end of json"):
		return "The report could not be written: the model's reply was cut short or not in the expected shape. Running the research again usually fixes it."
	case strings.Contains(lower, "near-empty answer"),
		strings.Contains(lower, "returned no text"),
		strings.Contains(lower, "context deadline exceeded"):
		return "The model stopped responding before it finished. This is usually temporary; trying again is the next step."
	case strings.Contains(lower, "do not follow the method"),
		strings.Contains(lower, "report_shape"):
		return methodShapeSentence(method)
	case strings.Contains(lower, "no_evidence_news_scope"):
		return "The research found nothing it could cite: this question is limited to journalism documents, and this library's news outlets held no relevant passages. Widening the question, adding a source, or choosing All news outlets is the way forward."
	case strings.Contains(lower, "no_evidence_exclude_news"):
		return "The research found nothing it could cite: this question excludes journalism documents and the rest of the library held no relevant passages. Widening the question, adding a source, or allowing news outlets is the way forward."
	case strings.Contains(lower, "no evidence"),
		strings.Contains(lower, "no_evidence"):
		return "The research found nothing it could cite, so there was no report to write. Widening the question, or adding a source, is the way forward."
	case strings.Contains(lower, reasonFocusWorksUnavailable):
		return "You asked to read only the works you named, and this library holds none of them. Choosing works it does hold, or letting the search also use the corpus, is the way forward."
	case strings.Contains(lower, "plan_off_topic"):
		return "The follow-up plan came back about a different subject than the report it continues, so no report was written. Asking the follow-up again from the report, with the subject named in the question, is the way forward."
	case strings.Contains(lower, "evidence_over_budget"):
		return "The assembled evidence was too large to write from in one pass. Narrowing the question or the plan is the way forward."
	case strings.Contains(lower, "budget"):
		return "The job ran out of its budget before it could finish. Raise the job budget or narrow the question."
	case strings.Contains(lower, "unknown method"):
		return "The plan asked for a research method this instance does not have loaded."
	case strings.Contains(lower, "plan invalid"),
		strings.Contains(lower, "plan has"),
		strings.Contains(lower, "plan names"):
		return "The plan was rejected because it does not meet this instance's rules. Changing the plan and starting again is the way forward."
	case strings.Contains(lower, "canceled"), strings.Contains(lower, "cancelled"):
		return "The research was stopped before it finished."
	default:
		return "The research stopped before it finished. Trying again is the first thing to do; the technical detail has more."
	}
}

func FailureCode(reason string) string {
	lower := strings.ToLower(reason)
	switch {
	case strings.Contains(lower, "compare_work_uncovered"):
		return "compare_work_uncovered"
	case strings.Contains(lower, "no report object"),
		strings.Contains(lower, "report json"),
		strings.Contains(lower, "unexpected end of json"):
		return "report_unwritten"
	case strings.Contains(lower, "near-empty answer"),
		strings.Contains(lower, "returned no text"),
		strings.Contains(lower, "context deadline exceeded"):
		return "model_unavailable"
	case strings.Contains(lower, "do not follow the method"),
		strings.Contains(lower, "report_shape"):
		return "report_shape"
	case strings.Contains(lower, "no_evidence_news_scope"):
		return "no_evidence"
	case strings.Contains(lower, "no_evidence_exclude_news"):
		return "no_evidence"
	case strings.Contains(lower, "no evidence"), strings.Contains(lower, "no_evidence"):
		return "no_evidence"
	case strings.Contains(lower, reasonFocusWorksUnavailable):
		return reasonFocusWorksUnavailable
	case strings.Contains(lower, "evidence_over_budget"):
		return "evidence_over_budget"
	case strings.Contains(lower, "budget"):
		return "budget_exhausted"
	case strings.Contains(lower, "unknown method"):
		return "unknown_method"
	case strings.Contains(lower, "plan invalid"),
		strings.Contains(lower, "plan has"),
		strings.Contains(lower, "plan names"):
		return "plan_invalid"
	case strings.Contains(lower, "canceled"), strings.Contains(lower, "cancelled"):
		return "cancelled"
	default:
		return "internal"
	}
}

// RedactTechnical trims what a reader is shown as the technical detail.
func RedactTechnical(reason string) string {
	out := reason
	for _, marker := range []string{"Authorization:", "Bearer ", "api_key=", "apikey=", "token="} {
		out = redactMarker(out, marker)
	}
	return strings.TrimSpace(out)
}

// redactMarker replaces the value that follows one marker, and repeats to the end.
func redactMarker(in, marker string) string {
	var b strings.Builder
	rest := in
	for {
		at := strings.Index(strings.ToLower(rest), strings.ToLower(marker))
		if at < 0 {
			b.WriteString(rest)
			break
		}
		end := at + len(marker)
		b.WriteString(rest[:end])
		end = skipSpaces(&b, rest, end)
		if strings.HasSuffix(marker, ":") {
			schemeEnd := end
			for schemeEnd < len(rest) && !isTokenBreak(rest[schemeEnd]) {
				schemeEnd++
			}
			if isAuthScheme(rest[end:schemeEnd]) {
				b.WriteString(rest[end:schemeEnd])
				end = skipSpaces(&b, rest, schemeEnd)
			}
		}
		for end < len(rest) && !isTokenBreak(rest[end]) {
			end++
		}
		b.WriteString("[redacted]")
		rest = rest[end:]
	}
	return b.String()
}

// skipSpaces copies the separator between a marker and its value, so the
// redaction reads as the original with one word removed.
func skipSpaces(b *strings.Builder, rest string, at int) int {
	for at < len(rest) && (rest[at] == ' ' || rest[at] == '\t') {
		b.WriteByte(rest[at])
		at++
	}
	return at
}

// isAuthScheme reports whether a word names an HTTP auth scheme, which is safe to
// show and is not itself the credential.
func isAuthScheme(word string) bool {
	switch strings.ToLower(word) {
	case "basic", "bearer", "digest", "negotiate":
		return true
	}
	return false
}

// isTokenBreak reports whether a character ends a credential.
func isTokenBreak(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '"', '\'', ',', ';':
		return true
	}
	return false
}
