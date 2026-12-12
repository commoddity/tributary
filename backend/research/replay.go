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
//
// Write saves the report it produces, and a replay must not: the original is the baseline the
// replay is compared against. Passing the real store would have replaced it, and the first run
// of this test proved that rather than assuming otherwise.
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

// Replay re-runs the write step from a stored job's own plan and evidence.
//
// A normal run re-derives the plan and re-retrieves, so two runs of one question that differ
// cannot say whether the planner, the harvest or the writer moved. Freezing the first two
// leaves one variable. The report is not persisted: the original is the baseline.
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
	// No evidence is the harvest's answer, not the writer's. Replaying it would report a zero
	// score as a stability finding when it is a thin harvest.
	if len(rows) == 0 {
		return report.Report{}, errors.New("research: replay needs stored evidence; this job kept none")
	}
	// The revision is the original's, not a new one: a replay is the same pass repeated, and a
	// higher number would read as a later draft in any report that compared them.
	//
	// The write goes through a store that drops it, so the original report survives to be
	// compared against.
	deps := in.Deps
	deps.Store = readOnly{inner: in.Deps.Store}
	rep, err := Write(ctx, in.Job, in.Plan, in.Job.ReviewRounds+1, deps)
	if err != nil {
		return report.Report{}, fmt.Errorf("research: replay write: %w", err)
	}
	return rep, nil
}
