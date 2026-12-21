package model

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

type fakeResolver struct {
	key     string
	err     error
	subject string
	calls   int
}

func (f *fakeResolver) ResolveProviderKey(ctx context.Context, _ string) (string, error) {
	f.calls++
	f.subject = SubjectFromContext(ctx)
	if f.err != nil {
		return "", f.err
	}
	return f.key, nil
}

func deepseekChain(srvURL, envKey string) *Chain {
	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{{Provider: "deepseek", Model: "deepseek-flash"}},
		Providers: map[string]config.ProviderConfig{
			"deepseek": {Kind: "deepseek", BaseURL: srvURL},
		},
	}
	keys := map[string]string{}
	if envKey != "" {
		keys["deepseek"] = envKey
	}
	chain, err := NewChainFromConfig(context.Background(), cfg, keys, nil, &MemRecorder{})
	if err != nil {
		panic(err)
	}
	return chain
}

func TestDeepSeekUsesSubjectKey(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer from the subject"}})
	defer srv.Close()
	const planted = "sk-test-planted-subject-key-0001"
	chain := deepseekChain(srv.URL(), "instance-env-key")
	resolver := &fakeResolver{key: planted}
	chain.UseResolver(resolver)

	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, Role: RoleChat}
	ctx := WithSubject(context.Background(), "auth0|subject-a")
	if _, err := chain.Generate(ctx, req); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resolver.subject != "auth0|subject-a" {
		t.Fatalf("resolver subject = %q", resolver.subject)
	}
	auth := srv.Auth()
	if len(auth) == 0 || !strings.Contains(auth[0], planted) {
		t.Fatalf("authorization headers = %v, want the subject key", auth)
	}
	if strings.Contains(auth[0], "instance-env-key") {
		t.Fatal("the instance env key was sent for a subject call")
	}
}

func TestDeepSeekSubjectlessUsesEnvKey(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer from the instance"}})
	defer srv.Close()
	chain := deepseekChain(srv.URL(), "instance-env-key")
	chain.UseResolver(&fakeResolver{key: "sk-test-planted-not-used-0002"})

	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, Role: RoleChat}
	if _, err := chain.Generate(context.Background(), req); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	auth := srv.Auth()
	if len(auth) == 0 || !strings.Contains(auth[0], "instance-env-key") {
		t.Fatalf("authorization headers = %v, want the env key", auth)
	}
}

func TestDeepSeekMissingSubjectKeyRefuses(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "must not be reached"}})
	defer srv.Close()
	chain := deepseekChain(srv.URL(), "instance-env-key")
	chain.UseResolver(&fakeResolver{err: ErrSubjectKeyMissing})

	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, Role: RoleChat}
	ctx := WithSubject(context.Background(), "auth0|no-key")
	_, err := chain.Generate(ctx, req)
	if !errors.Is(err, ErrSubjectKeyMissing) {
		t.Fatalf("err = %v, want ErrSubjectKeyMissing", err)
	}
	if len(srv.Auth()) != 0 {
		t.Fatalf("upstream received %d calls, want none", len(srv.Auth()))
	}
}

func TestDeepSeekStreamUsesSubjectKey(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{StreamChunks: []string{"a sufficiently long answer from the stream"}}})
	defer srv.Close()
	const planted = "sk-test-planted-stream-key-0003"
	chain := deepseekChain(srv.URL(), "instance-env-key")
	chain.UseResolver(&fakeResolver{key: planted})

	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, Role: RoleChat, AllowShort: true}
	ctx := WithSubject(context.Background(), "auth0|stream")
	stream, err := chain.Stream(ctx, req)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	for {
		_, err := stream.Next(ctx)
		if err != nil {
			break
		}
	}
	auth := srv.Auth()
	if len(auth) == 0 || !strings.Contains(auth[0], planted) {
		t.Fatalf("authorization headers = %v, want the subject key", auth)
	}
}

func TestWithoutSubjectOverridesAnAttachedSubject(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer from the instance"}})
	defer srv.Close()
	chain := deepseekChain(srv.URL(), "instance-env-key")
	resolver := &fakeResolver{key: "sk-test-planted-not-used-0004"}
	chain.UseResolver(resolver)

	req := GenerateRequest{Messages: []Message{{Role: "user", Content: "hi"}}, Role: RoleChat}
	ctx := WithSubject(context.Background(), "eval-owner")
	ctx = WithoutSubject(ctx)
	ctx = WithSubject(ctx, "still-eval-owner")
	if _, err := chain.Generate(ctx, req); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resolver.calls != 0 {
		t.Fatalf("resolver called %d times, want 0 for a subjectless request", resolver.calls)
	}
	auth := srv.Auth()
	if len(auth) == 0 || !strings.Contains(auth[0], "instance-env-key") {
		t.Fatalf("authorization headers = %v, want the env key", auth)
	}
}
