//go:build integration

package store

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestASubjectHoldsOneKeyPerProvider(t *testing.T) {
	st := testStore
	ctx := t.Context()
	st.UseKeyring(testStoreKeyring(t))
	subject := "keys-" + uuid.NewString()

	deepseek := "sk-" + uuid.NewString() + uuid.NewString()
	openuncensored := "ou_" + uuid.NewString() + uuid.NewString()
	if _, err := st.SetProviderKey(ctx, subject, "deepseek", "primary", deepseek); err != nil {
		t.Fatalf("set deepseek: %v", err)
	}
	if _, err := st.SetProviderKey(ctx, subject, "openuncensored", "backup", openuncensored); err != nil {
		t.Fatalf("set openuncensored: %v", err)
	}

	gotDeepSeek, err := st.RevealProviderKey(ctx, subject, "deepseek")
	if err != nil {
		t.Fatalf("reveal deepseek: %v", err)
	}
	if gotDeepSeek != deepseek {
		t.Fatal("the deepseek key did not round-trip")
	}
	gotOU, err := st.RevealProviderKey(ctx, subject, "openuncensored")
	if err != nil {
		t.Fatalf("reveal openuncensored: %v", err)
	}
	if gotOU != openuncensored {
		t.Fatal("the openuncensored key did not round-trip")
	}
	if gotDeepSeek == gotOU {
		t.Fatal("both providers resolved the same key")
	}

	if _, err := st.RevealProviderKey(ctx, subject, "kimi"); !errors.Is(err, ErrProviderKeyNotFound) {
		t.Fatalf("err = %v, want ErrProviderKeyNotFound for a provider with no key", err)
	}

	if err := st.DeleteProviderKey(ctx, subject, "deepseek"); err != nil {
		t.Fatalf("delete deepseek: %v", err)
	}
	if _, err := st.RevealProviderKey(ctx, subject, "openuncensored"); err != nil {
		t.Fatalf("deleting one provider's key removed another: %v", err)
	}
}
