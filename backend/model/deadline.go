package model

import (
	"context"
	"time"
)

// CallTimeout bounds one model call, above the largest legitimate request.
const CallTimeout = 8 * time.Minute

func withCallTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, CallTimeout)
}
