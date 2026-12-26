package research

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
)

// OpenQuestionEdit is one reader change to a report's still-open questions. An
// entry in Edited replaces a question's text; an entry in Dismissed removes it
// from future work. Both are keyed by the original question.
type OpenQuestionEdit struct {
	Edited    map[string]string `json:"edited"`
	Dismissed []string          `json:"dismissed"`
}

// SaveOpenQuestionEdits stores a reader's edits on the job's newest report
// revision and returns what the server kept.
func (s *Service) SaveOpenQuestionEdits(ctx context.Context, owner string, id uuid.UUID, edit OpenQuestionEdit) (OpenQuestionEdit, error) {
	if s.Writer.Store == nil {
		return OpenQuestionEdit{}, ErrNothingToCompile
	}
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return OpenQuestionEdit{}, err
	}
	rep, err := s.Writer.Store.LatestReport(ctx, job.ID)
	if err != nil {
		return OpenQuestionEdit{}, err
	}

	original := make(map[string]bool, len(rep.OpenQuestions))
	for _, question := range rep.OpenQuestions {
		original[question] = true
	}

	out := OpenQuestionEdit{Edited: map[string]string{}, Dismissed: []string{}}
	for from, to := range edit.Edited {
		if !original[from] {
			continue
		}
		trimmed := strings.TrimSpace(to)
		if trimmed == "" || trimmed == from {
			continue
		}
		out.Edited[from] = trimmed
	}
	for _, question := range edit.Dismissed {
		if !original[question] {
			continue
		}
		out.Dismissed = append(out.Dismissed, question)
		delete(out.Edited, question)
	}

	edited, err := json.Marshal(out.Edited)
	if err != nil {
		return OpenQuestionEdit{}, err
	}
	dismissed, err := json.Marshal(out.Dismissed)
	if err != nil {
		return OpenQuestionEdit{}, err
	}
	writer, ok := s.Writer.Store.(OpenQuestionStore)
	if !ok {
		return OpenQuestionEdit{}, ErrNothingToCompile
	}
	if err := writer.SetReportOpenQuestions(ctx, job.ID, edited, dismissed); err != nil {
		return OpenQuestionEdit{}, err
	}
	return out, nil
}
