package model

import (
	"context"
	"testing"
	"time"
)

func TestProviderLimiter_concurrency(t *testing.T) {
	lim := NewProviderLimiter(2, 0)
	ctx := context.Background()
	if err := lim.Acquire(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lim.Acquire(ctx); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- lim.Acquire(ctx) }()
	select {
	case err := <-done:
		t.Fatalf("unexpected acquire: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	lim.Release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
