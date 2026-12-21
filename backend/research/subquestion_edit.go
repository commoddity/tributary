package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func applyEdits(ctx context.Context, m model.Model, loader prompts.Loader, stored, incoming Plan) (Plan, error) {
	byID := make(map[string]SubQuestion, len(stored.SubQuestions))
	for _, sub := range stored.SubQuestions {
		byID[sub.ID] = sub
	}
	out := incoming
	need := make([]int, 0, len(out.SubQuestions))
	for i, sub := range out.SubQuestions {
		if strings.TrimSpace(sub.Text) == "" {
			return Plan{}, fmt.Errorf("research: sub-question %q has no text", sub.ID)
		}
		prev, known := byID[sub.ID]
		switch {
		case !known:
			need = append(need, i)
		case prev.Text != sub.Text:
			need = append(need, i)
		default:
			out.SubQuestions[i].Queries = prev.Queries
			if strings.TrimSpace(sub.Rationale) == "" {
				out.SubQuestions[i].Rationale = prev.Rationale
			}
		}
	}
	if len(need) == 0 {
		return out, nil
	}
	if m == nil {
		return Plan{}, fmt.Errorf("research: %d lines need their searches generated and no model is configured to write them", len(need))
	}
	if len(need) > maxRegeneratedLines {
		return Plan{}, fmt.Errorf("research: %d lines need their searches generated, the most this endpoint regenerates is %d", len(need), maxRegeneratedLines)
	}
	for _, i := range need {
		queries, rationale, err := regenerateQueries(ctx, m, loader, out.SubQuestions[i].Text)
		if err != nil {
			return Plan{}, err
		}
		out.SubQuestions[i].Queries = queries
		if strings.TrimSpace(out.SubQuestions[i].Rationale) == "" {
			out.SubQuestions[i].Rationale = firstNonEmpty(rationale, rationaleFromText(out.SubQuestions[i].Text))
		}
	}
	return out, nil
}

// maxRegeneratedLines bounds how many model calls one edit may make.
const maxRegeneratedLines = 20

const maxDerivedRationaleRunes = 300

func rationaleFromText(text string) string {
	return "A line the reader added to the plan: " + clipRunes(strings.TrimSpace(text), maxDerivedRationaleRunes)
}

// queryRewriteMarker opens the re-query prompt and is what a test fake keys on.
const queryRewriteMarker = "A reader set one line of inquiry"

func regenerateQueries(ctx context.Context, m model.Model, loader prompts.Loader, text string) ([]string, string, error) {
	text2, err := loader.Text(planPromptFile)
	if err != nil {
		return nil, "", err
	}
	prompt := text2 + "\n\n" + queryRewriteMarker + ". Return the search queries that line needs.\n" +
		"Answer with one JSON object and nothing else: {\"queries\": [\"...\", \"...\"], \"rationale\": \"one sentence\"}\n" +
		"Give two or three queries that approach the line differently. Do not put the title of the work being studied in every query.\n\n" +
		"Line: " + text
	zero := 0.0
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}}, MaxTokens: 1_500, Role: model.RoleUtility,
		NoThinking: true, Temperature: &zero,
	})
	if err != nil {
		return nil, "", err
	}
	body, err := jsonObject(resp.Text)
	if err != nil {
		return nil, "", fmt.Errorf("research: the query rewrite returned no object: %w", err)
	}
	var answer struct {
		Queries   []string `json:"queries"`
		Rationale string   `json:"rationale"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, "", fmt.Errorf("research: the query rewrite is not JSON: %w", err)
	}
	kept := make([]string, 0, len(answer.Queries))
	for _, query := range answer.Queries {
		if trimmed := strings.TrimSpace(query); trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	if len(kept) == 0 {
		return nil, "", fmt.Errorf("research: the query rewrite produced no query")
	}
	return kept, strings.TrimSpace(answer.Rationale), nil
}
