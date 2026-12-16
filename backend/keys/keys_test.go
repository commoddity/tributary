package keys

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func testEncodedKey(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	for i := range b {
		b[i] = byte(i + 1)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestNewKeyring(t *testing.T) {
	tests := []struct {
		name    string
		encoded string
		wantErr error
	}{
		{name: "valid 32 byte key", encoded: testEncodedKey(t)},
		{name: "empty", encoded: "", wantErr: ErrKeyMissing},
		{name: "short base64", encoded: base64.StdEncoding.EncodeToString([]byte("short")), wantErr: ErrKeyMalformed},
		{name: "not base64", encoded: "not-base64-!!!canary", wantErr: ErrKeyMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewKeyring(tt.encoded)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && tt.encoded != "" && strings.Contains(err.Error(), tt.encoded) {
				t.Fatalf("error %q echoes the encryption key", err)
			}
		})
	}
}

func TestSealOpenRoundTrip(t *testing.T) {
	kr, err := NewKeyring(testEncodedKey(t))
	if err != nil {
		t.Fatal(err)
	}
	const planted = "sk-test-planted-provider-key-0001"
	nonce, ciphertext, err := kr.Seal(planted)
	if err != nil {
		t.Fatal(err)
	}
	if len(nonce) != 12 {
		t.Fatalf("nonce length = %d, want 12", len(nonce))
	}
	if strings.Contains(string(ciphertext), planted) {
		t.Fatal("ciphertext contains the plaintext key")
	}
	got, err := kr.Open(nonce, ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if got != planted {
		t.Fatalf("Open = %q, want the planted key", got)
	}
	nonce2, ciphertext2, err := kr.Seal(planted)
	if err != nil {
		t.Fatal(err)
	}
	if string(nonce) == string(nonce2) {
		t.Fatal("two seals reused the same nonce")
	}
	if string(ciphertext) == string(ciphertext2) {
		t.Fatal("two seals produced identical ciphertext")
	}
}

func TestOpenRejectsTampering(t *testing.T) {
	kr, err := NewKeyring(testEncodedKey(t))
	if err != nil {
		t.Fatal(err)
	}
	nonce, ciphertext, err := kr.Seal("sk-test-planted-provider-key-0002")
	if err != nil {
		t.Fatal(err)
	}
	badNonce := append([]byte(nil), nonce...)
	badNonce[0] ^= 0xff
	if _, err := kr.Open(badNonce, ciphertext); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("tampered nonce err = %v, want ErrDecrypt", err)
	}
	badCipher := append([]byte(nil), ciphertext...)
	badCipher[len(badCipher)-1] ^= 0xff
	if _, err := kr.Open(nonce, badCipher); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("tampered ciphertext err = %v, want ErrDecrypt", err)
	}
}

func TestHashHex(t *testing.T) {
	const planted = "sk-test-planted-provider-key-0003"
	sum := sha256.Sum256([]byte(planted))
	if got, want := HashHex(planted), hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("HashHex = %q, want %q", got, want)
	}
}

func TestValidateDeepSeekKey(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{name: "valid", raw: "sk-test-0123456789abcdef01234567"},
		{name: "valid with underscore and dash", raw: "sk-test_0123456789-abcdefghij"},
		{name: "empty", raw: "", wantErr: ErrInvalidKey},
		{name: "too short", raw: "sk-test-short", wantErr: ErrInvalidKey},
		{name: "wrong prefix", raw: "pk-test-0123456789abcdef01234567", wantErr: ErrInvalidKey},
		{name: "leading whitespace", raw: " sk-test-0123456789abcdef01234567", wantErr: ErrInvalidKey},
		{name: "trailing newline", raw: "sk-test-0123456789abcdef01234567\n", wantErr: ErrInvalidKey},
		{name: "space inside", raw: "sk-test 0123456789abcdef01234567", wantErr: ErrInvalidKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDeepSeekKey(tt.raw)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil && tt.raw != "" && strings.Contains(err.Error(), "sk-test") {
				t.Fatalf("error %q echoes the key", err)
			}
		})
	}
}
