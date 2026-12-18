package auth

import (
	"context"
	"testing"
)

func TestLimitExemptContext(t *testing.T) {
	if LimitExempt(context.Background()) {
		t.Fatal("a plain context must not be limit exempt")
	}
	ctx := WithLimitExempt(context.Background())
	if !LimitExempt(ctx) {
		t.Fatal("a marked context must be limit exempt")
	}
}
