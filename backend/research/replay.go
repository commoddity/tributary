package research

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

// ReplayInput is everything a replay needs, all of it read from a finished job.
type ReplayInput struct {
	Job  store.ResearchJob
	Plan Plan
	Deps WriteDeps
}

// readOnly wraps a report store and drops writes.
type readOnly struct{ inner ReportStore }

func (r readOnly) EvidenceRows(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error) {
	return r.inner.EvidenceRows(ctx, jobID)
}

func (r readOnly) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (r readOnly) LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error) {
	return r.inner.LatestReport(ctx, jobID)
}

func (r readOnly) SetReportOpenQuestions(context.Context, uuid.UUID, []byte, []byte) error {
	return nil
}

// Replay re-runs the write step from a stored job's own plan and evidence.
func Replay(ctx context.Context, in ReplayInput) (report.Report, error) {
	if in.Deps.Model == nil || in.Deps.Store == nil {
		return report.Report{}, errors.New("research: replay needs a model and a store")
	}
	if in.Job.ID == uuid.Nil {
		return report.Report{}, errors.New("research: replay needs a job")
	}
	if len(in.Plan.SubQuestions) == 0 {
		return report.Report{}, errors.New("research: replay needs the job's plan")
	}
	rows, err := in.Deps.Store.EvidenceRows(ctx, in.Job.ID)
	if err != nil {
		return report.Report{}, fmt.Errorf("research: replay evidence: %w", err)
	}
	if len(rows) == 0 {
		return report.Report{}, errors.New("research: replay needs stored evidence; this job kept none")
	}
	deps := in.Deps
	deps.Store = readOnly{inner: in.Deps.Store}
	rep, err := Write(ctx, in.Job, in.Plan, in.Job.ReviewRounds+1, deps)
	if err != nil {
		return report.Report{}, fmt.Errorf("research: replay write: %w", err)
	}
	return rep, nil
}
