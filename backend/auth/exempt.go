package auth

import "context"

type limitExemptKey struct{}

// WithLimitExempt returns ctx marked so an authenticated administrator passes
// usage limits without being refused.
func WithLimitExempt(ctx context.Context) context.Context {
	return context.WithValue(ctx, limitExemptKey{}, true)
}

// LimitExempt reports whether ctx belongs to an administrator exempt from
// usage limits.
func LimitExempt(ctx context.Context) bool {
	exempt, _ := ctx.Value(limitExemptKey{}).(bool)
	return exempt
}
