package model

import (
	"context"
	"testing"
	"time"
)

func TestEveryModelCallCarriesItsOwnDeadline(t *testing.T) {
	if CallTimeout <= 0 {
		t.Fatal("a model call must carry a deadline; without one a blocked read hangs the step")
	}
	if CallTimeout >= 8*time.Minute {
		t.Fatalf("CallTimeout = %v, want well under the harvest wall time", CallTimeout)
	}
	ctx, cancel := withCallTimeout(context.Background())
	defer cancel()
	if _, ok := ctx.Deadline(); !ok {
		t.Fatal("withCallTimeout must set a deadline")
	}
}

func TestACallTimeoutDoesNotShortenAnEarlierDeadline(t *testing.T) {
	parent, cancelParent := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelParent()
	ctx, cancel := withCallTimeout(parent)
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("want a deadline")
	}
	parentDeadline, _ := parent.Deadline()
	if deadline.After(parentDeadline) {
		t.Fatal("a call timeout must not extend the caller's earlier deadline")
	}
}
