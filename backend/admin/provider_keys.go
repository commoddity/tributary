package admin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
	keyspkg "github.com/commoddity/tributary/backend/keys"
)

// ProviderKeyStore stores one encrypted DeepSeek key per subject.
type ProviderKeyStore interface {
	SetProviderKey(ctx context.Context, subject, provider, label, rawKey string) (store.ProviderKeyMeta, error)
}

// ProviderKeyReader lists provider key metadata for a set of subjects.
type ProviderKeyReader interface {
	ListProviderKeyMeta(ctx context.Context, subjects []string) (map[string]store.ProviderKeyMeta, error)
}

// ProviderKeyAdapter adapts *store.Store to the admin key interfaces.
type ProviderKeyAdapter struct{ Store *store.Store }

func (a ProviderKeyAdapter) SetProviderKey(ctx context.Context, subject, provider, label, rawKey string) (store.ProviderKeyMeta, error) {
	return a.Store.SetProviderKey(ctx, subject, provider, label, rawKey)
}

func (a ProviderKeyAdapter) ListProviderKeyMeta(ctx context.Context, subjects []string) (map[string]store.ProviderKeyMeta, error) {
	return a.Store.ListProviderKeyMeta(ctx, subjects)
}

const defaultKeyProvider = "deepseek"
const maxKeyLabelBytes = 64

type keyMetaJSON struct {
	Provider string `json:"provider"`
	Label    string `json:"label"`
	Last4    string `json:"last4"`
}

func (h *writeHandler) validKey(provider, raw string) (bool, string) {
	if raw == "" {
		return false, "key is required"
	}
	if err := keyspkg.ValidateKey(provider, raw); err != nil {
		return false, "the key is not a valid key for " + provider
	}
	return true, ""
}

func (h *writeHandler) storeProviderKey(w http.ResponseWriter, r *http.Request, subject, provider, label, rawKey string) bool {
	if h.deps.Keys == nil {
		h.log.ErrorContext(r.Context(), "admin", "outcome", "error", "operation", "set_key",
			"error_class", "not_configured")
		writeError(w, http.StatusInternalServerError, "key_store_unavailable", "the key store is not configured")
		return false
	}
	if verified, err := h.checkKey(r.Context(), provider, rawKey); err != nil && !errors.Is(err, keyspkg.ErrKeyUnverified) {
		h.audit(r, "set_key", subject, "invalid")
		writeError(w, http.StatusBadRequest, "invalid_key", err.Error())
		return false
	} else if !verified {
		h.log.InfoContext(r.Context(), "admin", "outcome", "unverified", "operation", "set_key", "provider", provider)
	}
	if _, err := h.deps.Keys.SetProviderKey(r.Context(), subject, provider, label, rawKey); err != nil {
		if errors.Is(err, keyspkg.ErrInvalidKey) {
			h.audit(r, "set_key", subject, "invalid")
			writeError(w, http.StatusBadRequest, "invalid_key", "the key is not a valid key for "+provider)
			return false
		}
		h.log.ErrorContext(r.Context(), "admin", "outcome", "error", "operation", "set_key",
			"error_class", "internal")
		h.audit(r, "set_key", subject, "error")
		writeError(w, http.StatusInternalServerError, "key_store_failed", "the provider key could not be stored")
		return false
	}
	return true
}

func (h *writeHandler) checkKey(ctx context.Context, provider, rawKey string) (bool, error) {
	if h.deps.Providers == nil {
		return false, nil
	}
	row, ok := h.deps.Providers.Provider(provider)
	if !ok {
		return false, nil
	}
	return keyspkg.CheckKey(ctx, keyspkg.CheckRequest{
		ProviderKind: row.Kind, BaseURL: row.BaseURL, Key: rawKey,
	})
}

func normalizeKeyLabel(raw string) (string, bool) {
	label := strings.TrimSpace(raw)
	if len(label) > maxKeyLabelBytes {
		return "", false
	}
	return label, true
}

func (h *writeHandler) setKey(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("id")
	var body struct {
		Key      string `json:"key"`
		Label    string `json:"label"`
		Provider string `json:"provider"`
	}
	if err := decode(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	provider := strings.TrimSpace(body.Provider)
	if provider == "" {
		provider = defaultKeyProvider
	}
	if ok, message := h.validKey(provider, body.Key); !ok {
		writeError(w, http.StatusBadRequest, "invalid_key", message)
		return
	}
	label, ok := normalizeKeyLabel(body.Label)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_label", "label is too long")
		return
	}
	if !h.storeProviderKey(w, r, target, provider, label, body.Key) {
		return
	}
	h.audit(r, "set_key", target, "ok")
	writeJSON(w, http.StatusOK, keyMetaJSON{
		Provider: provider, Label: label, Last4: body.Key[len(body.Key)-4:],
	})
}
