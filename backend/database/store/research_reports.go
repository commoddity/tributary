package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/report"
)

// EvidenceRows is the job's evidence, read from the evidence table.
func (s *Store) EvidenceRows(ctx context.Context, jobID uuid.UUID) ([]EvidenceRow, error) {
	return s.ListEvidence(ctx, jobID)
}

// SaveReport stores one report revision. Re-running the same revision
// overwrites it, so a replayed writer leaves one row.
func (s *Store) SaveReport(ctx context.Context, jobID uuid.UUID, revision int, rep report.Report, writeVersion, reviewVersion string) error {
	sections, err := json.Marshal(rep.Sections)
	if err != nil {
		return err
	}
	synthesis, err := json.Marshal(rep.Synthesis)
	if err != nil {
		return err
	}
	contradictions, err := json.Marshal(rep.Contradictions)
	if err != nil {
		return err
	}
	glossary, err := json.Marshal(rep.Glossary)
	if err != nil {
		return err
	}
	searchTrail, err := json.Marshal(rep.SearchTrail)
	if err != nil {
		return err
	}
	editedQuestions := rep.OpenQuestionsEdited
	if editedQuestions == nil {
		editedQuestions = map[string]string{}
	}
	questionsEdited, err := json.Marshal(editedQuestions)
	if err != nil {
		return err
	}
	questionsDismissed, err := json.Marshal(rep.OpenQuestionsDismissed)
	if err != nil {
		return err
	}
	questions, err := json.Marshal(rep.OpenQuestions)
	if err != nil {
		return err
	}
	sources, err := json.Marshal(rep.Sources)
	if err != nil {
		return err
	}
	relationDispositions, err := json.Marshal(rep.RelationDispositions)
	if err != nil {
		return err
	}
	if rep.RelationDispositions == nil {
		relationDispositions = []byte("[]")
	}
	return db.New(s.pool).InsertResearchReport(ctx, db.InsertResearchReportParams{
		JobID: pgUUID(jobID), Revision: int32(revision), Summary: rep.Summary,
		Sections: sections, Synthesis: synthesis, Contradictions: contradictions,
		Glossary: glossary, OpenQuestions: questions, Sources: sources, Markdown: rep.Markdown(),
		Partial: rep.Partial, PromptWrite: writeVersion, PromptReview: reviewVersion,
		SearchTrail:            searchTrail,
		OpenQuestionsEdited:    questionsEdited,
		OpenQuestionsDismissed: questionsDismissed,
		RelationDispositions:   relationDispositions,
		RelationsOmitted:       int32(rep.RelationsOmitted),
	})
}

// LatestReport reads the job's newest revision. A review round's rewrite corrects the
// draft it replaces, even when the rewrite cites fewer sources.
func (s *Store) LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error) {
	row, err := db.New(s.pool).LatestResearchReport(ctx, pgUUID(jobID))
	if errors.Is(err, pgx.ErrNoRows) {
		return report.Report{}, ErrReportNotFound
	}
	if err != nil {
		return report.Report{}, err
	}
	rep := report.Report{Summary: row.Summary, Partial: row.Partial, GeneratedAt: row.CreatedAt.Time}
	for _, target := range []struct {
		raw []byte
		dst any
	}{
		{row.Sections, &rep.Sections},
		{row.Synthesis, &rep.Synthesis},
		{row.Contradictions, &rep.Contradictions},
		{row.Glossary, &rep.Glossary},
		{row.OpenQuestions, &rep.OpenQuestions},
		{row.Sources, &rep.Sources},
		{row.SearchTrail, &rep.SearchTrail},
		{row.OpenQuestionsEdited, &rep.OpenQuestionsEdited},
		{row.OpenQuestionsDismissed, &rep.OpenQuestionsDismissed},
		{row.RelationDispositions, &rep.RelationDispositions},
	} {
		if len(target.raw) == 0 {
			continue
		}
		if err := json.Unmarshal(target.raw, target.dst); err != nil {
			return report.Report{}, err
		}
	}
	rep.RelationsOmitted = int(row.RelationsOmitted)
	return rep, nil
}

// LatestReportMarkdown is the stored canonical Markdown.
func (s *Store) LatestReportMarkdown(ctx context.Context, jobID uuid.UUID) (string, error) {
	row, err := db.New(s.pool).LatestResearchReport(ctx, pgUUID(jobID))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrReportNotFound
	}
	if err != nil {
		return "", err
	}
	return row.Markdown, nil
}

// SetReportReviewVersion records the review prompt version that read the job's latest revision.
func (s *Store) SetReportReviewVersion(ctx context.Context, jobID uuid.UUID, revision int, version string) error {
	return db.New(s.pool).SetResearchReportReviewVersion(ctx, db.SetResearchReportReviewVersionParams{
		JobID: pgUUID(jobID), Revision: int32(revision), PromptReview: version,
	})
}

// SetReportOpenQuestions records a reader's edits on the newest revision.
func (s *Store) SetReportOpenQuestions(ctx context.Context, jobID uuid.UUID, edited, dismissed []byte) error {
	return db.New(s.pool).SetResearchReportOpenQuestions(ctx, db.SetResearchReportOpenQuestionsParams{
		JobID:                  pgUUID(jobID),
		OpenQuestionsEdited:    edited,
		OpenQuestionsDismissed: dismissed,
	})
}
