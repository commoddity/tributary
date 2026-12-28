package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	keyspkg "github.com/commoddity/tributary/backend/keys"
)

// ProviderKeyMeta is the non-secret view of a stored provider key.
type ProviderKeyMeta struct {
	Provider string
	Label    string
	Last4    string
}

// UseKeyring sets the keyring that seals and reveals provider keys. Configure
// it before the store serves requests.
func (s *Store) UseKeyring(k *keyspkg.Keyring) { s.keyring = k }

// SetProviderKey seals rawKey and stores it as the subject's key for provider,
// replacing any existing one. Validation is the caller's job, because only it
// knows the provider's kind.
func (s *Store) SetProviderKey(ctx context.Context, subject, provider, label, rawKey string) (ProviderKeyMeta, error) {
	if err := keyspkg.ValidateKey(provider, rawKey); err != nil {
		return ProviderKeyMeta{}, err
	}
	if s.keyring == nil {
		return ProviderKeyMeta{}, errors.New("store: keyring is not configured")
	}
	nonce, ciphertext, err := s.keyring.Seal(rawKey)
	if err != nil {
		return ProviderKeyMeta{}, fmt.Errorf("store: seal provider key: %w", err)
	}
	meta := ProviderKeyMeta{Provider: provider, Label: label, Last4: rawKey[len(rawKey)-4:]}
	if err := db.New(s.pool).UpsertProviderKey(ctx, db.UpsertProviderKeyParams{
		Subject:    subject,
		Provider:   provider,
		Label:      label,
		Last4:      meta.Last4,
		KeyHash:    []byte(keyspkg.HashHex(rawKey)),
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}); err != nil {
		return ProviderKeyMeta{}, fmt.Errorf("store: set provider key: %w", err)
	}
	return meta, nil
}

// RevealProviderKey decrypts and returns the subject's stored key for provider.
func (s *Store) RevealProviderKey(ctx context.Context, subject, provider string) (string, error) {
	if s.keyring == nil {
		return "", errors.New("store: keyring is not configured")
	}
	row, err := db.New(s.pool).GetProviderKey(ctx, db.GetProviderKeyParams{
		Subject: subject, Provider: provider,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrProviderKeyNotFound
	}
	if err != nil {
		return "", fmt.Errorf("store: get provider key: %w", err)
	}
	raw, err := s.keyring.Open(row.Nonce, row.Ciphertext)
	if err != nil {
		return "", err
	}
	return raw, nil
}

// ReadProviderKeyMeta returns only the provider, label and last4 of a stored key.
func (s *Store) ReadProviderKeyMeta(ctx context.Context, subject, provider string) (ProviderKeyMeta, error) {
	row, err := db.New(s.pool).GetProviderKeyMeta(ctx, db.GetProviderKeyMetaParams{
		Subject: subject, Provider: provider,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderKeyMeta{}, ErrProviderKeyNotFound
	}
	if err != nil {
		return ProviderKeyMeta{}, fmt.Errorf("store: provider key meta: %w", err)
	}
	return ProviderKeyMeta{Provider: row.Provider, Label: row.Label, Last4: row.Last4}, nil
}

// ListProviderKeyMeta returns metadata for each subject that has a stored key.
func (s *Store) ListProviderKeyMeta(ctx context.Context, subjects []string) (map[string]ProviderKeyMeta, error) {
	out := map[string]ProviderKeyMeta{}
	if len(subjects) == 0 {
		return out, nil
	}
	rows, err := db.New(s.pool).ListProviderKeyMetas(ctx, subjects)
	if err != nil {
		return nil, fmt.Errorf("store: list provider key meta: %w", err)
	}
	for _, row := range rows {
		out[row.Subject] = ProviderKeyMeta{Provider: row.Provider, Label: row.Label, Last4: row.Last4}
	}
	return out, nil
}

// DeleteProviderKey removes the subject's key for provider.
func (s *Store) DeleteProviderKey(ctx context.Context, subject, provider string) error {
	if err := db.New(s.pool).DeleteProviderKey(ctx, db.DeleteProviderKeyParams{
		Subject: subject, Provider: provider,
	}); err != nil {
		return fmt.Errorf("store: delete provider key: %w", err)
	}
	return nil
}
