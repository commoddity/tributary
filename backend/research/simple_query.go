package research

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

const simpleQueryRewriteMarker = "A reader asked a question the corpus may answer"

const (
	simpleQueryMin   = 2
	simpleQueryMax   = 3
	simpleRetryLimit = 2
)

var simpleStagingHeaders = []string{
	"Please address these open questions:",
	"Resolve these disagreements from the earlier report:",
}

var simpleBannedQueryPhrases = []string{
	"please address",
	"resolve these disagreements",
	"does not cover",
	"does not provide",
	"the corpus does not",
	"they do not",
	"the passages do not",
	"do not compare",
	"no evidence",
	"cannot answer",
}

var simpleGapPrefixes = []string{
	"they do not ",
	"the passages do not ",
	"the report does not ",
	"it does not ",
}

func simpleAskableQuestion(cleaned string) string {
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return ""
	}
	parts := splitSimpleSentences(cleaned)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, simpleAskableSentence(part))
	}
	return strings.Join(out, " ")
}

func splitSimpleSentences(text string) []string {
	fields := simpleSentenceSplit.Split(text, -1)
	seps := simpleSentenceSplit.FindAllString(text, -1)
	out := make([]string, 0, len(fields))
	for i, field := range fields {
		sentence := strings.TrimSpace(field)
		if sentence == "" {
			continue
		}
		if i < len(seps) {
			sentence += strings.TrimSpace(seps[i])
		}
		out = append(out, sentence)
	}
	if len(out) == 0 {
		return []string{text}
	}
	return out
}

func simpleAskableSentence(sentence string) string {
	trimmed := strings.TrimSpace(sentence)
	lower := strings.ToLower(trimmed)
	rest := ""
	for _, prefix := range simpleGapPrefixes {
		if strings.HasPrefix(lower, prefix) {
			rest = strings.TrimSpace(trimmed[len(prefix):])
			break
		}
	}
	if rest == "" {
		return trimmed
	}
	rest = strings.TrimSuffix(rest, ".")
	rest = strings.TrimSuffix(rest, "?")
	lowerRest := strings.ToLower(rest)
	switch {
	case strings.HasPrefix(lowerRest, "compare "):
		return "What are the " + strings.TrimSpace(rest[len("compare "):]) + "?"
	case strings.HasPrefix(lowerRest, "quantify "):
		return "What is the scale of " + strings.TrimSpace(rest[len("quantify "):]) + "?"
	case strings.HasPrefix(lowerRest, "establish whether "):
		return whetherSimpleQuestion(strings.TrimSpace(rest[len("establish whether "):]))
	default:
		return "What does the evidence say about " + rest + "?"
	}
}

func whetherSimpleQuestion(rest string) string {
	rest = strings.TrimSuffix(strings.TrimSpace(rest), "?")
	words := strings.Fields(rest)
	if len(words) >= 2 {
		modal := strings.ToLower(words[1])
		switch modal {
		case "can", "could", "do", "does", "is", "are", "will", "would":
			return strings.ToUpper(modal[:1]) + modal[1:] + " " + words[0] + " " + strings.Join(words[2:], " ") + "?"
		}
	}
	return "Is it the case that " + rest + "?"
}

func simpleFollowUpQuery(query, parentQuestion string) string {
	query = strings.TrimSpace(query)
	parentQuestion = strings.TrimSpace(parentQuestion)
	if query == "" || parentQuestion == "" {
		return query
	}
	if strings.Contains(strings.ToLower(query), strings.ToLower(parentQuestion)) {
		return query
	}
	return query + " " + parentQuestion
}

func cleanSimpleQuestion(question string) string {
	lines := strings.Split(question, "\n")
	var kept []string
	stripping := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isStagingHeader(trimmed) {
			stripping = true
			continue
		}
		if stripping {
			if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
				bullet := strings.TrimPrefix(strings.TrimPrefix(trimmed, "- "), "* ")
				kept = append(kept, strings.TrimSpace(bullet))
				continue
			}
			if trimmed == "" {
				continue
			}
			stripping = false
		}
		if trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	return strings.Join(kept, " ")
}

