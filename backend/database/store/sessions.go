// Session rows: the browser's sign-in state, stored so a restart does not sign
// everyone out. The refresh token is sealed with the keyring, never written in
// the clear.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// WebSessionRecord is one signed-in browser.
type WebSessionRecord struct {
	ID                   string
	Subject              string
	AccessToken          string
	AccessTokenExpiresAt time.Time
	RefreshToken         string
	CreatedAt            time.Time
	IDToken              string
}

// SaveWebSession writes a session, replacing any row with the same id. A refresh
// token is sealed before it reaches the database, so a dump alone cannot mint a
// token.
func (s *Store) SaveWebSession(ctx context.Context, rec WebSessionRecord) error {
	var nonce, ciphertext []byte
	if rec.RefreshToken != "" {
		if s.keyring == nil {
			return errors.New("store: keyring is not configured")
		}
		sealedNonce, sealedCiphertext, err := s.keyring.Seal(rec.RefreshToken)
		if err != nil {
			return err
		}
		nonce, ciphertext = sealedNonce, sealedCiphertext
	}
	created := rec.CreatedAt
	if created.IsZero() {
		created = time.Now()
	}
	return db.New(s.pool).UpsertWebSession(ctx, db.UpsertWebSessionParams{
		ID:                   rec.ID,
		Subject:              rec.Subject,
		AccessToken:          rec.AccessToken,
		AccessTokenExpiresAt: pgtype.Timestamptz{Time: rec.AccessTokenExpiresAt, Valid: true},
		RefreshNonce:         nonce,
		RefreshCiphertext:    ciphertext,
		CreatedAt:            pgtype.Timestamptz{Time: created, Valid: true},
		IDToken:              rec.IDToken,
	})
}

// GetWebSession reads a session and opens its refresh token.
func (s *Store) GetWebSession(ctx context.Context, id string) (WebSessionRecord, error) {
	row, err := db.New(s.pool).GetWebSession(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WebSessionRecord{}, ErrSessionNotFound
		}
		return WebSessionRecord{}, err
	}
	rec := WebSessionRecord{
		ID:                   row.ID,
		Subject:              row.Subject,
		AccessToken:          row.AccessToken,
		AccessTokenExpiresAt: row.AccessTokenExpiresAt.Time,
		CreatedAt:            row.CreatedAt.Time,
		IDToken:              row.IDToken,
	}
	if len(row.RefreshCiphertext) > 0 {
		if s.keyring == nil {
			return WebSessionRecord{}, errors.New("store: keyring is not configured")
		}
		refresh, err := s.keyring.Open(row.RefreshNonce, row.RefreshCiphertext)
		if err != nil {
			return WebSessionRecord{}, err
		}
		rec.RefreshToken = refresh
	}
	return rec, nil
}

// DeleteWebSession removes a session. An absent id is not an error.
func (s *Store) DeleteWebSession(ctx context.Context, id string) error {
	return db.New(s.pool).DeleteWebSession(ctx, id)
}

// DeleteExpiredWebSessions removes every session created at or before cutoff and
// reports how many went.
func (s *Store) DeleteExpiredWebSessions(ctx context.Context, cutoff time.Time) (int64, error) {
	return db.New(s.pool).DeleteExpiredWebSessions(ctx, pgtype.Timestamptz{Time: cutoff, Valid: true})
}

// RawRefreshCiphertext returns the stored bytes for a session's refresh token, so
// a test can prove the plaintext is not there.
func (s *Store) RawRefreshCiphertext(ctx context.Context, id string) ([]byte, error) {
	row, err := db.New(s.pool).GetWebSession(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return row.RefreshCiphertext, nil
}
