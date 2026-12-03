package identity

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// UserReader reads one user's overrides from the identity provider.
type UserReader interface {
	User(ctx context.Context, id string) (User, error)
}

// OverridesSettings configure the override cache.
type OverridesSettings struct {
	Provider UserReader
	// Defaults apply when the provider has no override, or when the provider
	// cannot be reached.
	Defaults Limits
	TTL      time.Duration
	Now      func() time.Time
	Log      *slog.Logger
}

// Overrides reads per-user daily limits from the auth server's
// app_metadata.tributary, cached per subject. It satisfies usage.Overrides
// structurally: the limiter declares the interface it needs.
type Overrides struct {
	provider UserReader
	defaults Limits
	ttl      time.Duration
	now      func() time.Time
	log      *slog.Logger

	mu    sync.Mutex
	cache map[string]cachedLimits
}

type cachedLimits struct {
	limits  Limits
	expires time.Time
}

// NewOverrides returns a cache in front of the provider.
func NewOverrides(s OverridesSettings) *Overrides {
	if s.Now == nil {
		s.Now = time.Now
	}
	if s.Log == nil {
		s.Log = discardLogger()
	}
	return &Overrides{
		provider: s.Provider, defaults: s.Defaults, ttl: s.TTL,
		now: s.Now, log: s.Log, cache: map[string]cachedLimits{},
	}
}

// For returns a subject's effective limits. A provider failure falls back to
// the configured defaults rather than failing: a management outage must never
// break chat.
func (o *Overrides) For(ctx context.Context, subject string) (Limits, error) {
	o.mu.Lock()
	if entry, ok := o.cache[subject]; ok && o.now().Before(entry.expires) {
		o.mu.Unlock()
		return entry.limits, nil
	}
	o.mu.Unlock()

	user, err := o.provider.User(ctx, subject)
	if err != nil {
		o.log.WarnContext(ctx, "overrides", "outcome", "fallback",
			"operation", "read", "error_class", "provider")
		return o.defaults, nil
	}
	limits := Limits{
		DailyQuick:    orDefault(user.Limits.DailyQuick, o.defaults.DailyQuick),
		DailyResearch: orDefault(user.Limits.DailyResearch, o.defaults.DailyResearch),
	}
	o.mu.Lock()
	o.cache[subject] = cachedLimits{limits: limits, expires: o.now().Add(o.ttl)}
	o.mu.Unlock()
	return limits, nil
}

// Invalidate drops one subject's cached limits, so a write takes effect on the
// next request.
func (o *Overrides) Invalidate(subject string) {
	o.mu.Lock()
	delete(o.cache, subject)
	o.mu.Unlock()
}

// orDefault treats a non-positive override as "not set", because a zero daily
// limit would refuse every request and is never what an operator means by an
// absent field.
func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}
