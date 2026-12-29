package cli

import (
	"context"
	"testing"
	"time"
)

func TestABundleGetsItsOwnBound(t *testing.T) {
	if bundleTimeout <= 0 {
		t.Fatal("bundle assembly must be bounded; it reads the whole conversation")
	}
	if bundleTimeout >= 10*time.Minute {
		t.Fatalf("bundleTimeout = %v, want well under a step bound", bundleTimeout)
	}
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()
	ctx, cancel := withBundleTimeout(parent)
	defer cancel()
	if _, ok := ctx.Deadline(); !ok {
		t.Fatal("withBundleTimeout must set a deadline")
	}
	cancelParent()
	<-ctx.Done()
}
