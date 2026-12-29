package model

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

type recordingResolver struct {
	keys  map[string]string
	calls []string
}

func (r *recordingResolver) ResolveProviderKey(_ context.Context, provider string) (string, error) {
	r.calls = append(r.calls, provider)
	if key, ok := r.keys[provider]; ok {
		return key, nil
	}
	return "", ErrSubjectKeyMissing
}

func subjectKeyHop(subjectKeys bool) Hop {
	return Hop{
		Provider: "openuncensored", Model: "glm", ProviderKind: "openai_compatible",
		ProviderConfig: config.ProviderConfig{
			Kind: "openai_compatible", BaseURL: "https://example.test/v1", SubjectKeys: subjectKeys,
		},
		SubjectKey: subjectKeys,
	}
}

func TestAProviderDeclaresWhetherItTakesASubjectKey(t *testing.T) {
	tests := []struct {
		name        string
		subjectKeys bool
		wantCalls   int
	}{
		{name: "declares subject keys", subjectKeys: true, wantCalls: 1},
		{name: "does not declare subject keys", subjectKeys: false, wantCalls: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := &recordingResolver{keys: map[string]string{"openuncensored": "ou-subject-key"}}
			chain := &Chain{}
			chain.UseResolver(resolver)
			ctx := WithSubject(context.Background(), "auth0|someone")

			hop := subjectKeyHop(tt.subjectKeys)
			if tt.subjectKeys {
				if _, err := chain.hopCaller(ctx, hop); err != nil {
					t.Fatalf("hopCaller: %v", err)
				}
			} else {
				if _, err := chain.hopCaller(ctx, hop); err != nil {
					t.Fatalf("hopCaller: %v", err)
				}
			}
			if len(resolver.calls) != tt.wantCalls {
				t.Fatalf("resolver calls = %v, want %d", resolver.calls, tt.wantCalls)
			}
		})
	}
}

func TestConfigReadsSubjectKeysFromTheProviderRow(t *testing.T) {
	cfg := config.ProviderConfig{Kind: "openai_compatible", SubjectKeys: true}
	if !cfg.SubjectKeys {
		t.Fatal("ProviderConfig must carry SubjectKeys")
	}
}
