package model

import (
	"context"
	"time"
)

// CallTimeout bounds one model call. A provider that accepts a connection and then
// stops sending would otherwise hold the step open until the harvest wall time, and a
// wall-time deadline does not help when the transport ignores it.
const CallTimeout = 3 * time.Minute

func withCallTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, CallTimeout)
}
