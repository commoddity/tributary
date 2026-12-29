package cli

import (
	"context"
	"time"
)

// bundleTimeout bounds debug-bundle assembly.
const bundleTimeout = 2 * time.Minute

func withBundleTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, bundleTimeout)
}
