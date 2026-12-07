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

// ErrReportNotFound is a job with no stored report.
var ErrReportNotFound = errors.New("store: research report not found")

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
	questions, err := json.Marshal(rep.OpenQuestions)
	if err != nil {
		return err
	}
	sources, err := json.Marshal(rep.Sources)
	if err != nil {
		return err
	}
	return db.New(s.pool).InsertResearchReport(ctx, db.InsertResearchReportParams{
		JobID: pgUUID(jobID), Revision: int32(revision), Summary: rep.Summary,
		Sections: sections, Synthesis: synthesis, Contradictions: contradictions,
		OpenQuestions: questions, Sources: sources, Markdown: rep.Markdown(),
		Partial: rep.Partial, PromptWrite: writeVersion, PromptReview: reviewVersion,
	})
}

// LatestReport reads the newest stored revision.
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
		{row.OpenQuestions, &rep.OpenQuestions},
		{row.Sources, &rep.Sources},
	} {
		if len(target.raw) == 0 {
			continue
		}
		if err := json.Unmarshal(target.raw, target.dst); err != nil {
			return report.Report{}, err
		}
	}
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
