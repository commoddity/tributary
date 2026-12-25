package research

import (
	"sort"
	"time"
)

const maxSlowestSpans = 15

func summarizeTrace(trace []BundleTrace) *BundleTiming {
	if len(trace) == 0 {
		return nil
	}
	type span struct {
		row      BundleTrace
		start    time.Time
		finish   time.Time
		duration int64
	}
	spans := make([]span, 0, len(trace))
	stageTotals := map[string]*BundleStageTiming{}
	kindTotals := map[string]*BundleKindTiming{}
	for _, row := range trace {
		started, finished := row.StartedAt, row.FinishedAt
		if started.IsZero() {
			started = row.At
		}
		if finished.IsZero() {
			finished = started
		}
		if finished.Before(started) {
			finished = started
		}
		duration := row.DurationMS
		if duration <= 0 && !finished.Equal(started) {
			duration = finished.Sub(started).Milliseconds()
		}
		if duration < 0 {
			duration = 0
		}
		spans = append(spans, span{row: row, start: started, finish: finished, duration: duration})

		stage, ok := stageTotals[row.Stage]
		if !ok {
			stage = &BundleStageTiming{Stage: row.Stage}
			stageTotals[row.Stage] = stage
		}
		stage.Count++
		stage.TotalMS += duration
		if duration > stage.MaxMS {
			stage.MaxMS = duration
		}
		key := row.Stage + "\x00" + row.Kind
		kind, ok := kindTotals[key]
		if !ok {
			kind = &BundleKindTiming{Stage: row.Stage, Kind: row.Kind}
			kindTotals[key] = kind
		}
		kind.Count++
		kind.TotalMS += duration
		if duration > kind.MaxMS {
			kind.MaxMS = duration
		}
	}

	out := &BundleTiming{}
	first := spans[0].start
	last := spans[0].finish
	var spanSum int64
	for _, sp := range spans {
		spanSum += sp.duration
		if sp.start.Before(first) {
			first = sp.start
		}
		if sp.finish.After(last) {
			last = sp.finish
		}
	}
	out.SpanMS = spanSum
	out.WallMS = last.Sub(first).Milliseconds()
	if out.WallMS < 0 {
		out.WallMS = 0
	}
	for _, stage := range stageTotals {
		if stage.Count > 0 {
			stage.AvgMS = stage.TotalMS / int64(stage.Count)
		}
		out.Stages = append(out.Stages, *stage)
	}
	sort.Slice(out.Stages, func(i, j int) bool {
		if out.Stages[i].TotalMS != out.Stages[j].TotalMS {
			return out.Stages[i].TotalMS > out.Stages[j].TotalMS
		}
		return out.Stages[i].Stage < out.Stages[j].Stage
	})
	for _, kind := range kindTotals {
		if kind.Count > 0 {
			kind.AvgMS = kind.TotalMS / int64(kind.Count)
		}
		out.Kinds = append(out.Kinds, *kind)
	}
	sort.Slice(out.Kinds, func(i, j int) bool {
		if out.Kinds[i].TotalMS != out.Kinds[j].TotalMS {
			return out.Kinds[i].TotalMS > out.Kinds[j].TotalMS
		}
		if out.Kinds[i].Stage != out.Kinds[j].Stage {
			return out.Kinds[i].Stage < out.Kinds[j].Stage
		}
		return out.Kinds[i].Kind < out.Kinds[j].Kind
	})

	slowest := make([]span, len(spans))
	copy(slowest, spans)
	sort.Slice(slowest, func(i, j int) bool {
		if slowest[i].duration != slowest[j].duration {
			return slowest[i].duration > slowest[j].duration
		}
		return slowest[i].row.ID < slowest[j].row.ID
	})
	if len(slowest) > maxSlowestSpans {
		slowest = slowest[:maxSlowestSpans]
	}
	for _, sp := range slowest {
		out.Slowest = append(out.Slowest, BundleTraceTiming{
			ID: sp.row.ID, Stage: sp.row.Stage, Kind: sp.row.Kind,
			SubQuestionID: sp.row.SubQuestionID, Turn: sp.row.Turn,
			DurationMS: sp.duration, StartedAt: sp.start, FinishedAt: sp.finish,
		})
	}

	byStart := make([]span, len(spans))
	copy(byStart, spans)
	sort.Slice(byStart, func(i, j int) bool {
		if !byStart[i].start.Equal(byStart[j].start) {
			return byStart[i].start.Before(byStart[j].start)
		}
		return byStart[i].row.ID < byStart[j].row.ID
	})
	var idle int64
	var coveredUntil time.Time
	for i, sp := range byStart {
		if i > 0 && sp.start.After(coveredUntil) {
			gap := sp.start.Sub(coveredUntil).Milliseconds()
			if gap > 0 {
				idle += gap
				prev := byStart[i-1]
				out.Gaps = append(out.Gaps, BundleGap{
					FromID: prev.row.ID, ToID: sp.row.ID,
					FromStage: prev.row.Stage, ToStage: sp.row.Stage,
					FromKind: prev.row.Kind, ToKind: sp.row.Kind,
					FromFinished: coveredUntil, ToStarted: sp.start, DurationMS: gap,
				})
			}
		}
		if sp.finish.After(coveredUntil) {
			coveredUntil = sp.finish
		}
	}
	out.IdleMS = idle
	if out.WallMS > 0 {
		out.TotalMS = out.WallMS
	} else {
		out.TotalMS = spanSum
	}

	var unionStart, unionEnd time.Time
	var unionMS int64
	open := false
	for _, sp := range byStart {
		if sp.duration <= 0 {
			continue
		}
		if !open {
			unionStart, unionEnd, open = sp.start, sp.finish, true
			continue
		}
		if !sp.start.After(unionEnd) {
			if sp.finish.After(unionEnd) {
				unionEnd = sp.finish
			}
			continue
		}
		unionMS += unionEnd.Sub(unionStart).Milliseconds()
		unionStart, unionEnd = sp.start, sp.finish
	}
	if open {
		unionMS += unionEnd.Sub(unionStart).Milliseconds()
	}
	out.CriticalPathMS = unionMS
	out.Estimate = estimateTiming(out)
	return out
}

func combineTiming(jobs []BundleJob) *BundleTiming {
	var all []BundleTrace
	for _, job := range jobs {
		all = append(all, job.Trace...)
	}
	return summarizeTrace(all)
}

const (
	estimatePlanSeconds   = 20
	estimateSubSeconds    = 15
	estimateWriteSeconds  = 30
	estimateReviewSeconds = 15
)

func estimateTiming(t *BundleTiming) *BundleEstimate {
	var counts = map[string]int{}
	for _, kind := range t.Kinds {
		if kind.Stage == "harvesting" && kind.Kind == "read" {
			counts["subs"] = kind.Count
		}
	}
	var plan, write, review int
	for _, stage := range t.Stages {
		switch stage.Stage {
		case "planning":
			plan = 1
		case "writing":
			write = stage.Count
		case "reviewing":
			review = stage.Count
		}
	}
	subs := counts["subs"]
	if subs == 0 {
		subs = 1
	}
	estimated := int64(plan*estimatePlanSeconds) + int64(subs*estimateSubSeconds) + int64(write*estimateWriteSeconds) + int64(review*estimateReviewSeconds)
	estimatedMS := estimated * 1000
	actual := t.WallMS
	if actual <= 0 {
		actual = t.TotalMS
	}
	return &BundleEstimate{
		EstimatedMS:  estimatedMS,
		ActualMS:     actual,
		DifferenceMS: actual - estimatedMS,
	}
}
