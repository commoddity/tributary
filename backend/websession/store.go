// Package websession holds the browser's session on the server.
package websession

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

var _ SessionStore = (*Store)(nil)

// Tokens is one sign-in's worth of credentials.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresAt    time.Time
}

// Session is a signed-in browser.
type Session struct {
	Subject   string
	Tokens    Tokens
	CreatedAt time.Time
}

// Refresher trades a refresh token for a fresh pair.
type Refresher interface {
	Refresh(ctx context.Context, refreshToken string) (Tokens, error)
}

// SessionStore is what the sign-in handlers need. Both the in-memory Store and
// the database-backed Postgres satisfy it, so the handlers do not know which one
// holds a session.
type SessionStore interface {
	Create(subject string, tokens Tokens) (string, error)
	Get(id string) (Session, error)
	Delete(id string)
	Sweep() int
	AccessToken(ctx context.Context, id string) (string, error)
}

// Store keeps sessions in memory, keyed by an unguessable id.
type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	refresh  Refresher
	now      func() time.Time
	// skew refreshes this long before expiry, so a request cannot arrive with a
	// token that expires mid-flight.
	skew time.Duration
	// ttl bounds how long a session lives regardless of refreshes.
	ttl time.Duration
}

// Settings configure a Store.
type Settings struct {
	Refresher Refresher
	Now       func() time.Time
	Skew      time.Duration
	TTL       time.Duration
}

// New returns an empty Store.
func New(s Settings) *Store {
	if s.Now == nil {
		s.Now = time.Now
	}
	if s.Skew == 0 {
		s.Skew = 30 * time.Second
	}
	if s.TTL == 0 {
		s.TTL = 12 * time.Hour
	}
	return &Store{
		sessions: make(map[string]*Session),
		refresh:  s.Refresher,
		now:      s.Now,
		skew:     s.Skew,
		ttl:      s.TTL,
	}
}

// Create stores tokens under a new id and returns that id.
func (s *Store) Create(subject string, tokens Tokens) (string, error) {
	id, err := newID()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = &Session{Subject: subject, Tokens: tokens, CreatedAt: s.now()}
	return id, nil
}

// Get returns the session for id.
func (s *Store) Get(id string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok {
		return Session{}, ErrNoSession
	}
	if s.now().Sub(sess.CreatedAt) >= s.ttl {
		delete(s.sessions, id)
		return Session{}, ErrNoSession
	}
	return *sess, nil
}

// Delete removes the session for id. An absent id is not an error: signing out
// twice is still signing out.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}

// Sweep drops every session past its TTL and returns how many went.
func (s *Store) Sweep() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	dropped := 0
	for id, sess := range s.sessions {
		if now.Sub(sess.CreatedAt) >= s.ttl {
			delete(s.sessions, id)
			dropped++
		}
	}
	return dropped
}

// Len reports how many sessions are held. Tests and tests alone use it.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions)
}

func (s *Store) AccessToken(ctx context.Context, id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.sessions[id]
	if !ok {
		return "", ErrNoSession
	}
	if s.now().Sub(sess.CreatedAt) >= s.ttl {
		delete(s.sessions, id)
		return "", ErrNoSession
	}
	if s.now().Add(s.skew).Before(sess.Tokens.ExpiresAt) {
		return sess.Tokens.AccessToken, nil
	}
	if s.refresh == nil || sess.Tokens.RefreshToken == "" {
		delete(s.sessions, id)
		return "", ErrNoSession
	}

	fresh, err := s.refresh.Refresh(ctx, sess.Tokens.RefreshToken)
	if err != nil {
		delete(s.sessions, id)
		return "", ErrNoSession
	}
	if fresh.RefreshToken == "" {
		fresh.RefreshToken = sess.Tokens.RefreshToken
	}
	if fresh.IDToken == "" {
		fresh.IDToken = sess.Tokens.IDToken
	}
	sess.Tokens = fresh
	return fresh.AccessToken, nil
}

// newID returns 32 bytes of randomness, URL-safe.
func newID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
