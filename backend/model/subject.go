package model

import "context"

type subjectKey struct{}

type subjectlessKey struct{}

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

// WithoutSubject returns ctx whose model calls use the instance provider key,
// ignoring any subject attached to the work.
func WithoutSubject(ctx context.Context) context.Context {
	return context.WithValue(ctx, subjectlessKey{}, true)
}

// IsSubjectless reports whether ctx asks model calls to ignore the subject.
func IsSubjectless(ctx context.Context) bool {
	ok, _ := ctx.Value(subjectlessKey{}).(bool)
	return ok
}

// ProviderKeyResolver resolves one subject's provider API key for a call.
type ProviderKeyResolver interface {
	ResolveProviderKey(ctx context.Context, provider string) (string, error)
}
