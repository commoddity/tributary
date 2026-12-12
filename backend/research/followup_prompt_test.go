package research

import (
	"fmt"
	"strings"
	"testing"
)

// The helpers in this file scrape a clarification prompt for the passage a scripted
// model should quote. They are untagged because a mistake in them produced a test that
// passed locally and failed on CI, which is exactly the class `make verify` should
// refuse rather than the integration suite discovering it.
//
// questionOf reads the question a clarification prompt ends with.
func questionOf(prompt string) string {
	if i := strings.Index(prompt, "## Question"); i >= 0 {
		return strings.TrimSpace(prompt[i+len("## Question"):])
	}
	return ""
}

// firstPassage returns the id and text of the first "[n] title" block under the
// prompt's "## Passages" heading.
//
// The scan starts at that heading on purpose. The prompt body itself contains bracketed
// numbers as examples ("[4]". The same sentence…"), and a scan of the whole prompt took
// one for a passage heading, quoted the prose around it, and produced an abstention on
// CI where the local corpus happened to make the quote normalise to nothing.
func firstPassage(prompt string) (int, string) {
	lines := strings.Split(prompt, "\n")
	start := 0
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "## Passages") {
			start = i + 1
			break
		}
	}
	for i := start; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(trim, "[")
		if !ok {
			continue
		}
		idText, after, ok := strings.Cut(rest, "]")
		if !ok {
			continue
		}
		var id int
		if _, err := fmt.Sscanf(idText, "%d", &id); err != nil || id <= 0 {
			continue
		}
		// A heading is "[n] title": the bracket is followed by a space or the line ends.
		if after != "" && !strings.HasPrefix(after, " ") {
			continue
		}
		// The passage text follows the heading and, when the passage has provenance, one
		// label line joined with " · ". The label is not part of the passage text, so a
		// quote taken from it never verifies: on CI the first "sentence" of
		// "A. Writer · book · …" was "A.", and every citation was correctly dropped.
		var body []string
		for _, next := range lines[i+1:] {
			if strings.TrimSpace(next) == "" && len(body) > 0 {
				break
			}
			if strings.HasPrefix(strings.TrimSpace(next), "[") || strings.HasPrefix(strings.TrimSpace(next), "## ") {
				break
			}
			if len(body) == 0 && strings.Contains(next, " · ") {
				continue
			}
			body = append(body, next)
		}
		return id, strings.Join(body, " ")
	}
	return 0, ""
}

// firstSentence is the opening sentence of a passage, which is a real substring.
func firstSentence(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if i := strings.IndexAny(text, ".!?"); i > 0 {
		return text[:i+1]
	}
	if len(text) > 120 {
		return text[:120]
	}
	return text
}

// TestFirstPassageSkipsThePromptProseAndTheProvenanceLabel is the regression for a
// proof test that passed locally and failed on CI.
//
// Two prompt features made the scrape pick the wrong text. The body contains bracketed
// numbers as examples ("[4]". The same sentence…"), and a scan of the whole prompt took
// one for a passage heading. A passage's first line under its heading is its provenance
// label, joined with " · ", which is not part of the passage text; the first "sentence"
// of "A. Writer · book · …" is "A.", so every citation was correctly dropped and the
// test reported an abstention it had caused itself.
func TestFirstPassageSkipsThePromptProseAndTheProvenanceLabel(t *testing.T) {
	prompt := `You answer a question about the numbered passages below.
A sentence that draws a conclusion carries its own marker: "x
[4]". The same sentence without the qualifier reads differently.

## Passages

[7] The Pigeons
A. Writer · book · Example Archive · 1912-01-01
The river rose through the season and the town rebuilt.

[8] Another Work
The second passage says something else.

## Question

What does it say?`
	id, text := firstPassage(prompt)
	if id != 7 {
		t.Fatalf("id = %d, want the first passage under the heading (7)", id)
	}
	if strings.Contains(text, "Writer") || strings.Contains(text, "Example Archive") {
		t.Fatalf("the provenance label leaked into the passage text: %q", text)
	}
	if !strings.Contains(text, "The river rose") {
		t.Fatalf("passage text = %q, want the body", text)
	}
	// The quote the model would copy is the opening sentence, and it must be in the text.
	quote := firstSentence(text)
	if !strings.Contains(text, quote) {
		t.Fatalf("quote %q is not in the passage it came from", quote)
	}
	if quote == "A." {
		t.Fatal("the quote came from the provenance label")
	}
	if got := questionOf(prompt); got != "What does it say?" {
		t.Fatalf("question = %q", got)
	}
}
