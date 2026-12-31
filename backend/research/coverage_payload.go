package research

import (
	"context"
	"encoding/json"

	"github.com/commoddity/tributary/backend/database/store"
)

type CoveragePassage struct {
	ChunkID int64    `json:"chunk_id"`
	Title   string   `json:"title"`
	Authors []string `json:"authors,omitempty"`
	Quote   string   `json:"quote"`
	Note    string   `json:"note,omitempty"`
}

type CoverageSubQuestion struct {
	ID          string            `json:"id"`
	Text        string            `json:"text"`
	Evidence    int               `json:"evidence_count"`
	Passages    []CoveragePassage `json:"passages,omitempty"`
	Titles      []string          `json:"titles,omitempty"`
	Quotes      []string          `json:"quotes,omitempty"`
	Notes       []string          `json:"notes,omitempty"`
	Answered    bool              `json:"answered"`
	Sufficient  *bool             `json:"sufficient,omitempty"`
	ReviewGaps  []string          `json:"review_gaps,omitempty"`
	Unanswered  bool              `json:"unanswered"`
	HarvestNote string            `json:"harvest_note,omitempty"`
}

type Coverage struct {
	SubQuestions []CoverageSubQuestion `json:"sub_questions"`
	Unanswered   []string              `json:"unanswered,omitempty"`
	ReviewGaps   []string              `json:"review_gaps,omitempty"`
	Evidence     int                   `json:"evidence_count"`
}

func (s *Service) coverageFor(ctx context.Context, job store.ResearchJob) *Coverage {
	if job.Checkpoint != store.CheckpointPostHarvest {
		return nil
	}
	var plan Plan
	if len(job.Plan) > 0 {
		if err := json.Unmarshal(job.Plan, &plan); err != nil {
			return nil
		}
	}
	var rows []store.EvidenceRow
	if s.Harvest.Store != nil {
		if got, err := s.Harvest.Store.ListEvidence(ctx, job.ID); err == nil {
			rows = got
		}
	}
	bySub := make(map[string][]store.EvidenceRow)
	for _, row := range rows {
		bySub[row.SubQuestion] = append(bySub[row.SubQuestion], row)
	}
	thin := make(map[string]bool)
	if s.lastThinJob == job.ID {
		for _, id := range s.lastThin {
			thin[id] = true
		}
	}
	unanswered := make(map[string]bool)
	if s.lastUnansweredJob == job.ID {
		for _, id := range s.lastUnanswered {
			unanswered[id] = true
		}
	}
	out := &Coverage{Evidence: len(rows)}
	seen := make(map[string]bool)
	for _, sub := range plan.SubQuestions {
		seen[sub.ID] = true
		entry := coverageEntry(sub.ID, sub.Text, bySub[sub.ID], thin, unanswered)
		out.SubQuestions = append(out.SubQuestions, entry)
		if entry.Unanswered {
			out.Unanswered = append(out.Unanswered, sub.Text)
		}
	}
	for _, gap := range s.nextGaps {
		if seen[gap] {
			continue
		}
		entry := coverageEntry(gap, gap, bySub[gap], thin, unanswered)
		entry.ReviewGaps = []string{gap}
		out.SubQuestions = append(out.SubQuestions, entry)
		out.ReviewGaps = append(out.ReviewGaps, gap)
	}
	return out
}

func coverageEntry(id, text string, rows []store.EvidenceRow, thin, unanswered map[string]bool) CoverageSubQuestion {
	entry := CoverageSubQuestion{
		ID:       id,
		Text:     text,
		Evidence: len(rows),
		Answered: len(rows) > 0,
	}
	titles := make(map[string]bool)
	for _, row := range rows {
		entry.Passages = append(entry.Passages, CoveragePassage{
			ChunkID: row.ChunkID,
			Title:   row.Title,
			Authors: row.Authors,
			Quote:   row.Quote,
			Note:    row.Note,
		})
		if row.Quote != "" {
			entry.Quotes = append(entry.Quotes, row.Quote)
		}
		if row.Note != "" {
			entry.Notes = append(entry.Notes, row.Note)
		}
		if row.Title != "" && !titles[row.Title] {
			titles[row.Title] = true
			entry.Titles = append(entry.Titles, row.Title)
		}
	}
	if thin[id] {
		sufficient := false
		entry.Sufficient = &sufficient
	} else if len(rows) > 0 {
		sufficient := true
		entry.Sufficient = &sufficient
	}
	entry.Unanswered = !entry.Answered || unanswered[id]
	if entry.Unanswered {
		entry.HarvestNote = "No sufficient evidence kept for this sub-question."
	}
	return entry
}
