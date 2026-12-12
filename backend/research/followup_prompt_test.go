package research

import (
	"fmt"
	"strings"
	"testing"
)

func questionOf(prompt string) string {
	if i := strings.Index(prompt, "## Question"); i >= 0 {
		return strings.TrimSpace(prompt[i+len("## Question"):])
	}
	return ""
}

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
		if after != "" && !strings.HasPrefix(after, " ") {
			continue
		}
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
