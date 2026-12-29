package keys

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateKeyByProviderKind(t *testing.T) {
	tests := []struct {
		name string
		kind string
		raw  string
		ok   bool
	}{
		{name: "deepseek key", kind: "deepseek", raw: "sk-" + strings.Repeat("a", 32), ok: true},
		{name: "deepseek key without prefix", kind: "deepseek", raw: strings.Repeat("a", 32), ok: false},
		{name: "deepseek key with space", kind: "deepseek", raw: "sk-" + strings.Repeat("a", 30) + " b", ok: false},
		{name: "openai compatible key", kind: "openai_compatible", raw: "ou_" + strings.Repeat("b", 40), ok: true},
		{name: "openai compatible short key", kind: "openai_compatible", raw: "short", ok: false},
		{name: "openai compatible with newline", kind: "openai_compatible", raw: "ou_" + strings.Repeat("b", 40) + "\n", ok: false},
		{name: "unknown kind uses the generic rule", kind: "who_knows", raw: "k" + strings.Repeat("c", 30), ok: true},
		{name: "unknown kind rejects an empty key", kind: "who_knows", raw: "", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateKey(tt.kind, tt.raw)
			if tt.ok && err != nil {
				t.Fatalf("ValidateKey(%q) = %v, want nil", tt.kind, err)
			}
			if !tt.ok && !errors.Is(err, ErrInvalidKey) {
				t.Fatalf("ValidateKey(%q) = %v, want ErrInvalidKey", tt.kind, err)
			}
		})
	}
}

func TestValidateKeyNeverEchoesTheKey(t *testing.T) {
	const secret = "sk-this-is-a-secret-value-that-must-not-leak-anywhere"
	err := ValidateKey("deepseek", secret+" ")
	if err == nil {
		t.Fatal("want a refusal")
	}
	if strings.Contains(err.Error(), "secret-value") {
		t.Fatalf("the error echoed the key: %v", err)
	}
}
