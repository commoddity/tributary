// A session store backed by a database row, so a restart does not sign everyone
// out. The refresh token is stored sealed by the caller's repository; this file
// only decides when to refresh and what to cache.
package websession

import (
	"context"
	"errors"
	"sync"
	"time"
)

var _ SessionStore = (*Postgres)(nil)

// Repository persists one session per row. A database package satisfies it.
type Repository interface {
	GetSession(ctx context.Context, id string) (StoredSession, error)
	SaveSession(ctx context.Context, s StoredSession) error
	DeleteSession(ctx context.Context, id string) error
	DeleteSessionsCreatedAtOrBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

// StoredSession is one row: the browser's sign-in state.
type StoredSession struct {
	ID                   string
	Subject              string
	AccessToken          string
	AccessTokenExpiresAt time.Time
	RefreshToken         string
	CreatedAt            time.Time
	IDToken              string
}

// PostgresSettings configure a database-backed store. CacheTTL caches a read
// session for that long and zero disables it, so a process with no browser
// traffic pays no staleness and every request reads through.
type PostgresSettings struct {
	Repository Repository
	Refresher  Refresher
	Now        func() time.Time
	Skew       time.Duration
	TTL        time.Duration
	CacheTTL   time.Duration
}

// Postgres keeps sessions in a repository, optionally behind a short-lived cache.
type Postgres struct {
	repo     Repository
	refresh  Refresher
	now      func() time.Time
	skew     time.Duration
	ttl      time.Duration
	cacheTTL time.Duration

	mu    sync.Mutex
	cache map[string]cachedSession
}

type cachedSession struct {
	session   StoredSession
	expiresAt time.Time
}

// NewPostgres returns a store over the repository.
func NewPostgres(s PostgresSettings) *Postgres {
	if s.Now == nil {
		s.Now = time.Now
	}
	if s.Skew == 0 {
		s.Skew = 30 * time.Second
	}
	if s.TTL == 0 {
		s.TTL = 12 * time.Hour
	}
	return &Postgres{
		repo:     s.Repository,
		refresh:  s.Refresher,
		now:      s.Now,
		skew:     s.Skew,
		ttl:      s.TTL,
		cacheTTL: s.CacheTTL,
		cache:    make(map[string]cachedSession),
	}
}

// Create stores tokens under id.
func (s *Postgres) Create(subject string, tokens Tokens) (string, error) {
	id, err := newID()
	if err != nil {
		return "", err
	}
	rec := StoredSession{
		ID:                   id,
		Subject:              subject,
		AccessToken:          tokens.AccessToken,
		AccessTokenExpiresAt: tokens.ExpiresAt,
		RefreshToken:         tokens.RefreshToken,
		CreatedAt:            s.now(),
		IDToken:              tokens.IDToken,
	}
	if err := s.repo.SaveSession(context.Background(), rec); err != nil {
		return "", err
	}
	s.remember(rec)
	return id, nil
}

// Get returns the session for id.
func (s *Postgres) Get(id string) (Session, error) {
	rec, err := s.load(context.Background(), id)
	if err != nil {
		return Session{}, err
	}
	return Session{
		Subject:   rec.Subject,
		CreatedAt: rec.CreatedAt,
		Tokens: Tokens{
			AccessToken:  rec.AccessToken,
			RefreshToken: rec.RefreshToken,
			IDToken:      rec.IDToken,
			ExpiresAt:    rec.AccessTokenExpiresAt,
		},
	}, nil
}

// Delete removes the session for id and drops any cached copy, so a signed-out
// browser stops working on its next request rather than when the entry expires.
func (s *Postgres) Delete(id string) {
	s.forget(id)
	_ = s.repo.DeleteSession(context.Background(), id)
}

// Sweep removes every session past its TTL and returns how many went.
func (s *Postgres) Sweep() int {
	cutoff := s.now().Add(-s.ttl)
	n, err := s.repo.DeleteSessionsCreatedAtOrBefore(context.Background(), cutoff)
	if err != nil {
		return 0
	}
	s.clearCache()
	return int(n)
}

// AccessToken returns a usable access token for id, refreshing it when it is
// close to expiry and deleting the session when the refresh fails.
func (s *Postgres) AccessToken(ctx context.Context, id string) (string, error) {
	rec, err := s.load(ctx, id)
	if err != nil {
		return "", err
	}
	if s.now().Add(s.skew).Before(rec.AccessTokenExpiresAt) {
		return rec.AccessToken, nil
	}
	if s.refresh == nil || rec.RefreshToken == "" {
		s.Delete(id)
		return "", ErrNoSession
	}
	fresh, err := s.refresh.Refresh(ctx, rec.RefreshToken)
	if err != nil {
		s.Delete(id)
		return "", ErrNoSession
	}
	if fresh.RefreshToken == "" {
		fresh.RefreshToken = rec.RefreshToken
	}
	if fresh.IDToken == "" {
		fresh.IDToken = rec.IDToken
	}
	rec.AccessToken = fresh.AccessToken
	rec.AccessTokenExpiresAt = fresh.ExpiresAt
	rec.RefreshToken = fresh.RefreshToken
	rec.IDToken = fresh.IDToken
	if err := s.repo.SaveSession(ctx, rec); err != nil {
		return "", err
	}
	s.remember(rec)
	return fresh.AccessToken, nil
}

func (s *Postgres) load(ctx context.Context, id string) (StoredSession, error) {
	if rec, ok := s.cached(id); ok {
		return rec, nil
	}
	rec, err := s.repo.GetSession(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNoStoredSession) {
			return StoredSession{}, ErrNoSession
		}
		return StoredSession{}, err
	}
	if s.now().Sub(rec.CreatedAt) >= s.ttl {
		s.Delete(id)
		return StoredSession{}, ErrNoSession
	}
	s.remember(rec)
	return rec, nil
}

func (s *Postgres) cached(id string) (StoredSession, bool) {
	if s.cacheTTL <= 0 {
		return StoredSession{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.cache[id]
	if !ok || s.now().After(entry.expiresAt) {
		delete(s.cache, id)
		return StoredSession{}, false
	}
	return entry.session, true
}

func (s *Postgres) remember(rec StoredSession) {
	if s.cacheTTL <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[rec.ID] = cachedSession{session: rec, expiresAt: s.now().Add(s.cacheTTL)}
}

func (s *Postgres) forget(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cache, id)
}

func (s *Postgres) clearCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]cachedSession)
}
