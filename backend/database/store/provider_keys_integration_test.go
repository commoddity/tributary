//go:build integration

package store

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/google/uuid"

	keyspkg "github.com/commoddity/tributary/backend/keys"
)

func testStoreKeyring(t *testing.T) *keyspkg.Keyring {
	t.Helper()
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(200 - i)
	}
	kr, err := keyspkg.NewKeyring(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatal(err)
	}
	return kr
}

func TestProviderKeys(t *testing.T) {
	st := testStore
	ctx := context.Background()
	kr := testStoreKeyring(t)
	st.UseKeyring(kr)
	subject := "provider-key-" + uuid.NewString()
	t.Cleanup(func() {
		if err := st.DeleteProviderKey(context.Background(), subject, "deepseek"); err != nil {
			t.Errorf("cleanup provider key: %v", err)
		}
	})
	const planted = "sk-test-planted-provider-key-0005"

	meta, err := st.SetProviderKey(ctx, subject, "deepseek", "primary", planted)
	if err != nil {
		t.Fatalf("SetProviderKey: %v", err)
	}
	if meta.Last4 != planted[len(planted)-4:] || meta.Label != "primary" {
		t.Fatalf("meta = %+v, want last4 %q and label primary", meta, planted[len(planted)-4:])
	}
	revealed, err := st.RevealProviderKey(ctx, subject, "deepseek")
	if err != nil {
		t.Fatalf("RevealProviderKey: %v", err)
	}
	if revealed != planted {
		t.Fatal("RevealProviderKey did not return the planted key")
	}
	readMeta, err := st.ReadProviderKeyMeta(ctx, subject, "deepseek")
	if err != nil {
		t.Fatalf("ReadProviderKeyMeta: %v", err)
	}
	if readMeta != meta {
		t.Fatalf("metadata = %+v, want %+v", readMeta, meta)
	}

	var hash, nonce, ciphertext []byte
	if err := st.pool.QueryRow(ctx,
		`SELECT key_hash, nonce, ciphertext FROM user_provider_keys WHERE subject = $1`,
		subject).Scan(&hash, &nonce, &ciphertext); err != nil {
		t.Fatal(err)
	}
	if string(hash) != keyspkg.HashHex(planted) {
		t.Fatalf("stored hash does not match sha256 of the key")
	}
	if string(ciphertext) == planted {
		t.Fatal("stored ciphertext is plaintext")
	}
	if len(nonce) != 12 {
		t.Fatalf("nonce length = %d, want 12", len(nonce))
	}

	const replaced = "sk-test-replaced-provider-key-0006"
	meta2, err := st.SetProviderKey(ctx, subject, "deepseek", "rotated", replaced)
	if err != nil {
		t.Fatalf("replace SetProviderKey: %v", err)
	}
	if meta2.Last4 != replaced[len(replaced)-4:] || meta2.Label != "rotated" {
		t.Fatalf("replaced meta = %+v", meta2)
	}
	if got, err := st.RevealProviderKey(ctx, subject, "deepseek"); err != nil || got != replaced {
		t.Fatalf("replaced reveal: got %q err %v", got, err)
	}

	if err := st.DeleteProviderKey(ctx, subject, "deepseek"); err != nil {
		t.Fatalf("DeleteProviderKey: %v", err)
	}
	if _, err := st.RevealProviderKey(ctx, subject, "deepseek"); !errors.Is(err, ErrProviderKeyNotFound) {
		t.Fatalf("reveal after delete err = %v, want ErrProviderKeyNotFound", err)
	}
}

func TestProviderKeyListMetadata(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	const plantedA = "sk-test-planted-provider-key-0007"
	const plantedB = "sk-test-planted-provider-key-0008"
	subjectA := "provider-key-a-" + uuid.NewString()
	subjectB := "provider-key-b-" + uuid.NewString()
	missing := "provider-key-missing-" + uuid.NewString()
	t.Cleanup(func() {
		for _, s := range []string{subjectA, subjectB} {
			if err := st.DeleteProviderKey(context.Background(), s, "deepseek"); err != nil {
				t.Errorf("cleanup provider key: %v", err)
			}
		}
	})
	if _, err := st.SetProviderKey(ctx, subjectA, "deepseek", "alpha", plantedA); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetProviderKey(ctx, subjectB, "deepseek", "beta", plantedB); err != nil {
		t.Fatal(err)
	}

	metas, err := st.ListProviderKeyMeta(ctx, []string{subjectA, subjectB, missing})
	if err != nil {
		t.Fatalf("ListProviderKeyMeta: %v", err)
	}
	if got := metas[subjectA]; got.Provider != "deepseek" || got.Label != "alpha" || got.Last4 != plantedA[len(plantedA)-4:] {
		t.Fatalf("meta A = %+v", got)
	}
	if got := metas[subjectB]; got.Provider != "deepseek" || got.Label != "beta" || got.Last4 != plantedB[len(plantedB)-4:] {
		t.Fatalf("meta B = %+v", got)
	}
	if _, ok := metas[missing]; ok {
		t.Fatal("missing subject returned metadata")
	}
	empty, err := st.ListProviderKeyMeta(ctx, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty list = %v, %v", empty, err)
	}
}

func TestProviderKeyRejectsMalformed(t *testing.T) {
	st := testStore
	ctx := context.Background()
	st.UseKeyring(testStoreKeyring(t))
	subject := "provider-key-bad-" + uuid.NewString()
	t.Cleanup(func() {
		if err := st.DeleteProviderKey(context.Background(), subject, "deepseek"); err != nil {
			t.Errorf("cleanup provider key: %v", err)
		}
	})
	const bad = "not-a-deepseek-key"
	_, err := st.SetProviderKey(ctx, subject, "deepseek", "primary", bad)
	if !errors.Is(err, keyspkg.ErrInvalidKey) {
		t.Fatalf("err = %v, want ErrInvalidKey", err)
	}
	if _, err := st.ReadProviderKeyMeta(ctx, subject, "deepseek"); !errors.Is(err, ErrProviderKeyNotFound) {
		t.Fatalf("meta after rejected key: err = %v, want ErrProviderKeyNotFound", err)
	}
}
