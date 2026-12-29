// Package keys validates, hashes and seals per-user model provider API keys.
package keys

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

const (
	keySize   = 32
	nonceSize = 12
	minKeyLen = 20
	maxKeyLen = 200
)

// Keyring holds the AES-256-GCM key that seals stored provider keys.
type Keyring struct {
	aead cipher.AEAD
}

// NewKeyring parses a base64-encoded 32-byte key. An empty value returns
// ErrKeyMissing; anything that is not 32 decoded bytes returns ErrKeyMalformed.
// The error never includes the input value.
func NewKeyring(encoded string) (*Keyring, error) {
	if encoded == "" {
		return nil, ErrKeyMissing
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) != keySize {
		return nil, ErrKeyMalformed
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, ErrKeyMalformed
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrKeyMalformed
	}
	return &Keyring{aead: aead}, nil
}

// Seal encrypts plaintext with a fresh random 12-byte nonce.
func (k *Keyring) Seal(plaintext string) (nonce, ciphertext []byte, err error) {
	nonce = make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	ciphertext = k.aead.Seal(nil, nonce, []byte(plaintext), nil)
	return nonce, ciphertext, nil
}

// Open decrypts a ciphertext sealed by Seal with the same nonce.
func (k *Keyring) Open(nonce, ciphertext []byte) (string, error) {
	if len(nonce) != nonceSize {
		return "", ErrDecrypt
	}
	plain, err := k.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrDecrypt
	}
	return string(plain), nil
}

// HashHex returns the lowercase SHA-256 hex digest of a provider key.
func HashHex(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// ValidateDeepSeekKey accepts a bare DeepSeek key (`sk-` followed by 20–200
// URL-safe characters) with no surrounding whitespace. Errors never echo it.
func ValidateDeepSeekKey(raw string) error {
	if !strings.HasPrefix(raw, "sk-") || strings.ContainsAny(raw, " \t\r\n") {
		return ErrInvalidKey
	}
	body := raw[len("sk-"):]
	if len(body) < minKeyLen || len(raw) > maxKeyLen {
		return ErrInvalidKey
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			continue
		}
		return ErrInvalidKey
	}
	return nil
}

// genericMinKeyLen and genericMaxKeyLen bound a key whose provider has no
// specific rule. Long enough to exclude a placeholder, short enough for any
// real token.
const (
	genericMinKeyLen = 16
	genericMaxKeyLen = 512
)

// ValidateKey checks a submitted key against its provider kind. A provider with
// no specific rule gets a generic shape check, so an unknown provider still
// refuses an empty or obviously broken value.
func ValidateKey(providerKind, raw string) error {
	switch strings.ToLower(strings.TrimSpace(providerKind)) {
	case "deepseek":
		return ValidateDeepSeekKey(raw)
	}
	return validateGenericKey(raw)
}

func validateGenericKey(raw string) error {
	if len(raw) < genericMinKeyLen || len(raw) > genericMaxKeyLen {
		return ErrInvalidKey
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c <= ' ' || c > '~' {
			return ErrInvalidKey
		}
	}
	return nil
}
