package main

import (
	"errors"
	"fmt"

	"github.com/commoddity/tributary/backend/config"
	keyspkg "github.com/commoddity/tributary/backend/keys"
)

func checkStartupKeys(cfg config.Config) (*keyspkg.Keyring, error) {
	if cfg.DatabaseURL == "" {
		return nil, nil
	}
	kr, err := keyspkg.NewKeyring(cfg.KeysEncryptionKey)
	if err != nil {
		if errors.Is(err, keyspkg.ErrKeyMissing) {
			return nil, fmt.Errorf("keys: TRIBUTARY_KEYS__ENCRYPTION_KEY is required when TRIBUTARY_DB__URL is set")
		}
		return nil, fmt.Errorf("keys: TRIBUTARY_KEYS__ENCRYPTION_KEY is not a base64 32-byte key")
	}
	return kr, nil
}
