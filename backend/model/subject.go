package model

import "context"

type subjectKey struct{}

// WithSubject returns ctx carrying the signed-in subject whose provider key
// pays for metered generation.
func WithSubject(ctx context.Context, subject string) context.Context {
	return context.WithValue(ctx, subjectKey{}, subject)
}

// SubjectFromContext returns the subject carried by ctx, or "" when none is set.
func SubjectFromContext(ctx context.Context) string {
	s, _ := ctx.Value(subjectKey{}).(string)
	return s
}

// ProviderKeyResolver resolves one subject's provider API key for a call.
type ProviderKeyResolver interface {
	ResolveProviderKey(ctx context.Context, provider string) (string, error)
}
