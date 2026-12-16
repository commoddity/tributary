package stack

import (
	"context"
	"errors"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

type fakeRevealer struct {
	key     string
	err     error
	subject string
}

func (f *fakeRevealer) RevealProviderKey(_ context.Context, subject, _ string) (string, error) {
	f.subject = subject
	if f.err != nil {
		return "", f.err
	}
	return f.key, nil
}

func TestProviderKeyResolverReadsSubjectKey(t *testing.T) {
	rev := &fakeRevealer{key: "sk-test-planted-resolver-key-0001"}
	r := ProviderKeyResolver{Store: rev}
	ctx := model.WithSubject(context.Background(), "auth0|subject-x")
	got, err := r.ResolveProviderKey(ctx, "deepseek")
	if err != nil || got != rev.key {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if rev.subject != "auth0|subject-x" {
		t.Fatalf("subject = %q", rev.subject)
	}
}

func TestProviderKeyResolverMapsMissingKey(t *testing.T) {
	r := ProviderKeyResolver{Store: &fakeRevealer{err: store.ErrProviderKeyNotFound}}
	ctx := model.WithSubject(context.Background(), "auth0|missing")
	if _, err := r.ResolveProviderKey(ctx, "deepseek"); !errors.Is(err, model.ErrSubjectKeyMissing) {
		t.Fatalf("err = %v, want ErrSubjectKeyMissing", err)
	}
	if _, err := r.ResolveProviderKey(context.Background(), "deepseek"); !errors.Is(err, model.ErrSubjectKeyMissing) {
		t.Fatalf("subjectless err = %v, want ErrSubjectKeyMissing", err)
	}
}
