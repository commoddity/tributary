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
	changed := 0
	for i, sub := range out.SubQuestions {
		prev, ok := byID[sub.ID]
		if !ok {
			return Plan{}, fmt.Errorf("research: sub-question %q is not in the stored plan", sub.ID)
		}
		if prev.Text == sub.Text {
			out.SubQuestions[i].Queries = prev.Queries
			continue
		}
		changed++
	}
	if changed == 0 || m == nil {
		return out, nil
	}
	if changed > maxRegeneratedLines {
		return Plan{}, fmt.Errorf("research: %d lines changed at once, the most this endpoint regenerates is %d", changed, maxRegeneratedLines)
	}
	for i, sub := range out.SubQuestions {
		if byID[sub.ID].Text == sub.Text {
			continue
		}
		queries, err := regenerateQueries(ctx, m, loader, sub.Text)
		if err != nil {
			return Plan{}, err
		}
		out.SubQuestions[i].Queries = queries
	}
	return out, nil
}

// maxRegeneratedLines bounds how many model calls one edit may make.
const maxRegeneratedLines = 20

func regenerateQueries(ctx context.Context, m model.Model, loader prompts.Loader, text string) ([]string, error) {
	text2, err := loader.Text(planPromptFile)
	if err != nil {
		return nil, err
	}
	prompt := text2 + "\n\nA reader rewrote one line of inquiry. Return the search queries that line needs.\n" +
		"Answer with one JSON object and nothing else: {\"queries\": [\"...\", \"...\"], \"rationale\": \"one sentence\"}\n" +
		"Give two or three queries that approach the line differently. Do not put the title of the work being studied in every query.\n\n" +
		"Line: " + text
	resp, err := m.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}}, MaxTokens: 1_500, Role: model.RoleUtility,
	})
	if err != nil {
		return nil, err
	}
	body, err := jsonObject(resp.Text)
	if err != nil {
		return nil, fmt.Errorf("research: the query rewrite returned no object: %w", err)
	}
	var answer struct {
		Queries []string `json:"queries"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("research: the query rewrite is not JSON: %w", err)
	}
	kept := make([]string, 0, len(answer.Queries))
	for _, query := range answer.Queries {
		if trimmed := strings.TrimSpace(query); trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	if len(kept) == 0 {
		return nil, fmt.Errorf("research: the query rewrite produced no query")
	}
	return kept, nil
}