func isStagingHeader(line string) bool {
	for _, header := range simpleStagingHeaders {
		if strings.EqualFold(line, header) {
			return true
		}
	}
	return false
}

func usableSimpleQuery(query string) bool {
	lower := strings.ToLower(strings.TrimSpace(query))
	if lower == "" {
		return false
	}
	for _, banned := range simpleBannedQueryPhrases {
		if strings.Contains(lower, banned) {
			return false
		}
	}
	return true
}

type simpleQueryDraft struct {
	Queries []string `json:"queries"`
}

func rewriteSimpleQueries(ctx context.Context, m model.Model, loader prompts.Loader, question, continuation string) ([]string, error) {
	cleaned := simpleAskableQuestion(cleanSimpleQuestion(question))
	if cleaned == "" {
		return nil, nil
	}
	base, err := loader.Text(simpleJudgePromptFile)
	if err != nil {
		return nil, err
	}
	prompt := base + "\n\n" + simpleQueryRewriteMarker + ". Return the search queries it needs.\n" +
		"Answer with one JSON object and nothing else: {\"queries\": [\"...\", \"...\"]}\n" +
		"Give two or three short queries that approach the topic differently, using the words a source would use. " +
		"Never put conversational framing, a negation, or a statement that the corpus lacks something into a query. " +
		"Keep the parent subject in every query when this turn continues an earlier answer.\n\n" +
		"Question: " + cleaned + continuation
	zero := 0.0
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}}, MaxTokens: 800, Role: model.RoleUtility,
		NoThinking: true, Temperature: &zero,
	})
	if err != nil {
		return nil, err
	}
	var draft simpleQueryDraft
	if err := parseSimpleJSON(resp.Text, &draft); err != nil {
		return []string{cleaned}, nil
	}
	seen := make(map[string]bool, len(draft.Queries))
	out := make([]string, 0, simpleQueryMax)
	for _, query := range draft.Queries {
		trimmed := strings.TrimSpace(query)
		if !usableSimpleQuery(trimmed) {
			continue
		}
		key := strings.ToLower(trimmed)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, trimmed)
		if len(out) == simpleQueryMax {
			break
		}
	}
	if len(out) < simpleQueryMin {
		return []string{cleaned}, nil
	}
	return out, nil
}

type searchTrailEntry struct {
	Query  string `json:"query"`
	Hits   int    `json:"hits"`
	Kept   int    `json:"kept"`
	Source string `json:"source"`
}

const (
	trailSourceRewrite    = "rewrite"
	trailSourceParentWork = "parent-work"
	trailSourceRetry      = "retry"
)

func simpleNotCoveredFrom(trail []searchTrailEntry) string {
	queries := make([]string, 0, len(trail))
	for _, entry := range trail {
		if query := strings.TrimSpace(entry.Query); query != "" {
			queries = append(queries, fmt.Sprintf("%q", query))
		}
	}
	if len(queries) == 0 {
		return simpleNotCovered
	}
	return fmt.Sprintf(
		"I searched the corpus for %s and no passage answered the question, so there is nothing here I can cite for it.",
		strings.Join(queries, ", "),
	)
}

var simpleSentenceSplit = regexp.MustCompile(`([.!?])(\s+)`)

var simpleMarkerList = regexp.MustCompile(`\[\d+\]`)

func dedupeAdjacentMarkers(text string) string {
	var d sentenceMarkerDeduper
	return d.apply(text)
}

type sentenceMarkerDeduper struct {
	previous []string
}

func (d *sentenceMarkerDeduper) apply(text string) string {
	parts := simpleSentenceSplit.Split(text, -1)
	seps := simpleSentenceSplit.FindAllStringSubmatch(text, -1)
	var b strings.Builder
	previous := d.previous
	for index, part := range parts {
		markers := simpleMarkerList.FindAllString(part, -1)
		if len(markers) == 1 && len(previous) == 1 && markers[0] == previous[0] {
			part = strings.Replace(part, markers[0], "", 1)
			part = tidyAfterDroppedMarker(part)
		}
		b.WriteString(part)
		if index < len(seps) {
			b.WriteString(seps[index][1])
			b.WriteString(seps[index][2])
		}
		previous = markers
	}
	d.previous = previous
	return b.String()
}
