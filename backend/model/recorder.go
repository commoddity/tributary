package model

import (
	"context"
	"sync"
)

var _ UsageRecorder = (*MemRecorder)(nil)

// UsageRecorder persists usage events to the ledger.
type UsageRecorder interface {
	Record(ctx context.Context, rec UsageRecord) error
}

// NopRecorder discards records.
type NopRecorder struct{}

func (NopRecorder) Record(context.Context, UsageRecord) error { return nil }

// MemRecorder stores records in memory for tests.
type MemRecorder struct {
	mu      sync.Mutex
	Records []UsageRecord
}

func (m *MemRecorder) Record(_ context.Context, rec UsageRecord) error {
	m.mu.Lock()
	m.Records = append(m.Records, rec)
	m.mu.Unlock()
	return nil
}
