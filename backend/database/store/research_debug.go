package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/report"
)

// ReportRevision is one stored draft of a job's report.
type ReportRevision struct {
	Revision      int
	Report        report.Report
	Markdown      string
	WriteVersion  string
	ReviewVersion string
	CreatedAt     time.Time
}

// ReportRevisions returns every stored revision of a job's report, oldest first.
func (s *Store) ReportRevisions(ctx context.Context, jobID uuid.UUID) ([]ReportRevision, error) {
	rows, err := db.New(s.pool).ListResearchReports(ctx, pgUUID(jobID))
	if err != nil {
		return nil, fmt.Errorf("store: list reports: %w", err)
	}
	out := make([]ReportRevision, 0, len(rows))
	for _, row := range rows {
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
			{row.SearchTrail, &rep.SearchTrail},
			{row.RelationDispositions, &rep.RelationDispositions},
		} {
			if len(target.raw) == 0 {
				continue
			}
			if err := json.Unmarshal(target.raw, target.dst); err != nil {
				return nil, fmt.Errorf("store: decode report %d: %w", row.Revision, err)
			}
		}
		rep.RelationsOmitted = int(row.RelationsOmitted)
		out = append(out, ReportRevision{
			Revision: int(row.Revision), Report: rep, Markdown: row.Markdown,
			WriteVersion: row.PromptWrite, ReviewVersion: row.PromptReview,
			CreatedAt: row.CreatedAt.Time,
		})
	}
	return out, nil
}

// EventRow is one committed state transition.
type EventRow struct {
	Sequence  int
	FromState string
	ToState   string
	Actor     string
	At        time.Time
	Details   json.RawMessage
}

// ResearchEventRows lists a job's transitions in order.
func (s *Store) ResearchEventRows(ctx context.Context, jobID uuid.UUID) ([]EventRow, error) {
	rows, err := db.New(s.pool).ListResearchEvents(ctx, pgUUID(jobID))
	if err != nil {
		return nil, fmt.Errorf("store: list events: %w", err)
	}
	out := make([]EventRow, len(rows))
	for i, row := range rows {
		out[i] = EventRow{
			Sequence: int(row.Sequence), FromState: row.FromState, ToState: row.ToState,
			Actor: row.Actor, At: row.At.Time, Details: row.Details,
		}
	}
	return out, nil
}

// ConversationResearchJobs returns every job asked in one thread, oldest first.
func (s *Store) ConversationResearchJobs(ctx context.Context, conversationID uuid.UUID) ([]ResearchJob, error) {
	rows, err := db.New(s.pool).ListConversationResearchJobs(ctx, pgUUID(conversationID))
	if err != nil {
		return nil, fmt.Errorf("store: list conversation jobs: %w", err)
	}
	out := make([]ResearchJob, len(rows))
	for i, row := range rows {
		job := researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method,
			row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, pgtype.UUID{}, row.Plan)
		job.PlanRevision = int(row.PlanRevision)
		job.FollowUpOf = parentJobOf(row.FollowUpOf)
		job.FocusWorks = row.FocusWorks
		job.FocusOnly = row.FocusOnly
		job.FallbackPinned = row.FallbackPinned
		out[i] = job
	}
	return out, nil
}

// ChunkTextsByID reads whole chunk bodies, for a bundle that must hold the text
// a report quoted rather than only the quote.
func (s *Store) ChunkTextsByID(ctx context.Context, ids []int64) (map[int64]string, error) {
	if len(ids) == 0 {
		return map[int64]string{}, nil
	}
	texts, err := s.ListChunkTexts(ctx, ids)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return map[int64]string{}, nil
		}
		return nil, err
	}
	out := make(map[int64]string, len(texts))
	for _, t := range texts {
		out[t.ID] = t.Text
	}
	return out, nil
}
