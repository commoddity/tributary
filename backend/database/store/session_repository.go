// The database side of the browser session: it turns a row into the shape the
// session package expects and back, leaving the refresh policy to that package.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/commoddity/tributary/backend/websession"
)

// SessionRepository adapts the store to websession.Repository.
type SessionRepository struct{ Store *Store }

// GetSession reads one session row.
func (r SessionRepository) GetSession(ctx context.Context, id string) (websession.StoredSession, error) {
	rec, err := r.Store.GetWebSession(ctx, id)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return websession.StoredSession{}, websession.ErrNoStoredSession
		}
		return websession.StoredSession{}, err
	}
	return websession.StoredSession{
		ID:                   rec.ID,
		Subject:              rec.Subject,
		AccessToken:          rec.AccessToken,
		AccessTokenExpiresAt: rec.AccessTokenExpiresAt,
		RefreshToken:         rec.RefreshToken,
		CreatedAt:            rec.CreatedAt,
		IDToken:              rec.IDToken,
	}, nil
}

// SaveSession writes one session row.
func (r SessionRepository) SaveSession(ctx context.Context, s websession.StoredSession) error {
	return r.Store.SaveWebSession(ctx, WebSessionRecord{
		ID:                   s.ID,
		Subject:              s.Subject,
		AccessToken:          s.AccessToken,
		AccessTokenExpiresAt: s.AccessTokenExpiresAt,
		RefreshToken:         s.RefreshToken,
		CreatedAt:            s.CreatedAt,
		IDToken:              s.IDToken,
	})
}

// DeleteSession removes one session row.
func (r SessionRepository) DeleteSession(ctx context.Context, id string) error {
	return r.Store.DeleteWebSession(ctx, id)
}

// DeleteSessionsCreatedAtOrBefore sweeps sessions older than cutoff.
func (r SessionRepository) DeleteSessionsCreatedAtOrBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.Store.DeleteExpiredWebSessions(ctx, cutoff)
}
