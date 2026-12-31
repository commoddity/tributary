package config

import (
	"encoding/base64"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/rerank"
)

func testEncryptionKey() string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 11)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func TestLoad(t *testing.T) {
	defaults := Config{
		HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo,
		MaxDocumentBytes: 10000000, AcceptWrites: true, AcceptMCP: true,
		MaxDocuments: 100, MaxRequestBytes: 25000000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedEndpointLabel: "local", EmbedBatchSize: 32, EmbedConcurrency: 4, EmbedRequestTimeout: 30 * time.Second, EmbedMaxRetries: 3, EmbedMaxInputTokens: 3072,
		EmbedDimensions:       1024,
		EmbedQueryInstruction: "Given a research question, retrieve passages that answer it",
		SearchBM25Limit:       100, SearchVectorLimit: 100, SearchRRFK: 60, SearchRerankCandidates: 40,
		SearchKeep: 12, SearchMaxPerDocument: 3, SearchMaxPerSource: 4, SearchMaxQueryBytes: 2000,
		ChatContextBudgetTokens: 16000, ChatMinPassages: 3,
		ResearchJobBudgetUSD: 0.25, ResearchLeaseTTL: 30 * time.Second,
		ResearchGapRoundCap: 0, ResearchRewriteRoundCap: 1,
		ResearchWriterThinking: "on", ResearchReviewerThinking: "on",
		ReadingTranscriptPad: 120 * time.Second,
		DisplayFullText:      policy.QuotesOnly, DisplayQuoteWords: policy.DefaultQuoteWords,
		RerankProvider: rerank.ProviderNone, RerankModel: rerank.DefaultModel, RerankBaseURL: rerank.DefaultBaseURL,
		RerankTimeout: rerank.DefaultTimeout, RerankMaxDocTokens: rerank.DefaultMaxDocTokens, RerankMaxQueryTokens: rerank.DefaultMaxQueryTokens,
		IdentityJWKSCacheTTL: 10 * time.Minute, IdentityLeeway: 30 * time.Second,
		UsageDailyQuick: 20, UsageDailyResearch: 1, UsageMonthlyCapUSD: 20, UsageEstimateOutputTokens: 800,
		MCPName: "tributary", MCPInstructions: "Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage.",
		Models:       ModelsConfig{Providers: map[string]ProviderConfig{}, Limits: map[string]LimitConfig{}},
		ModelAPIKeys: map[string]string{},
	}
	with := func(f func(*Config)) Config {
		c := defaults
		f(&c)
		return c
	}
	chunking := func(maxTokens int, window time.Duration) Config {
		return with(func(c *Config) { c.MaxTokens, c.TranscriptWindow = maxTokens, window })
	}
	tests := []struct {
		name    string
		yaml    string
		path    string
		environ []string
		want    Config
		errHas  []string
		errNot  string
	}{
		{name: "empty file", yaml: "", want: defaults},
		{name: "comments only", yaml: "# nothing here\n# still nothing\n", want: defaults},
		{name: "template file", path: "../../tributary.template.yaml", want: with(func(c *Config) {
			c.EmbedBaseURL = "https://api.deepinfra.com/v1/openai"
			c.EmbedModel = "Qwen/Qwen3-Embedding-8B"
			c.EmbedEndpointLabel = "deepinfra-qwen3-8b"
			c.EmbedRequestTimeout = 120 * time.Second
			c.DisplayFullText = policy.All
			c.SearchKeep = 20
			c.SearchMaxPerDocument = 8
			c.ChatContextBudgetTokens = 200_000
			c.Models = ModelsConfig{
				ChatChain: []ChainEntry{
					{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
					{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
				},
				UtilityChain: []ChainEntry{
					{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored"},
					{Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored"},
				},
				JudgeChain: []ChainEntry{
					{Provider: "openuncensored", Model: "deepseek-v4.1-flash-1214-uncensored"},
				},
				Providers: map[string]ProviderConfig{
					"deepseek":       {Kind: "deepseek", SubjectKeys: true},
					"openuncensored": {Kind: "openuncensored", BaseURL: "https://api.openuncensored.com/v1", Routing: "cheapest"},
				},
				Limits: map[string]LimitConfig{
					"deepseek":       {Concurrency: 4, RequestsPerMinute: 60},
					"openuncensored": {Concurrency: 2, RequestsPerMinute: 30},
				},
				Prices: []PriceRow{
					{
						Provider: "openuncensored", Model: "deepseek-v4.1-flash-1214-uncensored",
						InputPerMtok: 0.33, OutputPerMtok: 1.32, ReasoningPerMtok: 1.32,
						CachedInputPerMtok: 0.015,
					},
					{
						Provider: "openuncensored", Model: "glm-5.3-flash-uncensored",
						InputPerMtok: 0.11, OutputPerMtok: 0.45, ReasoningPerMtok: 0.45,
						CachedInputPerMtok: 0.045,
					},
					{
						Provider: "openuncensored", Model: "deepseek-v4.1-flash-uncensored",
						InputPerMtok: 0.12, OutputPerMtok: 0.45, ReasoningPerMtok: 0.45,
						CachedInputPerMtok: 0.03,
					},
					{
						Provider: "deepseek", Model: "deepseek-flash",
						InputPerMtok: 0.30, OutputPerMtok: 1.20, ReasoningPerMtok: 1.20,
						CachedInputPerMtok: 0.006,
						OffPeak: &PriceRates{
							InputPerMtok: 0.15, OutputPerMtok: 0.60, ReasoningPerMtok: 0.60,
							CachedInputPerMtok: 0.003,
						},
					},
				},
				PriceWindows: []PriceWindow{
					{Name: "peak", StartHour: 1, EndHour: 4, Weekdays: []int{1, 2, 3, 4, 5}},
					{Name: "peak", StartHour: 6, EndHour: 10, Weekdays: []int{1, 2, 3, 4, 5}},
				},
			}
		})},
		{
			name: "log level from file",
			yaml: "log:\n  level: debug\n",
			want: with(func(c *Config) { c.LogLevel = slog.LevelDebug }),
		},
		{
			name: "shutdown timeout from file",
			yaml: "http:\n  shutdown_timeout: 3s\n",
			want: with(func(c *Config) { c.ShutdownTimeout = 3 * time.Second }),
		},
		{
			name:    "a non-secret environment variable is refused",
			yaml:    "http:\n  listen: 127.0.0.1:8080\n",
			environ: []string{"TRIBUTARY_HTTP__LISTEN=127.0.0.1:9090"},
			errHas:  []string{"config: TRIBUTARY_HTTP__LISTEN is not a secret", "set http.listen in the config file"},
		},
		{name: "unknown serve web ui", yaml: "http:\n  serve_web_ui: true\n", errHas: []string{`config: unknown key "http.serve_web_ui"`, "tributary.yaml)"}},
		{
			name: "document byte limit from file",
			yaml: "ingest:\n  max_document_bytes: 2000000\n",
			want: with(func(c *Config) { c.MaxDocumentBytes = 2000000 }),
		},
		{
			name: "document byte limit from a second file",
			yaml: "ingest:\n  max_document_bytes: 3000000\n",
			want: with(func(c *Config) { c.MaxDocumentBytes = 3000000 }),
		},
		{name: "zero document byte limit", yaml: "ingest:\n  max_document_bytes: 0\n", errHas: []string{"ingest.max_document_bytes"}},
		{name: "negative document byte limit", yaml: "ingest:\n  max_document_bytes: -1\n", errHas: []string{"ingest.max_document_bytes"}},
		{name: "document byte limit above ceiling", yaml: "ingest:\n  max_document_bytes: 50000001\n", errHas: []string{"ingest.max_document_bytes"}},
		{
			name:   "non-integer document byte limit",
			yaml:   "ingest:\n  max_document_bytes: canary-bytes\n",
			errHas: []string{"config: invalid ingest.max_document_bytes"},
			errNot: "canary-bytes",
		},
		{
			name: "batch document limit from file",
			yaml: "ingest:\n  max_documents: 50\n",
			want: with(func(c *Config) { c.MaxDocuments = 50 }),
		},
		{
			name: "batch request bytes from file",
			yaml: "ingest:\n  max_request_bytes: 5000000\n",
			want: with(func(c *Config) { c.MaxRequestBytes = 5000000 }),
		},
		{
			name: "max documents from file",
			yaml: "ingest:\n  max_documents: 200\n",
			want: with(func(c *Config) { c.MaxDocuments = 200 }),
		},
		{
			name: "max request bytes from file",
			yaml: "ingest:\n  max_request_bytes: 30000000\n",
			want: with(func(c *Config) { c.MaxRequestBytes = 30000000 }),
		},
		{name: "zero max documents", yaml: "ingest:\n  max_documents: 0\n", errHas: []string{"ingest.max_documents"}},
		{name: "max documents above ceiling", yaml: "ingest:\n  max_documents: 1001\n", errHas: []string{"ingest.max_documents"}},
		{name: "zero max request bytes", yaml: "ingest:\n  max_request_bytes: 0\n", errHas: []string{"ingest.max_request_bytes"}},
		{name: "max request bytes above ceiling", yaml: "ingest:\n  max_request_bytes: 100000001\n", errHas: []string{"ingest.max_request_bytes"}},
		{
			name:   "non-integer max documents",
			yaml:   "ingest:\n  max_documents: canary-docs\n",
			errHas: []string{"config: invalid ingest.max_documents"},
			errNot: "canary-docs",
		},
		{
			name:   "non-integer max request bytes",
			yaml:   "ingest:\n  max_request_bytes: canary-req\n",
			errHas: []string{"config: invalid ingest.max_request_bytes"},
			errNot: "canary-req",
		},
		{name: "chunking from file", yaml: "chunk:\n  max_tokens: 350\n  transcript_window: 75s\n", want: chunking(350, 75*time.Second)},
		{name: "chunk max tokens 300", yaml: "chunk:\n  max_tokens: 300\n", want: chunking(300, 90*time.Second)},
		{name: "chunk max tokens 500", yaml: "chunk:\n  max_tokens: 500\n", want: chunking(500, 90*time.Second)},
		{name: "transcript window 60s", yaml: "chunk:\n  transcript_window: 60s\n", want: chunking(400, 60*time.Second)},
		{name: "transcript window 120s", yaml: "chunk:\n  transcript_window: 120s\n", want: chunking(400, 120*time.Second)},
		{name: "transcript window 1m30s", yaml: "chunk:\n  transcript_window: 1m30s\n", want: chunking(400, 90*time.Second)},
		{name: "transcript window 2m", yaml: "chunk:\n  transcript_window: 2m\n", want: chunking(400, 120*time.Second)},
		{
			name: "chunking from file",
			yaml: "chunk:\n  max_tokens: 450\n  transcript_window: 100s\n",
			want: chunking(450, 100*time.Second),
		},
		{name: "chunk max tokens 299", yaml: "chunk:\n  max_tokens: 299\n", errHas: []string{"chunk.max_tokens"}},
		{name: "chunk max tokens 501", yaml: "chunk:\n  max_tokens: 501\n", errHas: []string{"chunk.max_tokens"}},
		{name: "chunk max tokens 0", yaml: "chunk:\n  max_tokens: 0\n", errHas: []string{"chunk.max_tokens"}},
		{name: "chunk max tokens -1", yaml: "chunk:\n  max_tokens: -1\n", errHas: []string{"chunk.max_tokens"}},
		{
			name:   "non-integer chunk max tokens",
			yaml:   "chunk:\n  max_tokens: canary-tokens\n",
			errHas: []string{"config: invalid chunk.max_tokens"},
			errNot: "canary-tokens",
		},
		{name: "transcript window 59s", yaml: "chunk:\n  transcript_window: 59s\n", errHas: []string{"chunk.transcript_window"}},
		{name: "transcript window 121s", yaml: "chunk:\n  transcript_window: 121s\n", errHas: []string{"chunk.transcript_window"}},
		{name: "transcript window 0s", yaml: "chunk:\n  transcript_window: 0s\n", errHas: []string{"chunk.transcript_window"}},
		{
			name:   "unparsable transcript window",
			yaml:   "chunk:\n  transcript_window: canary-window\n",
			errHas: []string{"config: invalid chunk.transcript_window"},
			errNot: "canary-window",
		},
		{name: "reading pad 601s", yaml: "reading:\n  transcript_pad: 601s\n", errHas: []string{"config: invalid reading.transcript_pad"}, errNot: "601"},
		{name: "reading pad 0s", yaml: "reading:\n  transcript_pad: 0s\n", want: with(func(c *Config) { c.ReadingTranscriptPad = 0 })},
		{
			name: "chat budget",
			yaml: "chat:\n  context_budget_tokens: 32000\n  min_passages: 4\n",
			want: with(func(c *Config) { c.ChatContextBudgetTokens = 32000; c.ChatMinPassages = 4 }),
		},
		{name: "chat budget below the floor", yaml: "chat:\n  context_budget_tokens: 1000\n", errHas: []string{"config: invalid chat.context_budget_tokens"}, errNot: "1000"},
		{name: "chat min passages zero", yaml: "chat:\n  min_passages: 0\n", errHas: []string{"config: invalid chat.min_passages"}},
		{name: "unknown chat key", yaml: "chat:\n  nope: 1\n", errHas: []string{"config: unknown key \"chat.nope\""}},
		{
			name: "deny hosts",
			yaml: "links:\n  deny_hosts: \"Example.COM, files.example\"\n",
			want: with(func(c *Config) { c.LinksDenyHosts = []string{"example.com", "files.example"} }),
		},
		{name: "deny hosts sequence", yaml: "links:\n  deny_hosts:\n    - example.com\n", errHas: []string{"config: invalid links.deny_hosts"}},
		{name: "unknown links key", yaml: "links:\n  nope: 1\n", errHas: []string{"config: unknown key \"links.nope\""}},
		{
			name: "method dirs",
			yaml: "research:\n  method_dirs: \" /tmp/methods-a, /tmp/methods-b \"\n",
			want: with(func(c *Config) { c.ResearchMethodDirs = []string{"/tmp/methods-a", "/tmp/methods-b"} }),
		},
		{
			name: "method dirs from file",
			yaml: "research:\n  method_dirs: /tmp/methods-a,/tmp/methods-b\n",
			want: with(func(c *Config) { c.ResearchMethodDirs = []string{"/tmp/methods-a", "/tmp/methods-b"} }),
		},
		{name: "method dirs sequence", yaml: "research:\n  method_dirs:\n    - /tmp/methods-a\n", errHas: []string{"config: invalid research.method_dirs"}},
		{name: "unknown research key", yaml: "research:\n  nope: 1\n", errHas: []string{"config: unknown key \"research.nope\""}},
		{
			name: "research budget and lease",
			yaml: "research:\n  job_budget_usd: 0.5\n  lease_ttl: 45s\n",
			want: with(func(c *Config) { c.ResearchJobBudgetUSD = 0.5; c.ResearchLeaseTTL = 45 * time.Second }),
		},
		{
			name: "research review caps",
			yaml: "research:\n  gap_round_cap: 1\n  rewrite_round_cap: 0\n",
			want: with(func(c *Config) { c.ResearchGapRoundCap = 1; c.ResearchRewriteRoundCap = 0 }),
		},
		{name: "research gap cap negative", yaml: "research:\n  gap_round_cap: -1\n", errHas: []string{"config: invalid research.gap_round_cap"}},
		{name: "research rewrite cap too high", yaml: "research:\n  rewrite_round_cap: 9\n", errHas: []string{"config: invalid research.rewrite_round_cap"}},
		{name: "research budget too small", yaml: "research:\n  job_budget_usd: 0.01\n", errHas: []string{"config: invalid research.job_budget_usd"}, errNot: "0.01"},
		{name: "research lease too long", yaml: "research:\n  lease_ttl: 121s\n", errHas: []string{"config: invalid research.lease_ttl"}},
		{
			name: "research thinking toggles",
			yaml: "research:\n  writer_thinking: off\n  reviewer_thinking: on\n",
			want: with(func(c *Config) { c.ResearchWriterThinking = "off"; c.ResearchReviewerThinking = "on" }),
		},
		{name: "research writer thinking invalid", yaml: "research:\n  writer_thinking: maybe\n", errHas: []string{"config: invalid research.writer_thinking"}},
		{name: "research reviewer thinking invalid", yaml: "research:\n  reviewer_thinking: maybe\n", errHas: []string{"config: invalid research.reviewer_thinking"}},
		{
			name: "display mode from file",
			yaml: "display:\n  full_text: all\n",
			want: with(func(c *Config) { c.DisplayFullText = policy.All }),
		},
		{
			name: "display mode from file",
			yaml: "display:\n  full_text: no_external_original\n",
			want: with(func(c *Config) { c.DisplayFullText = policy.NoExternalOriginal }),
		},
		{
			name: "quote words from file",
			yaml: "display:\n  quote_words: 40\n",
			want: with(func(c *Config) { c.DisplayQuoteWords = 40 }),
		},
		{
			name: "quote words from file",
			yaml: "display:\n  quote_words: 40\n",
			want: with(func(c *Config) { c.DisplayQuoteWords = 40 }),
		},
		{name: "bad display mode", yaml: "display:\n  full_text: everything\n", errHas: []string{"display.full_text"}, errNot: "everything"},
		{name: "quote words zero", yaml: "display:\n  quote_words: 0\n", errHas: []string{"display.quote_words"}},
		{name: "quote words 201", yaml: "display:\n  quote_words: 201\n", errHas: []string{"display.quote_words"}},
		{name: "quote words sixty", yaml: "display:\n  quote_words: sixty\n", errHas: []string{"config: invalid display.quote_words"}, errNot: "sixty"},
		{name: "unknown display key", yaml: "display:\n  other: 1\n", errHas: []string{"display.other"}},
		{name: "quote words sequence", yaml: "display:\n  quote_words:\n    - 40\n", errHas: []string{"display.quote_words"}},
		{name: "unknown search key", yaml: "search:\n  nope: 1\n", errHas: []string{"search.nope"}},
		{name: "search keep 9", yaml: "search:\n  keep: 9\n", errHas: []string{"config: invalid search.keep"}},
		{name: "search rerank candidates 19", yaml: "search:\n  rerank_candidates: 19\n", errHas: []string{"config: invalid search.rerank_candidates"}},
		{name: "search rerank candidates 20", yaml: "search:\n  rerank_candidates: 20\n", want: with(func(c *Config) { c.SearchRerankCandidates = 20 })},
		{
			name: "search keep from file",
			yaml: "search:\n  keep: 15\n",
			want: with(func(c *Config) { c.SearchKeep = 15 }),
		},
		{
			name: "identity from file",
			yaml: "identity:\n  issuer: https://auth.example.test/\n  audience: https://api.example.test\n",
			want: with(func(c *Config) {
				c.IdentityIssuer, c.IdentityAudience = "https://auth.example.test/", "https://api.example.test"
			}),
		},
		{
			name: "identity from file",
			yaml: "identity:\n  issuer: https://auth.example.test/\n  audience: https://api.example.test\n",
			want: with(func(c *Config) {
				c.IdentityIssuer, c.IdentityAudience = "https://auth.example.test/", "https://api.example.test"
			}),
		},
		{
			name: "identity cache ttl from file",
			yaml: "identity:\n  jwks_cache_ttl: 2m\n",
			want: with(func(c *Config) { c.IdentityJWKSCacheTTL = 2 * time.Minute }),
		},
		{
			name: "identity leeway from file",
			yaml: "identity:\n  leeway: 45s\n",
			want: with(func(c *Config) { c.IdentityLeeway = 45 * time.Second }),
		},
		{
			name: "identity ca file from file",
			yaml: "identity:\n  ca_file: /etc/tributary/ca.pem\n",
			want: with(func(c *Config) { c.IdentityCAFile = "/etc/tributary/ca.pem" }),
		},
		{name: "identity issuer must be https", yaml: "identity:\n  issuer: http://auth.example.test/\n", errHas: []string{"config: invalid identity.issuer"}},
		{name: "identity issuer must have no userinfo", yaml: "identity:\n  issuer: https://user@auth.example.test/\n", errHas: []string{"config: invalid identity.issuer"}},
		{name: "identity issuer must have no query", yaml: "identity:\n  issuer: https://auth.example.test/?a=b\n", errHas: []string{"config: invalid identity.issuer"}},
		{name: "identity issuer must be a url", yaml: "identity:\n  issuer: not a url\n", errHas: []string{"config: invalid identity.issuer"}},
		{
			name:   "identity issuer error never echoes the value",
			yaml:   "identity:\n  issuer: http://canary-issuer.test/\n",
			errHas: []string{"config: invalid identity.issuer"},
			errNot: "canary-issuer",
		},
		{name: "identity audience without issuer", yaml: "identity:\n  audience: https://api.example.test\n", errHas: []string{"config: invalid identity.issuer"}},
		{
			name:   "identity issuer without audience",
			yaml:   "identity:\n  issuer: https://auth.example.test/\n",
			errHas: []string{"config: invalid identity.audience"},
		},
		{name: "identity cache ttl too small", yaml: "identity:\n  jwks_cache_ttl: 30s\n", errHas: []string{"config: invalid identity.jwks_cache_ttl"}},
		{name: "identity cache ttl too large", yaml: "identity:\n  jwks_cache_ttl: 25h\n", errHas: []string{"config: invalid identity.jwks_cache_ttl"}},
		{name: "identity leeway negative", yaml: "identity:\n  leeway: -1s\n", errHas: []string{"config: invalid identity.leeway"}},
		{name: "identity leeway too large", yaml: "identity:\n  leeway: 6m\n", errHas: []string{"config: invalid identity.leeway"}},
		{
			name:    "push token from env",
			environ: []string{"TRIBUTARY_AUTH__PUSH_TOKEN=canary-push"},
			want:    with(func(c *Config) { c.PushToken = "canary-push" }),
		},
		{
			name:    "export token from env",
			environ: []string{"TRIBUTARY_AUTH__EXPORT_TOKEN=canary-export"},
			want:    with(func(c *Config) { c.ExportToken = "canary-export" }),
		},
		{
			name:    "client secret from env",
			environ: []string{"TRIBUTARY_AUTH__CLIENT_SECRET=canary-client"},
			want:    with(func(c *Config) { c.AuthClientSecret = "canary-client" }),
		},
		{
			name: "ingest client id from file",
			yaml: "identity:\n  issuer: https://auth.example.test/\n  audience: https://api.example.test\n  ingest_client_id: tributary-ingest\n",
			want: with(func(c *Config) {
				c.IdentityIssuer, c.IdentityAudience = "https://auth.example.test/", "https://api.example.test"
				c.IngestClientID = "tributary-ingest"
			}),
		},
		{
			name:    "eval client id from file and secret from env",
			yaml:    "identity:\n  issuer: https://auth.example.test/\n  audience: https://api.example.test\n  eval_client_id: tributary-eval\n",
			environ: []string{"TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET=canary-eval"},
			want: with(func(c *Config) {
				c.IdentityIssuer, c.IdentityAudience = "https://auth.example.test/", "https://api.example.test"
				c.EvalClientID, c.EvalClientSecret = "tributary-eval", "canary-eval"
			}),
		},
		{
			name:    "dev token is refused",
			environ: []string{"TRIBUTARY_AUTH__DEV_TOKEN=x"},
			errHas:  []string{"config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience"},
		},
		{
			name: "usage from file",
			yaml: "usage:\n  daily_quick: 30\n  daily_research: 2\n  monthly_cap_usd: 15.5\n  estimate_output_tokens: 1200\n",
			want: with(func(c *Config) {
				c.UsageDailyQuick, c.UsageDailyResearch = 30, 2
				c.UsageMonthlyCapUSD, c.UsageEstimateOutputTokens = 15.5, 1200
			}),
		},
		{
			name: "usage daily quick from file",
			yaml: "usage:\n  daily_quick: 5\n",
			want: with(func(c *Config) { c.UsageDailyQuick = 5 }),
		},
		{
			name: "usage daily quick may be zero",
			yaml: "usage:\n  daily_quick: 0\n",
			want: with(func(c *Config) { c.UsageDailyQuick = 0 }),
		},
		{name: "usage negative daily quick", yaml: "usage:\n  daily_quick: -1\n", errHas: []string{"config: invalid usage.daily_quick"}},
		{name: "usage negative daily research", yaml: "usage:\n  daily_research: -1\n", errHas: []string{"config: invalid usage.daily_research"}},
		{name: "usage negative cap", yaml: "usage:\n  monthly_cap_usd: -1\n", errHas: []string{"config: invalid usage.monthly_cap_usd"}},
		{name: "usage zero output tokens", yaml: "usage:\n  estimate_output_tokens: 0\n", errHas: []string{"config: invalid usage.estimate_output_tokens"}},
		{name: "usage output tokens above ceiling", yaml: "usage:\n  estimate_output_tokens: 100000\n", errHas: []string{"config: invalid usage.estimate_output_tokens"}},
		{
			name: "web_auth from file",
			yaml: "web_auth:\n  issuer: https://auth.example.test/\n  client_id: web\n  audience: https://api.example.test\n  redirect_uri: http://127.0.0.1:5173/v1/auth/callback\n  logout_redirect_uri: http://127.0.0.1:5173/\n",
			want: with(func(c *Config) {
				c.WebAuth = WebAuthConfig{
					Issuer: "https://auth.example.test/", ClientID: "web",
					Audience:          "https://api.example.test",
					RedirectURI:       "http://127.0.0.1:5173/v1/auth/callback",
					LogoutRedirectURI: "http://127.0.0.1:5173/",
				}
			}),
		},
		{
			name:    "web_auth client secret from env",
			environ: []string{"TRIBUTARY_WEB_AUTH__CLIENT_SECRET=s3cret"},
			want:    with(func(c *Config) { c.WebAuth.ClientSecret = "s3cret" }),
		},
		{
			name:   "web_auth client secret refused in yaml",
			yaml:   "web_auth:\n  issuer: https://auth.example.test/\n  client_id: web\n  client_secret: leaked\n",
			errHas: []string{`config: secret key "web_auth.client_secret" is not allowed in YAML`},
		},
		{
			name: "web_auth client id from file",
			yaml: "web_auth:\n  client_id: spa-file\n",
			want: with(func(c *Config) { c.WebAuth.ClientID = "spa-file" }),
		},
		{name: "web_auth issuer must be https", yaml: "web_auth:\n  issuer: http://auth.example.test/\n", errHas: []string{"config: invalid web_auth.issuer"}},
		{name: "web_auth client id is required", yaml: "web_auth:\n  issuer: https://auth.example.test/\n", errHas: []string{"config: invalid web_auth.client_id"}},
		{name: "web_auth redirect must be an absolute url", yaml: "web_auth:\n  redirect_uri: nowhere\n", errHas: []string{"config: invalid web_auth.redirect_uri"}},
		{name: "web_auth rejects a secret key", yaml: "web_auth:\n  client_secret: canary-secret\n", errHas: []string{"web_auth.client_secret"}, errNot: "canary-secret"},
		{name: "unknown top-level key", yaml: "nope: canary-yaml\n", errHas: []string{"nope", "unknown key"}, errNot: "canary-yaml"},
		{name: "unknown nested key", yaml: "http:\n  nope: canary-yaml\n", errHas: []string{"http.nope"}, errNot: "canary-yaml"},
		{name: "duplicate key", yaml: "http:\n  listen: 127.0.0.1:8080\n  listen: canary-dup\n", errHas: []string{"listen"}, errNot: "canary-dup"},
		{name: "unknown env var", environ: []string{"TRIBUTARY_NOPE=canary-env"}, errHas: []string{"TRIBUTARY_NOPE"}, errNot: "canary-env"},
		{name: "config path env is allowed", yaml: "log:\n  level: info\n", environ: []string{"TRIBUTARY_CONFIG=/tmp/unused"}, want: defaults},
		{
			name:    "secrets from env",
			environ: []string{"TRIBUTARY_DB__URL=postgres://db.example/app"},
			want:    with(func(c *Config) { c.DatabaseURL = "postgres://db.example/app" }),
		},
		{
			name: "embed endpoint from file",
			yaml: "embed:\n  base_url: http://127.0.0.1:11434/v1/\n  model: qwen3-embedding:0.6b-fp16\n  endpoint_label: ollama-fp16\n",
			want: with(func(c *Config) {
				c.EmbedBaseURL, c.EmbedModel, c.EmbedEndpointLabel = "http://127.0.0.1:11434/v1", "qwen3-embedding:0.6b-fp16", "ollama-fp16"
			}),
		},
		{
			name: "embed dimensions from file",
			yaml: "embed:\n  base_url: http://127.0.0.1:11434/v1/\n  model: qwen3-embedding:4b\n  dimensions: 1024\n",
			want: with(func(c *Config) {
				c.EmbedBaseURL, c.EmbedModel, c.EmbedDimensions = "http://127.0.0.1:11434/v1", "qwen3-embedding:4b", 1024
			}),
		},
		{
			name: "embed limits from file",
			yaml: "embed:\n  batch_size: 128\n  concurrency: 8\n  request_timeout: 2m\n  max_retries: 0\n  max_input_tokens: 30000\n  query_instruction: Find it\n",
			want: with(func(c *Config) {
				c.EmbedBatchSize, c.EmbedConcurrency, c.EmbedRequestTimeout, c.EmbedMaxRetries, c.EmbedMaxInputTokens, c.EmbedQueryInstruction = 128, 8, 2*time.Minute, 0, 30000, "Find it"
			}),
		},
		{name: "embed batch size 1", yaml: "embed:\n  batch_size: 1\n", want: with(func(c *Config) { c.EmbedBatchSize = 1 })},
		{
			name: "embed from file",
			yaml: "embed:\n  base_url: https://api.deepinfra.com/v1/openai\n  model: Qwen/Qwen3-Embedding-0.6B\n  concurrency: 2\n",
			want: with(func(c *Config) {
				c.EmbedBaseURL, c.EmbedModel, c.EmbedConcurrency = "https://api.deepinfra.com/v1/openai", "Qwen/Qwen3-Embedding-0.6B", 2
			}),
		},
		{
			name:    "embed keys from env",
			environ: []string{"TRIBUTARY_EMBED__API_KEY=process-key", "TRIBUTARY_EMBED__LOCAL_API_KEY=local-key", "TRIBUTARY_EMBED__BULK_API_KEY=bulk-key"},
			want: with(func(c *Config) {
				c.EmbedAPIKey, c.EmbedLocalAPIKey, c.EmbedBulkAPIKey = "process-key", "local-key", "bulk-key"
			}),
		},
		{name: "embed model without url", yaml: "embed:\n  model: m\n", errHas: []string{"embed.base_url"}},
		{name: "embed url without model", yaml: "embed:\n  base_url: http://127.0.0.1:11434/v1\n", errHas: []string{"embed.model"}},
		{name: "embed bad url", yaml: "embed:\n  base_url: ftp://canary-host/v1\n  model: m\n", errHas: []string{"embed.base_url"}, errNot: "canary-host"},
		{name: "embed url ends in embeddings", yaml: "embed:\n  base_url: http://127.0.0.1:11434/v1/embeddings\n  model: m\n", errHas: []string{"embed.base_url"}},
		{name: "embed batch size 0", yaml: "embed:\n  batch_size: 0\n", errHas: []string{"embed.batch_size"}},
		{name: "embed batch size 129", yaml: "embed:\n  batch_size: 129\n", errHas: []string{"embed.batch_size"}},
		{name: "embed concurrency 0", yaml: "embed:\n  concurrency: 0\n", errHas: []string{"embed.concurrency"}},
		{name: "embed concurrency 9", yaml: "embed:\n  concurrency: 9\n", errHas: []string{"embed.concurrency"}},
		{name: "embed timeout 0s", yaml: "embed:\n  request_timeout: 0s\n", errHas: []string{"embed.request_timeout"}},
		{name: "embed timeout 3m", yaml: "embed:\n  request_timeout: 3m\n", errHas: []string{"embed.request_timeout"}},
		{name: "embed retries -1", yaml: "embed:\n  max_retries: -1\n", errHas: []string{"embed.max_retries"}},
		{name: "embed retries 9", yaml: "embed:\n  max_retries: 9\n", errHas: []string{"embed.max_retries"}},
		{name: "embed max tokens 255", yaml: "embed:\n  max_input_tokens: 255\n", errHas: []string{"embed.max_input_tokens"}},
		{name: "embed max tokens 30001", yaml: "embed:\n  max_input_tokens: 30001\n", errHas: []string{"embed.max_input_tokens"}},
		{name: "embed instruction with newline", yaml: "embed:\n  query_instruction: \"one\\ntwo\"\n", errHas: []string{"embed.query_instruction"}},
		{name: "embed empty instruction", yaml: "embed:\n  query_instruction: \"\"\n", errHas: []string{"embed.query_instruction"}},
		{name: "embed label with space", yaml: "embed:\n  endpoint_label: canary label\n", errHas: []string{"embed.endpoint_label"}, errNot: "canary label"},
		{
			name:    "embed invalid key does not leak api key",
			yaml:    "embed:\n  batch_size: 0\n",
			environ: []string{"TRIBUTARY_EMBED__API_KEY=canary-api-key"},
			errHas:  []string{"config: invalid embed.batch_size"},
			errNot:  "canary-api-key",
		},
		{
			name:   "embed api key in yaml",
			yaml:   "embed:\n  api_key: canary-yaml-secret\n",
			errHas: []string{`config: secret key "embed.api_key" is not allowed in YAML`},
			errNot: "canary-yaml-secret",
		},
		{name: "unknown embed env", environ: []string{"TRIBUTARY_EMBED__NOPE=canary-env"}, errHas: []string{"TRIBUTARY_EMBED__NOPE"}, errNot: "canary-env"},
		{name: "embed model by env is refused", environ: []string{"TRIBUTARY_EMBED__MODEL=canary"}, errHas: []string{"is not a secret", "set embed.model"}},
		{name: "db secret in yaml", yaml: "db:\n  url: canary-yaml-secret\n", errHas: []string{"secret key", "db"}, errNot: "canary-yaml-secret"},
		{name: "auth secret in yaml", yaml: "auth:\n  dev_token: canary-yaml-secret\n", errHas: []string{"secret key", "auth"}, errNot: "canary-yaml-secret"},
		{
			name:    "key encryption secret from env",
			environ: []string{"TRIBUTARY_KEYS__ENCRYPTION_KEY=" + testEncryptionKey()},
			want:    with(func(c *Config) { c.KeysEncryptionKey = testEncryptionKey() }),
		},
		{name: "keys yaml key refused", yaml: "keys:\n  encryption_key: canary-keys-secret\n", errHas: []string{"unknown key", "keys"}, errNot: "canary-keys-secret"},
		{name: "keys non-secret env refused", environ: []string{"TRIBUTARY_KEYS__PLAIN=canary-plain"}, errHas: []string{"TRIBUTARY_KEYS__PLAIN is not a secret"}, errNot: "canary-plain"},
		{
			name:    "rerank provider from file",
			yaml:    "rerank:\n  provider: voyage\n",
			environ: []string{"TRIBUTARY_RERANK__API_KEY=process-key"},
			want:    with(func(c *Config) { c.RerankProvider = rerank.ProviderVoyage; c.RerankAPIKey = "process-key" }),
		},
		{
			name: "rerank model from file",
			yaml: "rerank:\n  model: rerank-3\n",
			want: with(func(c *Config) { c.RerankModel = "rerank-3" }),
		},
		{name: "bad rerank provider", yaml: "rerank:\n  provider: cohere\n", errHas: []string{"rerank.provider"}, errNot: "cohere"},
		{name: "voyage requires key", yaml: "rerank:\n  provider: voyage\n", errHas: []string{"missing rerank.api_key"}},
		{name: "deepinfra requires key", yaml: "rerank:\n  provider: deepinfra\n", errHas: []string{"missing rerank.api_key"}},
		{name: "rerank key in yaml", yaml: "rerank:\n  api_key: secret-key\n", errHas: []string{"rerank.api_key"}, errNot: "secret-key"},
		{name: "rerank timeout over the ceiling", yaml: "rerank:\n  timeout: 31s\n", errHas: []string{"rerank.timeout"}, errNot: "31s"},
		{name: "rerank timeout above the default", yaml: "rerank:\n  timeout: 10s\n", want: with(func(c *Config) { c.RerankTimeout = 10 * time.Second })},
		{name: "zero rerank timeout", yaml: "rerank:\n  timeout: 0s\n", errHas: []string{"rerank.timeout"}, errNot: "4s"},
		{name: "bad base url", yaml: "rerank:\n  base_url: https://example.com/v1/rerank\n", errHas: []string{"rerank.base_url"}, errNot: "example.com"},
		{name: "bad doc tokens", yaml: "rerank:\n  max_doc_tokens: 0\n", errHas: []string{"rerank.max_doc_tokens"}},
		{name: "unknown rerank key", yaml: "rerank:\n  other: 1\n", errHas: []string{"rerank.other"}},
		{
			name: "mcp name from file",
			yaml: "mcp:\n  name: renamed\n",
			want: with(func(c *Config) { c.MCPName = "renamed" }),
		},
		{name: "bad mcp name", yaml: "mcp:\n  name: bad canary\n", errHas: []string{"mcp.name"}, errNot: "canary"},
		{
			name:   "mcp instructions too long",
			yaml:   "mcp:\n  instructions: " + strings.Repeat("q", 2001) + "\n",
			errHas: []string{"mcp.instructions"},
			errNot: strings.Repeat("q", 2001),
		},
		{name: "unknown mcp key", yaml: "mcp:\n  other: 1\n", errHas: []string{"mcp.other"}},
		{name: "debug section is gone", yaml: "debug:\n  research_export: true\n", errHas: []string{"debug"}},
		{name: "missing file", path: "does-not-exist.yaml", errHas: []string{"config: open"}},
		{name: "bad timeout", yaml: "http:\n  shutdown_timeout: no\n", errHas: []string{"http.shutdown_timeout"}},
		{name: "bad level", yaml: "log:\n  level: loud\n", errHas: []string{"log.level"}},
		{name: "bad listen", yaml: "http:\n  listen: not-a-port\n", errHas: []string{"http.listen"}},
		{name: "empty listen", yaml: "http:\n  listen: \"\"\n", errHas: []string{"http.listen"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			switch path {
			case "":
				path = filepath.Join(t.TempDir(), "tributary.yaml")
				if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
					t.Fatal(err)
				}
			case "does-not-exist.yaml":
				path = filepath.Join(t.TempDir(), path)
			}
			got, err := load(path, tt.environ)
			if len(tt.errHas) > 0 {
				if err == nil {
					t.Fatalf("err = nil, want error containing %q", tt.errHas)
				}
				for _, s := range tt.errHas {
					if !strings.Contains(err.Error(), s) {
						t.Fatalf("err = %q, want it to contain %q", err, s)
					}
				}
				if tt.errNot != "" && strings.Contains(err.Error(), tt.errNot) {
					t.Fatalf("err = %q leaks %q", err, tt.errNot)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadReadsProcessEnvironment(t *testing.T) {
	saved := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TRIBUTARY_") {
			saved[name] = value
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() {
		_ = os.Unsetenv("TRIBUTARY_EMBED__API_KEY")
		_ = os.Unsetenv("TRIBUTARY_LOG__LEVEL")
		for name, value := range saved {
			_ = os.Setenv(name, value)
		}
	})
	if err := os.Setenv("TRIBUTARY_EMBED__API_KEY", "process-key"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.EmbedAPIKey != "process-key" {
		t.Fatalf("EmbedAPIKey = %q: a secret must still be read from the environment", got.EmbedAPIKey)
	}
}

func TestLoadRefusesANonSecretFromTheEnvironment(t *testing.T) {
	saved := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TRIBUTARY_") {
			saved[name] = value
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() {
		_ = os.Unsetenv("TRIBUTARY_LOG__LEVEL")
		for name, value := range saved {
			_ = os.Setenv(name, value)
		}
	})
	if err := os.Setenv("TRIBUTARY_LOG__LEVEL", "warn"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("accepted a non-secret setting from the environment")
	}
	for _, want := range []string{"TRIBUTARY_LOG__LEVEL is not a secret", "set log.level in the config file"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("err = %v, want it to name %q", err, want)
		}
	}
}

func TestLoadMergesConfigPaths(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.yaml")
	overlay := filepath.Join(dir, "overlay.yaml")
	if err := os.WriteFile(base, []byte("http:\n  listen: 127.0.0.1:8080\nlog:\n  level: info\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overlay, []byte("http:\n  listen: 0.0.0.0:8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := load(base+","+overlay, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.HTTPListen != "0.0.0.0:8080" {
		t.Fatalf("HTTPListen = %q: the later file must win", got.HTTPListen)
	}
	if got.LogLevel != slog.LevelInfo {
		t.Fatalf("LogLevel = %v: a key only the first file set was lost", got.LogLevel)
	}
}

func TestLoadMergesModelsFromWhicheverFileHasThem(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.yaml")
	overlay := filepath.Join(dir, "overlay.yaml")
	if err := os.WriteFile(overlay, []byte("http:\n  listen: 0.0.0.0:8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	chain := "models:\n  chat_chain:\n    - provider: p\n      model: m\n  providers:\n    p:\n      kind: fake\n"
	if err := os.WriteFile(base, []byte(chain), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := load(base+","+overlay, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(got.Models.ChatChain) != 1 || got.Models.ChatChain[0].Provider != "p" {
		t.Fatalf("ChatChain = %+v: an overlay without a models section erased the base's", got.Models.ChatChain)
	}
}

func TestLoadRejectsADuplicateKeyInsideOneFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one.yaml")
	body := "http:\n  listen: 127.0.0.1:8080\n  listen: 0.0.0.0:8080\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := load(path, nil)
	if err == nil || !strings.Contains(err.Error(), "duplicate key") {
		t.Fatalf("err = %v: a duplicate inside one file must still be refused", err)
	}
}

func TestLoadRefusesAMissingFileInTheList(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.yaml")
	if err := os.WriteFile(base, []byte("log:\n  level: info\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := load(base+","+filepath.Join(dir, "absent.yaml"), nil)
	if err == nil || !strings.Contains(err.Error(), "absent.yaml") {
		t.Fatalf("err = %v, want it to name the missing file", err)
	}
}

func TestPathFromFlag(t *testing.T) {
	tests := []struct {
		name    string
		flag    string
		environ []string
		want    string
	}{
		{name: "flag wins", flag: "a.yaml", environ: []string{"TRIBUTARY_CONFIG=b.yaml"}, want: "a.yaml"},
		{name: "env", environ: []string{"TRIBUTARY_CONFIG=b.yaml"}, want: "b.yaml"},
		{name: "empty env", environ: []string{"TRIBUTARY_CONFIG="}, want: "tributary.yaml"},
		{name: "default", want: "tributary.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pathFromFlag(tt.flag, tt.environ); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExampleYAMLFullText(t *testing.T) {
	example, err := load(filepath.Join("..", "..", "tributary.template.yaml"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if example.DisplayFullText != policy.All {
		t.Errorf("example DisplayFullText = %q, want %q", example.DisplayFullText, policy.All)
	}
	if example.DisplayQuoteWords != policy.DefaultQuoteWords {
		t.Errorf("example DisplayQuoteWords = %d, want %d", example.DisplayQuoteWords, policy.DefaultQuoteWords)
	}
	if strings.Contains(string(mustRead(t, filepath.Join("..", "..", "tributary.template.yaml"))), "kind: fake") {
		t.Fatal("example config must not select the scripted model; quickstart refuses that file")
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestResearchTriggerTermsParseAndDefaultEmpty(t *testing.T) {
	write := func(t *testing.T, body string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "tributary.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	tests := []struct {
		name string
		body string
		want []string
	}{
		{name: "absent is empty", body: "", want: nil},
		{name: "one term", body: "research:\n  trigger_terms: harbour\n", want: []string{"harbour"}},
		{name: "two terms", body: "research:\n  trigger_terms: harbour, seawall\n", want: []string{"harbour", "seawall"}},
		{name: "blank entries dropped", body: "research:\n  trigger_terms: \", harbour , ,\"\n", want: []string{"harbour"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(write(t, tt.body))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if len(cfg.ResearchTriggerTerms) != len(tt.want) {
				t.Fatalf("terms = %v, want %v", cfg.ResearchTriggerTerms, tt.want)
			}
			for i := range tt.want {
				if cfg.ResearchTriggerTerms[i] != tt.want[i] {
					t.Fatalf("terms = %v, want %v", cfg.ResearchTriggerTerms, tt.want)
				}
			}
		})
	}
}

func TestTriggerTermsHaveNoEnvironmentChannel(t *testing.T) {
	saved := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TRIBUTARY_") {
			saved[name] = value
			_ = os.Unsetenv(name)
		}
	}
	t.Cleanup(func() {
		_ = os.Unsetenv("TRIBUTARY_RESEARCH__TRIGGER_TERMS")
		for name, value := range saved {
			_ = os.Setenv(name, value)
		}
	})
	if err := os.Setenv("TRIBUTARY_RESEARCH__TRIGGER_TERMS", "harbour"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("a non-secret trigger list must have no environment channel")
	}
}

func TestResearchVocabularyToggleDefaultsFalseAndParses(t *testing.T) {
	write := func(t *testing.T, body string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "tributary.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cfg, err := Load(write(t, ""))
	if err != nil {
		t.Fatalf("Load default: %v", err)
	}
	if cfg.ResearchVocabulary {
		t.Fatal("research.vocabulary should default false")
	}
	cfg, err = Load(write(t, "research:\n  vocabulary: true\n"))
	if err != nil {
		t.Fatalf("Load true: %v", err)
	}
	if !cfg.ResearchVocabulary {
		t.Fatal("research.vocabulary true not parsed")
	}
	if _, err := Load(write(t, "research:\n  vocabulary: nope\n")); err == nil {
		t.Fatal("invalid research.vocabulary should fail")
	}
}

func TestResearchPostHarvestCheckpointDefaultsFalseAndParses(t *testing.T) {
	write := func(t *testing.T, body string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "tributary.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cfg, err := Load(write(t, ""))
	if err != nil {
		t.Fatalf("Load default: %v", err)
	}
	if cfg.ResearchPostHarvestCheckpoint {
		t.Fatal("research.post_harvest_checkpoint should default false")
	}
	cfg, err = Load(write(t, "research:\n  post_harvest_checkpoint: true\n"))
	if err != nil {
		t.Fatalf("Load true: %v", err)
	}
	if !cfg.ResearchPostHarvestCheckpoint {
		t.Fatal("research.post_harvest_checkpoint true not parsed")
	}
	if _, err := Load(write(t, "research:\n  post_harvest_checkpoint: nope\n")); err == nil {
		t.Fatal("invalid research.post_harvest_checkpoint should fail")
	}
}
