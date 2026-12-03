package usage

import (
	"context"
	"fmt"
	"sync"

	"github.com/commoddity/tributary/internal/model"
)

// recorderKey carries a *Recorder in a request context.
type recorderKey struct{}

// Recorder collects the usage of every model call a request makes, so the
// answer can be settled in one transaction. model.Chain calls Record once per
// model call, including each provider fallback.
type Recorder struct {
	mu      sync.Mutex
	records []model.UsageRecord
}

// WithRecorder returns ctx carrying rec.
func WithRecorder(ctx context.Context, rec *Recorder) context.Context {
	return context.WithValue(ctx, recorderKey{}, rec)
}

// FromContext returns the recorder in ctx, or nil.
func FromContext(ctx context.Context) *Recorder {
	rec, _ := ctx.Value(recorderKey{}).(*Recorder)
	return rec
}

// Record appends one model call. It satisfies model.UsageRecorder, so a caller
// that already holds a *Recorder cannot accidentally settle the shared
// instance recorder: chain wiring uses a per-request recorder instead.
func (r *Recorder) Record(_ context.Context, rec model.UsageRecord) error {
	r.mu.Lock()
	r.records = append(r.records, rec)
	r.mu.Unlock()
	return nil
}

// Records returns a copy of everything recorded so far.
func (r *Recorder) Records() []model.UsageRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]model.UsageRecord{}, r.records...)
}

// Len is the number of recorded model calls.
func (r *Recorder) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.records)
}

// RequestRecorder returns the recorder a chain should write to for ctx. A
// request with no recorder gets a throwaway one so the chain never blocks.
func RequestRecorder(ctx context.Context) model.UsageRecorder {
	if rec := FromContext(ctx); rec != nil {
		return rec
	}
	return model.NopRecorder{}
}

// ChainRecorder routes model.Chain's per-call records to the request's
// recorder. Wire this into model.Chain.Recorder once at startup.
type ChainRecorder struct{}

// Record writes to the recorder carried by ctx, or drops the record.
func (ChainRecorder) Record(ctx context.Context, rec model.UsageRecord) error {
	r := FromContext(ctx)
	if r == nil {
		return nil
	}
	return r.Record(ctx, rec)
}

var _ model.UsageRecorder = ChainRecorder{}
var _ model.UsageRecorder = (*Recorder)(nil)

// String makes a recorder readable in a test failure message.
func (r *Recorder) String() string { return fmt.Sprintf("usage.Recorder(%d records)", r.Len()) }
