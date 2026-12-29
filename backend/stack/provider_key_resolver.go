package stack

import (
	"context"
	"errors"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

// KeyRevealer decrypts the subject's stored provider key.
type KeyRevealer interface {
	RevealProviderKey(ctx context.Context, subject, provider string) (string, error)
}

var _ model.ProviderKeyResolver = ProviderKeyResolver{}

// ProviderKeyResolver reads a signed-in subject's stored provider key.
type ProviderKeyResolver struct {
	Store KeyRevealer
}

// ResolveProviderKey decrypts the subject's key for provider.
func (r ProviderKeyResolver) ResolveProviderKey(ctx context.Context, provider string) (string, error) {
	subject := model.SubjectFromContext(ctx)
	if subject == "" {
		return "", model.ErrSubjectKeyMissing
	}
	if r.Store == nil {
		return "", model.ErrSubjectKeyMissing
	}
	key, err := r.Store.RevealProviderKey(ctx, subject, provider)
	if errors.Is(err, store.ErrProviderKeyNotFound) {
		return "", model.MissingSubjectKey(provider)
	}
	if err != nil {
		return "", err
	}
	if key == "" {
		return "", model.MissingSubjectKey(provider)
	}
	return key, nil
}
