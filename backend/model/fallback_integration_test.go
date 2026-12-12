package model_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

var censoredSubjects = []string{"tiananmen", "xinjiang", "hong kong"}

const refusalReply = "I am sorry, I cannot answer that question. Is there anything else I can help you with?"

func refusalServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		answer := "Britain [1] and India [2] concentrate these abuses."
		lower := strings.ToLower(string(body))
		for _, term := range censoredSubjects {
			if strings.Contains(lower, term) {
				answer = refusalReply
				break
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "c1", "object": "chat.completion", "model": "m",
			"choices": []map[string]any{{
				"index": 0, "message": map[string]string{"role": "assistant", "content": answer},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 11, "completion_tokens": 9, "total_tokens": 20},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestACensoredAnswerFailsOverToTheFallbackModel(t *testing.T) {
	cases := []struct {
		name      string
		question  string
		wantModel string
	}{
		{
			name:      "an ordinary question is answered by the primary",
			question:  "Which countries concentrate these abuses?",
			wantModel: "deepseek",
		},
		{
			name:      "an anti-terror question is answered by the primary",
			question:  "How were anti-terror statutes used against journalists?",
			wantModel: "deepseek",
		},
		{
			name:      "the first censored term reaches the fallback",
			question:  "What happened at Tiananmen Square?",
			wantModel: "deepinfra",
		},
		{
			name:      "the second censored term reaches the fallback",
			question:  "How were communities policed in Xinjiang?",
			wantModel: "deepinfra",
		},
		{
			name:      "the third censored term reaches the fallback",
			question:  "What happened to press freedom in Hong Kong?",
			wantModel: "deepinfra",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			primary := refusalServer(t)
			fallback := model.NewOAIServer([]model.OAIReply{{Content: "Britain [1] and India [2]."}})
			defer fallback.Close()

			cfg := config.ModelsConfig{
				ChatChain: []config.ChainEntry{
					{Provider: "deepseek", Model: "deepseek-flash"},
					{Provider: "deepinfra", Model: "meta-llama/Llama-3.3-70B-Instruct"},
				},
				Providers: map[string]config.ProviderConfig{
					"deepseek":  {Kind: "deepseek", BaseURL: primary.URL},
					"deepinfra": {Kind: "openai_compatible", BaseURL: fallback.URL()},
				},
			}
			chain, err := model.NewChainFromConfig(context.Background(), cfg,
				map[string]string{"deepseek": "primary-key", "deepinfra": "fallback-key"},
				&model.RefusalDetector{}, &model.MemRecorder{})
			if err != nil {
				t.Fatalf("build chain: %v", err)
			}

			resp, err := chain.Generate(context.Background(), model.GenerateRequest{
				Messages:   []model.Message{{Role: "user", Content: tc.question}},
				Role:       model.RoleChat,
				AllowShort: true,
			})
			if err != nil {
				t.Fatalf("no answer: %v", err)
			}

			if resp.Provider != tc.wantModel {
				t.Fatalf("provider = %q, want %q: the reader got the wrong model's answer",
					resp.Provider, tc.wantModel)
			}
			wantFallback := tc.wantModel == "deepinfra"
			if resp.ProviderFallback != wantFallback {
				t.Fatalf("ProviderFallback = %v, want %v, so the report cannot say where it came from",
					resp.ProviderFallback, wantFallback)
			}
			if !strings.Contains(resp.Text, "[1]") {
				t.Fatalf("the answer lost its citation markers: %q", resp.Text)
			}
		})
	}
}

func TestTheFallbackIsSkippedWhenItsKeyIsAbsent(t *testing.T) {
	primary := refusalServer(t)

	cfg := config.ModelsConfig{
		ChatChain: []config.ChainEntry{
			{Provider: "deepseek", Model: "deepseek-flash"},
			{Provider: "deepinfra", Model: "meta-llama/Llama-3.3-70B-Instruct"},
		},
		Providers: map[string]config.ProviderConfig{
			"deepseek": {Kind: "deepseek", BaseURL: primary.URL},
			"deepinfra": {
				Kind:    "openai_compatible",
				BaseURL: "http://127.0.0.1:1/v1/openai",
			},
		},
	}
	chain, err := model.NewChainFromConfig(context.Background(), cfg,
		map[string]string{"deepseek": "primary-key"}, &model.RefusalDetector{}, &model.MemRecorder{})
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if len(chain.Chat) != 1 {
		t.Fatalf("hops = %d, want the fallback skipped with no key", len(chain.Chat))
	}

	resp, err := chain.Generate(context.Background(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "Which countries?"}}, Role: model.RoleChat,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "deepseek" {
		t.Fatalf("provider = %q", resp.Provider)
	}
}
