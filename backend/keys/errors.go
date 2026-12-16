package keys

import "errors"

// ErrKeyMissing reports that no key-encryption secret was configured.
var ErrKeyMissing = errors.New("keys: key encryption secret is missing")

// ErrKeyMalformed reports that the key-encryption secret is not a base64
// 32-byte key.
var ErrKeyMalformed = errors.New("keys: key encryption secret is malformed")

// ErrDecrypt reports that a sealed provider key could not be opened.
var ErrDecrypt = errors.New("keys: provider key could not be decrypted")

// ErrInvalidKey reports that a submitted provider API key is not a valid
// DeepSeek key format.
var ErrInvalidKey = errors.New("keys: provider API key is not valid")
