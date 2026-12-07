package research

import "strings"

// FailureSentence turns an engine error into a sentence a reader can act on.
//
// The engine's errors are written for an operator: "research: report json:
// unexpected end of JSON input" is precise, and it is also not something a reader
// should meet in a notification. This maps a known cause to a sentence that says
// what happened and what to do, and keeps the original for the technical detail.
//
// The mapping is by cause, not by string matching on the whole message, because the
// message carries provider detail: the same "no report object" failure can come from
// three different models and the sentence should not change with them.
func FailureSentence(method, reason string) string {
	lower := strings.ToLower(reason)
	switch {
	case strings.Contains(lower, "no report object"),
		strings.Contains(lower, "report json"),
		strings.Contains(lower, "unexpected end of json"):
		return "The report could not be written: the model's reply was cut short or not in the expected shape. Running the research again usually fixes it."
	case strings.Contains(lower, "near-empty answer"),
		strings.Contains(lower, "returned no text"),
		strings.Contains(lower, "context deadline exceeded"):
		return "The model stopped responding before it finished. This is usually temporary; trying again is the next step."
	case strings.Contains(lower, "no evidence"),
		strings.Contains(lower, "no_evidence"):
		return "The research found nothing it could cite, so there was no report to write. Widening the question, or adding a source, is the way forward."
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

// FailureCode is the short class a failure belongs to, for a UI that wants to
// distinguish a retryable cause from a permanent one.
//
// Kept separate from the sentence because the sentence is prose for a person and
// this is a value for code: a caller should not have to pattern-match English.
func FailureCode(reason string) string {
	lower := strings.ToLower(reason)
	switch {
	case strings.Contains(lower, "no report object"),
		strings.Contains(lower, "report json"),
		strings.Contains(lower, "unexpected end of json"):
		return "report_unwritten"
	case strings.Contains(lower, "near-empty answer"),
		strings.Contains(lower, "returned no text"),
		strings.Contains(lower, "context deadline exceeded"):
		return "model_unavailable"
	case strings.Contains(lower, "no evidence"), strings.Contains(lower, "no_evidence"):
		return "no_evidence"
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
//
// It is deliberately light. The detail exists so an operator can diagnose, and
// stripping it to nothing would make it decorative; what it must never carry is a
// credential or a full endpoint. Keys and bearer tokens are removed because an error
// string is the one place they appear by accident.
func RedactTechnical(reason string) string {
	out := reason
	for _, marker := range []string{"Authorization:", "Bearer ", "api_key=", "apikey=", "token="} {
		out = redactMarker(out, marker)
	}
	return strings.TrimSpace(out)
}

// redactMarker replaces the value that follows one marker, and repeats to the end.
//
// The value starts after the separator, not at it. A header is written
// `Authorization: Basic abc`, so treating the space as the terminator left
// `Basic abc` in place — the one credential class this most needed to remove. The
// scheme word is kept because it says how to read the redaction, and the token after
// it is what goes. Each replacement advances past the marker rather than rescanning
// from the start, which also fixes the endless loop the first version had: rewriting
// `Bearer x` to `Bearer [redacted]` leaves the marker at the same index.
func redactMarker(in, marker string) string {
	var b strings.Builder
	rest := in
	for {
		at := strings.Index(strings.ToLower(rest), strings.ToLower(marker))
		if at < 0 {
			b.WriteString(rest)
			break
		}
		// Everything before the marker is untouched; only the value goes.
		end := at + len(marker)
		b.WriteString(rest[:end])
		end = skipSpaces(&b, rest, end)
		// `Authorization:` carries its scheme as a separate word before the token.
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
//
// A colon is deliberately not a break. It is tempting, because an error reads
// `Bearer sk-live-1 report json: ...` and a colon looks like a boundary, but a
// base64 token can contain one and stopping there would display the remainder.
func isTokenBreak(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '"', '\'', ',', ';':
		return true
	}
	return false
}
