// Package config loads the process configuration from one YAML file and
// TRIBUTARY_* environment variables. It is the only package that reads the
// environment.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/rerank"
)

// Config is the validated process configuration.
type Config struct {
	HTTPListen       string
	ShutdownTimeout  time.Duration
	LogLevel         slog.Level
	MaxDocumentBytes int
	MaxDocuments     int
	MaxRequestBytes  int
	MaxTokens        int
	TranscriptWindow time.Duration
	DatabaseURL      string
	PushToken        string

	EmbedBaseURL        string
	EmbedModel          string
	EmbedEndpointLabel  string
	EmbedBatchSize      int
	EmbedConcurrency    int
	EmbedRequestTimeout time.Duration
	EmbedMaxRetries     int
	EmbedMaxInputTokens int
	// EmbedDimensions is the vector width requested from the endpoint. It is
	// always embed.Dimensions in practice; the key exists so the width is
	// stated in config rather than assumed from the model's default.
	EmbedDimensions       int
	EmbedQueryInstruction string
	EmbedAPIKey           string
	EmbedLocalAPIKey      string
	EmbedBulkAPIKey       string

	SearchBM25Limit        int
	SearchVectorLimit      int
	SearchRRFK             int
	SearchRerankCandidates int
	SearchKeep             int
	SearchMaxPerDocument   int
	SearchMaxPerSource     int
	SearchMaxQueryBytes    int

	// ChatContextBudgetTokens bounds the total passage text supplied to one
	// chat answer. It replaces a per-passage cap: spend is fixed by this number
	// however long the retrieved sections are, and the number of passages falls
	// out of it.
	ChatContextBudgetTokens int
	ChatMinPassages         int

	ReadingTranscriptPad time.Duration
	LinksDenyHosts       []string

	DisplayFullText   policy.Mode
	DisplayQuoteWords int

	RerankProvider       string
	RerankModel          string
	RerankBaseURL        string
	RerankTimeout        time.Duration
	RerankMaxDocTokens   int
	RerankMaxQueryTokens int
	RerankInstruction    string
	RerankAPIKey         string

	MCPName         string
	MCPInstructions string

	IdentityIssuer       string
	IdentityAudience     string
	IdentityJWKSCacheTTL time.Duration
	IdentityLeeway       time.Duration
	IdentityCAFile       string
	// Management client id is non-secret; the secret is env-only.
	ManagementClientID     string
	IdentityConnection     string
	ManagementClientSecret string

	UsageDailyQuick           int
	UsageDailyResearch        int
	UsageMonthlyCapUSD        float64
	UsageEstimateOutputTokens int

	// ResearchMethodDirs are operator directories of method files. Empty means
	// the shipped examples only.
	ResearchMethodDirs []string
	// ResearchJobBudgetUSD is reserved against the monthly cap when a job is
	// created, and is the job's own spend ceiling.
	ResearchJobBudgetUSD float64
	ResearchLeaseTTL     time.Duration
	// ResearchRerank lets research harvest searches use the reranker. Off by
	// default: ranking candidates through a remote model cost ten seconds a
	// query and pushed the harvest past its lease.
	ResearchRerank bool
	// ResearchTemperature, when set, is sent on every model call a research job makes.
	// Nil means unset and leaves the provider's default in place, which is what every
	// configuration before this expected. Zero is a deliberate choice, not the absence of
	// one, so this is a pointer and the config key defaults to empty rather than "0".
	ResearchTemperature *float64

	WebAuth WebAuthConfig

	Models       ModelsConfig
	ModelAPIKeys map[string]string
}

const (
	envPrefix   = "TRIBUTARY_"
	envConfig   = "TRIBUTARY_CONFIG"
	defaultPath = "tributary.yaml"
)

// allowed maps each non-secret YAML section to its keys.
var allowed = map[string][]string{
	"http":   {"listen", "shutdown_timeout"},
	"log":    {"level"},
	"ingest": {"max_document_bytes", "max_documents", "max_request_bytes"},
	"chunk":  {"max_tokens", "transcript_window"},
	"embed": {
		"base_url", "model", "endpoint_label", "batch_size", "concurrency",
		"request_timeout", "max_retries", "max_input_tokens", "dimensions",
		"query_instruction",
	},
	"search": {
		"bm25_limit", "vector_limit", "rrf_k", "rerank_candidates", "keep",
		"max_per_document", "max_per_source", "max_query_bytes",
	},
	"reading":  {"transcript_pad"},
	"chat":     {"context_budget_tokens", "min_passages"},
	"research": {"method_dirs", "job_budget_usd", "lease_ttl", "rerank", "temperature"},
	"links":    {"deny_hosts"},
	"display":  {"full_text", "quote_words"},
	"rerank":   {"provider", "model", "base_url", "timeout", "max_doc_tokens", "max_query_tokens", "instruction"},
	"mcp":      {"name", "instructions"},
	"identity": {"issuer", "audience", "jwks_cache_ttl", "leeway", "ca_file", "management_client_id", "connection"},
	"usage":    {"daily_quick", "daily_research", "monthly_cap_usd", "estimate_output_tokens"},
	"web_auth": {"issuer", "client_id", "client_secret", "audience", "redirect_uri", "logout_redirect_uri"},
	"models":   nil,
}

// secretSections are YAML namespaces whose values come only from the environment.
var secretSections = map[string]bool{"db": true, "auth": true}

// secretKeys are keys inside non-secret sections whose values come only from the environment.
var secretKeys = map[string]bool{
	"embed.api_key":  true,
	"rerank.api_key": true,
	// The web client is confidential, so it holds a secret. The web_auth section
	// is otherwise public (it is served to the browser), so the secret is
	// env-only rather than making the whole section secret.
	"web_auth.client_secret": true,
}

// envKeys maps non-secret environment variables to dotted YAML keys.
var envKeys = map[string]string{
	"TRIBUTARY_HTTP__LISTEN":                   "http.listen",
	"TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT":         "http.shutdown_timeout",
	"TRIBUTARY_LOG__LEVEL":                     "log.level",
	"TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES":     "ingest.max_document_bytes",
	"TRIBUTARY_INGEST__MAX_DOCUMENTS":          "ingest.max_documents",
	"TRIBUTARY_INGEST__MAX_REQUEST_BYTES":      "ingest.max_request_bytes",
	"TRIBUTARY_CHUNK__MAX_TOKENS":              "chunk.max_tokens",
	"TRIBUTARY_CHUNK__TRANSCRIPT_WINDOW":       "chunk.transcript_window",
	"TRIBUTARY_EMBED__BASE_URL":                "embed.base_url",
	"TRIBUTARY_EMBED__MODEL":                   "embed.model",
	"TRIBUTARY_EMBED__ENDPOINT_LABEL":          "embed.endpoint_label",
	"TRIBUTARY_EMBED__BATCH_SIZE":              "embed.batch_size",
	"TRIBUTARY_EMBED__CONCURRENCY":             "embed.concurrency",
	"TRIBUTARY_EMBED__REQUEST_TIMEOUT":         "embed.request_timeout",
	"TRIBUTARY_EMBED__MAX_RETRIES":             "embed.max_retries",
	"TRIBUTARY_EMBED__MAX_INPUT_TOKENS":        "embed.max_input_tokens",
	"TRIBUTARY_EMBED__DIMENSIONS":              "embed.dimensions",
	"TRIBUTARY_EMBED__QUERY_INSTRUCTION":       "embed.query_instruction",
	"TRIBUTARY_SEARCH__BM25_LIMIT":             "search.bm25_limit",
	"TRIBUTARY_SEARCH__VECTOR_LIMIT":           "search.vector_limit",
	"TRIBUTARY_SEARCH__RRF_K":                  "search.rrf_k",
	"TRIBUTARY_SEARCH__RERANK_CANDIDATES":      "search.rerank_candidates",
	"TRIBUTARY_SEARCH__KEEP":                   "search.keep",
	"TRIBUTARY_SEARCH__MAX_PER_DOCUMENT":       "search.max_per_document",
	"TRIBUTARY_SEARCH__MAX_PER_SOURCE":         "search.max_per_source",
	"TRIBUTARY_SEARCH__MAX_QUERY_BYTES":        "search.max_query_bytes",
	"TRIBUTARY_CHAT__CONTEXT_BUDGET_TOKENS":    "chat.context_budget_tokens",
	"TRIBUTARY_CHAT__MIN_PASSAGES":             "chat.min_passages",
	"TRIBUTARY_RESEARCH__METHOD_DIRS":          "research.method_dirs",
	"TRIBUTARY_RESEARCH__JOB_BUDGET_USD":       "research.job_budget_usd",
	"TRIBUTARY_RESEARCH__LEASE_TTL":            "research.lease_ttl",
	"TRIBUTARY_RESEARCH__RERANK":               "research.rerank",
	"TRIBUTARY_RESEARCH__TEMPERATURE":          "research.temperature",
	"TRIBUTARY_READING__TRANSCRIPT_PAD":        "reading.transcript_pad",
	"TRIBUTARY_LINKS__DENY_HOSTS":              "links.deny_hosts",
	"TRIBUTARY_DISPLAY__FULL_TEXT":             "display.full_text",
	"TRIBUTARY_DISPLAY__QUOTE_WORDS":           "display.quote_words",
	"TRIBUTARY_RERANK__PROVIDER":               "rerank.provider",
	"TRIBUTARY_RERANK__MODEL":                  "rerank.model",
	"TRIBUTARY_RERANK__BASE_URL":               "rerank.base_url",
	"TRIBUTARY_RERANK__TIMEOUT":                "rerank.timeout",
	"TRIBUTARY_RERANK__MAX_DOC_TOKENS":         "rerank.max_doc_tokens",
	"TRIBUTARY_RERANK__MAX_QUERY_TOKENS":       "rerank.max_query_tokens",
	"TRIBUTARY_RERANK__INSTRUCTION":            "rerank.instruction",
	"TRIBUTARY_MCP__NAME":                      "mcp.name",
	"TRIBUTARY_MCP__INSTRUCTIONS":              "mcp.instructions",
	"TRIBUTARY_IDENTITY__ISSUER":               "identity.issuer",
	"TRIBUTARY_IDENTITY__AUDIENCE":             "identity.audience",
	"TRIBUTARY_IDENTITY__JWKS_CACHE_TTL":       "identity.jwks_cache_ttl",
	"TRIBUTARY_IDENTITY__LEEWAY":               "identity.leeway",
	"TRIBUTARY_IDENTITY__CA_FILE":              "identity.ca_file",
	"TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_ID": "identity.management_client_id",
	"TRIBUTARY_IDENTITY__CONNECTION":           "identity.connection",
	"TRIBUTARY_USAGE__DAILY_QUICK":             "usage.daily_quick",
	"TRIBUTARY_USAGE__DAILY_RESEARCH":          "usage.daily_research",
	"TRIBUTARY_USAGE__MONTHLY_CAP_USD":         "usage.monthly_cap_usd",
	"TRIBUTARY_USAGE__ESTIMATE_OUTPUT_TOKENS":  "usage.estimate_output_tokens",
	"TRIBUTARY_WEB_AUTH__ISSUER":               "web_auth.issuer",
	"TRIBUTARY_WEB_AUTH__CLIENT_ID":            "web_auth.client_id",
	"TRIBUTARY_WEB_AUTH__AUDIENCE":             "web_auth.audience",
	"TRIBUTARY_WEB_AUTH__REDIRECT_URI":         "web_auth.redirect_uri",
	"TRIBUTARY_WEB_AUTH__LOGOUT_REDIRECT_URI":  "web_auth.logout_redirect_uri",
}

var defaults = map[string]string{
	"http.listen":                  "127.0.0.1:8080",
	"http.shutdown_timeout":        "10s",
	"log.level":                    "info",
	"ingest.max_document_bytes":    "10000000",
	"ingest.max_documents":         "100",
	"ingest.max_request_bytes":     "25000000",
	"chunk.max_tokens":             "400",
	"chunk.transcript_window":      "90s",
	"embed.base_url":               "",
	"embed.model":                  "",
	"embed.endpoint_label":         "local",
	"embed.batch_size":             "32",
	"embed.concurrency":            "4",
	"embed.request_timeout":        "30s",
	"embed.max_retries":            "3",
	"embed.max_input_tokens":       "3072",
	"embed.dimensions":             "1024",
	"embed.query_instruction":      "Given a research question, retrieve passages that answer it",
	"search.bm25_limit":            "100",
	"search.vector_limit":          "100",
	"search.rrf_k":                 "60",
	"search.rerank_candidates":     "40",
	"search.keep":                  "12",
	"search.max_per_document":      "3",
	"search.max_per_source":        "4",
	"search.max_query_bytes":       "2000",
	"chat.context_budget_tokens":   "16000",
	"chat.min_passages":            "3",
	"research.method_dirs":         "",
	"research.job_budget_usd":      "0.25",
	"research.lease_ttl":           "30s",
	"research.rerank":              "false",
	"research.temperature":         "",
	"reading.transcript_pad":       "120s",
	"links.deny_hosts":             "",
	"display.full_text":            string(policy.QuotesOnly),
	"display.quote_words":          strconv.Itoa(policy.DefaultQuoteWords),
	"rerank.provider":              "none",
	"rerank.model":                 "rerank-3-lite",
	"rerank.base_url":              "https://api.voyageai.com/v1",
	"rerank.timeout":               "3s",
	"rerank.max_doc_tokens":        "500",
	"rerank.max_query_tokens":      "1000",
	"rerank.instruction":           "",
	"mcp.name":                     "tributary",
	"identity.issuer":              "",
	"identity.audience":            "",
	"identity.jwks_cache_ttl":      "10m",
	"identity.leeway":              "30s",
	"identity.ca_file":             "",
	"usage.daily_quick":            "20",
	"usage.daily_research":         "1",
	"usage.monthly_cap_usd":        "20",
	"usage.estimate_output_tokens": "800",
	"web_auth.issuer":              "",
	"web_auth.client_id":           "",
	"web_auth.client_secret":       "",
	"web_auth.audience":            "",
	"web_auth.redirect_uri":        "",
	"web_auth.logout_redirect_uri": "",
	"mcp.instructions":             "Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage.",
}

const (
	maxDocumentBytesCeiling = 50_000_000
	maxDocumentsCeiling     = 1_000
	maxRequestBytesCeiling  = 100_000_000
	minChunkTokens          = 300
	maxChunkTokens          = 500
	minTranscriptWindow     = 60 * time.Second
	maxTranscriptWindow     = 120 * time.Second
	maxEmbedBatchSize       = 128
	// Only one width is storable, so the accepted range is that width. The
	// bounds name it rather than allowing a value the schema would refuse.
	embedMinDimensions           = 1024
	embedMaxDimensions           = 1024
	maxEmbedConcurrency          = 8
	maxEmbedRequestTimeout       = 2 * time.Minute
	maxEmbedRetries              = 8
	minEmbedInputTokens          = 256
	maxEmbedInputTokens          = 30_000
	maxSearchCandidateLimit      = 500
	maxSearchRRFK                = 1_000
	maxUsageEstimateOutputTokens = 8192
	minJWKSCacheTTL              = time.Minute
	maxJWKSCacheTTL              = 24 * time.Hour
	maxIdentityLeeway            = 5 * time.Minute
	maxIdentityAudienceBytes     = 2048
	minSearchRerank              = 20
	maxSearchRerank              = 150
	minSearchKeep                = 10
	maxSearchKeep                = 20
	maxSearchPerDocument         = 20
	maxSearchPerSource           = 50
	maxSearchQueryBytes          = 8_000
	minChatContextBudgetTokens   = 16_000
	maxChatContextBudgetTokens   = 1_000_000
	maxChatMinPassages           = 10
	maxReadingTranscriptPad      = 600 * time.Second
	labelChars                   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_."
	maxMCPNameBytes              = 64
	maxMCPInstructionBytes       = 2_000
)

var levels = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

// Load reads the YAML file at path and applies the process environment.
func Load(path string) (Config, error) {
	return load(path, os.Environ())
}

// Open loads the process config. The file is TRIBUTARY_CONFIG when set,
// otherwise tributary.yaml, otherwise tributary.example.yaml. Environment
// variables override the file.
func Open() (Config, error) {
	return Load(PathFromFlag(""))
}

// PathFromFlag returns the config path: the flag, else TRIBUTARY_CONFIG, else tributary.yaml.
func PathFromFlag(flag string) string {
	return pathFromFlag(flag, os.Environ())
}

func pathFromFlag(flag string, environ []string) string {
	if flag != "" {
		return flag
	}
	for _, kv := range environ {
		if name, value, _ := strings.Cut(kv, "="); name == envConfig && value != "" {
			return value
		}
	}
	return resolveDefaultConfigPath()
}

// resolveDefaultConfigPath picks tributary.yaml when present, else the tracked local-dev example.
func resolveDefaultConfigPath() string {
	if _, err := os.Stat(defaultPath); err == nil {
		return defaultPath
	}
	const devPath = "tributary.example.yaml"
	if _, err := os.Stat(devPath); err == nil {
		return devPath
	}
	return defaultPath
}

func load(path string, environ []string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: open %s: %w", path, unwrapPath(err))
	}
	parsed, err := parseYAML(data)
	if err != nil {
		// Name the file. A bare "unknown key" sends the operator hunting through
		// whichever config they think is in use, and the default path is a
		// gitignored local file that can be stale for weeks.
		return Config{}, fmt.Errorf("%w (in %s)", err, path)
	}
	values := parsed.values
	var cfg Config
	cfg.ModelAPIKeys = map[string]string{}
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, envPrefix) {
			continue
		}
		switch name {
		case envConfig:
		case "TRIBUTARY_DB__URL":
			cfg.DatabaseURL = value
		case "TRIBUTARY_AUTH__DEV_TOKEN":
			return Config{}, errors.New("config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience")
		case "TRIBUTARY_AUTH__PUSH_TOKEN":
			cfg.PushToken = value
		case "TRIBUTARY_EMBED__API_KEY":
			cfg.EmbedAPIKey = value
		case "TRIBUTARY_EMBED__LOCAL_API_KEY":
			cfg.EmbedLocalAPIKey = value
		case "TRIBUTARY_EMBED__BULK_API_KEY":
			cfg.EmbedBulkAPIKey = value
		case "TRIBUTARY_RERANK__API_KEY":
			cfg.RerankAPIKey = value
		case "TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET":
			cfg.ManagementClientSecret = value
		case "TRIBUTARY_WEB_AUTH__CLIENT_SECRET":
			// Never in YAML: web_auth is served to the browser, so only this one
			// value is kept out of it. Goes through values so loadWebAuth sees it.
			values["web_auth.client_secret"] = value
		default:
			if provider, ok := modelAPIKeyEnv(name); ok {
				cfg.ModelAPIKeys[provider] = value
				continue
			}
			key, ok := envKeys[name]
			if !ok {
				return Config{}, fmt.Errorf("config: unknown environment variable %q", name)
			}
			values[key] = value
		}
	}
	for key, value := range defaults {
		if _, ok := values[key]; !ok {
			values[key] = value
		}
	}

	_, port, err := net.SplitHostPort(values["http.listen"])
	if err != nil || port == "" {
		return Config{}, fmt.Errorf("config: invalid http.listen")
	}
	cfg.HTTPListen = values["http.listen"]
	timeout, err := time.ParseDuration(values["http.shutdown_timeout"])
	if err != nil || timeout <= 0 {
		return Config{}, fmt.Errorf("config: invalid http.shutdown_timeout")
	}
	cfg.ShutdownTimeout = timeout
	level, ok := levels[values["log.level"]]
	if !ok {
		return Config{}, fmt.Errorf("config: invalid log.level")
	}
	cfg.LogLevel = level
	maxBytes, err := strconv.ParseInt(values["ingest.max_document_bytes"], 10, 64)
	if err != nil || maxBytes < 1 || maxBytes > maxDocumentBytesCeiling {
		return Config{}, fmt.Errorf("config: invalid ingest.max_document_bytes")
	}
	cfg.MaxDocumentBytes = int(maxBytes)
	maxDocs, err := strconv.ParseInt(values["ingest.max_documents"], 10, 64)
	if err != nil || maxDocs < 1 || maxDocs > maxDocumentsCeiling {
		return Config{}, fmt.Errorf("config: invalid ingest.max_documents")
	}
	cfg.MaxDocuments = int(maxDocs)
	maxReq, err := strconv.ParseInt(values["ingest.max_request_bytes"], 10, 64)
	if err != nil || maxReq < 1 || maxReq > maxRequestBytesCeiling {
		return Config{}, fmt.Errorf("config: invalid ingest.max_request_bytes")
	}
	cfg.MaxRequestBytes = int(maxReq)
	maxTokens, err := strconv.ParseInt(values["chunk.max_tokens"], 10, 64)
	if err != nil || maxTokens < minChunkTokens || maxTokens > maxChunkTokens {
		return Config{}, fmt.Errorf("config: invalid chunk.max_tokens")
	}
	cfg.MaxTokens = int(maxTokens)
	window, err := time.ParseDuration(values["chunk.transcript_window"])
	if err != nil || window < minTranscriptWindow || window > maxTranscriptWindow {
		return Config{}, fmt.Errorf("config: invalid chunk.transcript_window")
	}
	cfg.TranscriptWindow = window
	if err := loadEmbed(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadSearch(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadReading(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadLinks(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadResearch(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadDisplay(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadRerank(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadMCP(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadIdentity(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadUsage(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadWebAuth(&cfg, values); err != nil {
		return Config{}, err
	}
	if err := loadModels(&cfg, parsed.models); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func modelAPIKeyEnv(name string) (string, bool) {
	const prefix = "TRIBUTARY_MODELS__"
	const suffix = "_API_KEY"
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return "", false
	}
	prov := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	if prov == "" {
		return "", false
	}
	return strings.ToLower(prov), true
}

func loadMCP(cfg *Config, values map[string]string) error {
	name := values["mcp.name"]
	if name == "" || len(name) > maxMCPNameBytes || strings.ContainsFunc(name, func(r rune) bool {
		return !strings.ContainsRune(labelChars, r)
	}) {
		return fmt.Errorf("config: invalid mcp.name")
	}
	instructions := strings.TrimSpace(values["mcp.instructions"])
	if instructions == "" || len(instructions) > maxMCPInstructionBytes {
		return fmt.Errorf("config: invalid mcp.instructions")
	}
	cfg.MCPName = name
	cfg.MCPInstructions = instructions
	return nil
}

// loadIdentity reads the non-secret identity settings. issuer and audience are
// set together or both left empty; serve refuses to start without them.
func loadIdentity(cfg *Config, values map[string]string) error {
	issuer := values["identity.issuer"]
	audience := values["identity.audience"]
	ttl, err := time.ParseDuration(values["identity.jwks_cache_ttl"])
	if err != nil || ttl < minJWKSCacheTTL || ttl > maxJWKSCacheTTL {
		return fmt.Errorf("config: invalid identity.jwks_cache_ttl")
	}
	leeway, err := time.ParseDuration(values["identity.leeway"])
	if err != nil || leeway < 0 || leeway > maxIdentityLeeway {
		return fmt.Errorf("config: invalid identity.leeway")
	}
	// The issuer is checked first: a bad issuer, or an audience with no
	// issuer to belong to, is an issuer error. Only a good issuer with no
	// audience is an audience error.
	if issuer == "" {
		if audience != "" {
			return fmt.Errorf("config: invalid identity.issuer")
		}
	} else {
		if err := validateIssuer(issuer); err != nil {
			return fmt.Errorf("config: invalid identity.issuer")
		}
		if audience == "" || len(audience) > maxIdentityAudienceBytes {
			return fmt.Errorf("config: invalid identity.audience")
		}
	}
	cfg.IdentityIssuer = issuer
	cfg.IdentityAudience = audience
	cfg.IdentityJWKSCacheTTL = ttl
	cfg.IdentityLeeway = leeway
	cfg.IdentityCAFile = values["identity.ca_file"]
	cfg.ManagementClientID = values["identity.management_client_id"]
	cfg.IdentityConnection = values["identity.connection"]
	return nil
}

// validateIssuer accepts only an absolute https URL with no userinfo, query or
// fragment, matching what OIDC discovery must report byte for byte.
func validateIssuer(raw string) error {
	if strings.ContainsAny(raw, " \t\r\n") {
		return errors.New("whitespace")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	switch {
	case u.Scheme != "https":
		return errors.New("scheme")
	case u.Host == "":
		return errors.New("host")
	case u.User != nil:
		return errors.New("userinfo")
	case u.RawQuery != "" || u.Fragment != "":
		return errors.New("query or fragment")
	}
	return nil
}

// WebAuthConfig is the browser sign-in config. client_secret is the one secret
// here and comes only from the environment: the rest is served to the browser
// at GET /v1/auth/config.
type WebAuthConfig struct {
	Issuer            string
	ClientID          string
	ClientSecret      string
	Audience          string
	RedirectURI       string
	LogoutRedirectURI string
}

// loadWebAuth reads the public browser sign-in settings. Every value is empty
// until the operator configures the SPA application.
func loadWebAuth(cfg *Config, values map[string]string) error {
	issuer := values["web_auth.issuer"]
	clientID := values["web_auth.client_id"]
	audience := values["web_auth.audience"]
	redirect := values["web_auth.redirect_uri"]
	logout := values["web_auth.logout_redirect_uri"]
	if issuer != "" {
		if err := validateIssuer(issuer); err != nil {
			return fmt.Errorf("config: invalid web_auth.issuer")
		}
	}
	if issuer != "" && clientID == "" {
		return fmt.Errorf("config: invalid web_auth.client_id")
	}
	for key, raw := range map[string]string{"redirect_uri": redirect, "logout_redirect_uri": logout} {
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("config: invalid web_auth.%s", key)
		}
	}
	cfg.WebAuth = WebAuthConfig{
		Issuer: issuer, ClientID: clientID, ClientSecret: values["web_auth.client_secret"],
		Audience:    audience,
		RedirectURI: redirect, LogoutRedirectURI: logout,
	}
	return nil
}

// loadUsage reads the instance default limits. The database row seeds from
// these on first migration and the admin API can change it at runtime.
func loadUsage(cfg *Config, values map[string]string) error {
	dailyQuick, err := strconv.Atoi(values["usage.daily_quick"])
	if err != nil || dailyQuick < 0 {
		return fmt.Errorf("config: invalid usage.daily_quick")
	}
	dailyResearch, err := strconv.Atoi(values["usage.daily_research"])
	if err != nil || dailyResearch < 0 {
		return fmt.Errorf("config: invalid usage.daily_research")
	}
	capUSD, err := strconv.ParseFloat(values["usage.monthly_cap_usd"], 64)
	if err != nil || capUSD < 0 {
		return fmt.Errorf("config: invalid usage.monthly_cap_usd")
	}
	outputTokens, err := strconv.Atoi(values["usage.estimate_output_tokens"])
	if err != nil || outputTokens <= 0 || outputTokens > maxUsageEstimateOutputTokens {
		return fmt.Errorf("config: invalid usage.estimate_output_tokens")
	}
	cfg.UsageDailyQuick = dailyQuick
	cfg.UsageDailyResearch = dailyResearch
	cfg.UsageMonthlyCapUSD = capUSD
	cfg.UsageEstimateOutputTokens = outputTokens
	return nil
}

func loadRerank(cfg *Config, values map[string]string) error {
	provider := values["rerank.provider"]
	if provider != rerank.ProviderNone && provider != rerank.ProviderVoyage && provider != rerank.ProviderDeepInfra {
		return fmt.Errorf("config: invalid rerank.provider")
	}
	base, err := rerank.ParseBaseURL(values["rerank.base_url"])
	if err != nil {
		return fmt.Errorf("config: invalid rerank.base_url")
	}
	model := values["rerank.model"]
	if model == "" {
		return fmt.Errorf("config: invalid rerank.model")
	}
	timeout, err := time.ParseDuration(values["rerank.timeout"])
	if err != nil || timeout <= 0 || timeout > rerank.MaxTimeout {
		return fmt.Errorf("config: invalid rerank.timeout")
	}
	doc, err := strconv.ParseInt(values["rerank.max_doc_tokens"], 10, 64)
	if err != nil || int(doc) < rerank.MinDocTokens || int(doc) > rerank.MaxDocTokens {
		return fmt.Errorf("config: invalid rerank.max_doc_tokens")
	}
	query, err := strconv.ParseInt(values["rerank.max_query_tokens"], 10, 64)
	if err != nil || int(query) < rerank.MinQueryTokens || int(query) > rerank.MaxQueryTokens {
		return fmt.Errorf("config: invalid rerank.max_query_tokens")
	}
	key := strings.TrimSpace(cfg.RerankAPIKey)
	if provider != rerank.ProviderNone && key == "" {
		return fmt.Errorf("config: missing rerank.api_key; set TRIBUTARY_RERANK__API_KEY or use rerank.provider: none")
	}
	cfg.RerankProvider = provider
	cfg.RerankModel = model
	cfg.RerankBaseURL = base
	cfg.RerankTimeout = timeout
	cfg.RerankMaxDocTokens = int(doc)
	cfg.RerankMaxQueryTokens = int(query)
	cfg.RerankInstruction = strings.TrimSpace(values["rerank.instruction"])
	cfg.RerankAPIKey = key
	return nil
}

func loadDisplay(cfg *Config, values map[string]string) error {
	mode, err := policy.ParseMode(values["display.full_text"])
	if err != nil {
		return fmt.Errorf("config: invalid display.full_text")
	}
	words, err := strconv.ParseInt(values["display.quote_words"], 10, 64)
	if err != nil || words < policy.MinQuoteWords || words > policy.MaxQuoteWords {
		return fmt.Errorf("config: invalid display.quote_words")
	}
	cfg.DisplayFullText = mode
	cfg.DisplayQuoteWords = int(words)
	return nil
}

func loadReading(cfg *Config, values map[string]string) error {
	pad, err := time.ParseDuration(values["reading.transcript_pad"])
	if err != nil || pad < 0 || pad > maxReadingTranscriptPad {
		return fmt.Errorf("config: invalid reading.transcript_pad")
	}
	cfg.ReadingTranscriptPad = pad
	return nil
}

func loadResearch(cfg *Config, values map[string]string) error {
	dirs, err := methodDirs(values["research.method_dirs"])
	if err != nil {
		return err
	}
	budget, err := strconv.ParseFloat(values["research.job_budget_usd"], 64)
	if err != nil || budget < 0.05 || budget > 2 {
		return fmt.Errorf("config: invalid research.job_budget_usd")
	}
	lease, err := time.ParseDuration(values["research.lease_ttl"])
	if err != nil || lease < 5*time.Second || lease > 120*time.Second {
		return fmt.Errorf("config: invalid research.lease_ttl")
	}
	rerank, err := strconv.ParseBool(values["research.rerank"])
	if err != nil {
		return fmt.Errorf("config: invalid research.rerank")
	}
	temp, err := optionalTemperature(values["research.temperature"])
	if err != nil {
		return fmt.Errorf("config: invalid research.temperature: %w", err)
	}
	cfg.ResearchMethodDirs = dirs
	cfg.ResearchJobBudgetUSD = budget
	cfg.ResearchLeaseTTL = lease
	cfg.ResearchRerank = rerank
	cfg.ResearchTemperature = temp
	return nil
}

// optionalTemperature parses a setting whose absence is meaningful.
//
// An empty value means unset and returns nil, which leaves the provider's default in place.
// The alternative — defaulting to a number — would make "not configured" indistinguishable
// from temperature 0, and those are different requests.
func optionalTemperature(raw string) (*float64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, err
	}
	if v < 0 || v > 2 {
		return nil, fmt.Errorf("%v is outside 0..2", v)
	}
	return &v, nil
}

func methodDirs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		dir := strings.TrimSpace(part)
		if dir == "" {
			continue
		}
		out = append(out, dir)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("config: invalid research.method_dirs")
	}
	return out, nil
}

func loadLinks(cfg *Config, values map[string]string) error {
	hosts, err := denyHosts(values["links.deny_hosts"])
	if err != nil {
		return err
	}
	cfg.LinksDenyHosts = hosts
	return nil
}

func denyHosts(raw string) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		host := strings.ToLower(strings.TrimSpace(part))
		if host == "" {
			continue
		}
		if !hostName(host) {
			return nil, fmt.Errorf("config: invalid links.deny_hosts")
		}
		out = append(out, host)
	}
	return out, nil
}

func hostName(host string) bool {
	if strings.HasPrefix(host, ".") || strings.HasPrefix(host, "-") || strings.HasSuffix(host, ".") || strings.HasSuffix(host, "-") || strings.Contains(host, "..") {
		return false
	}
	for i := 0; i < len(host); i++ {
		c := host[i]
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' {
			continue
		}
		return false
	}
	return host != ""
}

func loadSearch(cfg *Config, values map[string]string) error {
	ints := []struct {
		key      string
		min, max int64
		dst      *int
	}{
		{"search.bm25_limit", 1, maxSearchCandidateLimit, &cfg.SearchBM25Limit},
		{"search.vector_limit", 1, maxSearchCandidateLimit, &cfg.SearchVectorLimit},
		{"search.rrf_k", 1, maxSearchRRFK, &cfg.SearchRRFK},
		{"search.rerank_candidates", minSearchRerank, maxSearchRerank, &cfg.SearchRerankCandidates},
		{"search.keep", minSearchKeep, maxSearchKeep, &cfg.SearchKeep},
		{"search.max_per_document", 1, maxSearchPerDocument, &cfg.SearchMaxPerDocument},
		{"search.max_per_source", 1, maxSearchPerSource, &cfg.SearchMaxPerSource},
		{"search.max_query_bytes", 1, maxSearchQueryBytes, &cfg.SearchMaxQueryBytes},
		{"chat.context_budget_tokens", minChatContextBudgetTokens, maxChatContextBudgetTokens, &cfg.ChatContextBudgetTokens},
		{"chat.min_passages", 1, maxChatMinPassages, &cfg.ChatMinPassages},
	}
	for _, in := range ints {
		n, err := strconv.ParseInt(values[in.key], 10, 64)
		if err != nil || n < in.min || n > in.max {
			return fmt.Errorf("config: invalid %s", in.key)
		}
		*in.dst = int(n)
	}
	return nil
}

func loadEmbed(cfg *Config, values map[string]string) error {
	baseURL, err := embed.ParseBaseURL(values["embed.base_url"])
	if err != nil {
		return fmt.Errorf("config: invalid embed.base_url")
	}
	model := values["embed.model"]
	switch {
	case baseURL == "" && model != "":
		return fmt.Errorf("config: invalid embed.base_url")
	case baseURL != "" && model == "":
		return fmt.Errorf("config: invalid embed.model")
	}
	cfg.EmbedBaseURL, cfg.EmbedModel = baseURL, model
	label := values["embed.endpoint_label"]
	if label == "" || strings.ContainsFunc(label, func(r rune) bool { return !strings.ContainsRune(labelChars, r) }) {
		return fmt.Errorf("config: invalid embed.endpoint_label")
	}
	cfg.EmbedEndpointLabel = label
	ints := []struct {
		key      string
		min, max int64
		dst      *int
	}{
		{"embed.batch_size", 1, maxEmbedBatchSize, &cfg.EmbedBatchSize},
		{"embed.concurrency", 1, maxEmbedConcurrency, &cfg.EmbedConcurrency},
		{"embed.max_retries", 0, maxEmbedRetries, &cfg.EmbedMaxRetries},
		{"embed.max_input_tokens", minEmbedInputTokens, maxEmbedInputTokens, &cfg.EmbedMaxInputTokens},
		{"embed.dimensions", int64(embedMinDimensions), int64(embedMaxDimensions), &cfg.EmbedDimensions},
	}
	for _, in := range ints {
		n, err := strconv.ParseInt(values[in.key], 10, 64)
		if err != nil || n < in.min || n > in.max {
			return fmt.Errorf("config: invalid %s", in.key)
		}
		*in.dst = int(n)
	}
	timeout, err := time.ParseDuration(values["embed.request_timeout"])
	if err != nil || timeout <= 0 || timeout > maxEmbedRequestTimeout {
		return fmt.Errorf("config: invalid embed.request_timeout")
	}
	cfg.EmbedRequestTimeout = timeout
	instruction := values["embed.query_instruction"]
	if strings.TrimSpace(instruction) == "" || strings.ContainsAny(instruction, "\r\n") {
		return fmt.Errorf("config: invalid embed.query_instruction")
	}
	cfg.EmbedQueryInstruction = instruction
	return nil
}

// unwrapPath drops the *PathError wrapper so the message names the path once.
func unwrapPath(err error) error {
	if pe := (*os.PathError)(nil); errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// parseYAML returns the dotted keys present in data. Errors name the key and
// never include its value.
type yamlParsed struct {
	values map[string]string
	models ModelsConfig
}

func parseYAML(data []byte) (yamlParsed, error) {
	values := map[string]string{}
	var models ModelsConfig
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return yamlParsed{values: values}, nil
	}
	var docs []yaml.Node
	if err := yaml.Load(data, &docs, yaml.WithAllDocuments(), yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
		return yamlParsed{}, fmt.Errorf("config: parse: %w", err)
	}
	if len(docs) == 0 {
		return yamlParsed{values: values}, nil
	}
	if len(docs) > 1 {
		return yamlParsed{}, fmt.Errorf("config: expected one YAML document")
	}
	root := &docs[0]
	if root.Kind == yaml.DocumentNode && len(root.Content) == 1 {
		root = root.Content[0]
	}
	if isNull(root) {
		return yamlParsed{values: values}, nil
	}
	if root.Kind != yaml.MappingNode {
		return yamlParsed{}, fmt.Errorf("config: top level must be a mapping")
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		section, body := root.Content[i].Value, root.Content[i+1]
		if seen[section] {
			return yamlParsed{}, fmt.Errorf("config: duplicate key %q", section)
		}
		seen[section] = true
		if secretSections[section] {
			return yamlParsed{}, fmt.Errorf("config: secret key %q is not allowed in YAML", section)
		}
		keys, ok := allowed[section]
		if !ok {
			return yamlParsed{}, fmt.Errorf("config: unknown key %q", section)
		}
		if section == "models" {
			var err error
			models, err = parseModelsSection(body)
			if err != nil {
				return yamlParsed{}, err
			}
			continue
		}
		if isNull(body) {
			continue
		}
		if body.Kind != yaml.MappingNode {
			return yamlParsed{}, fmt.Errorf("config: invalid %s", section)
		}
		for j := 0; j+1 < len(body.Content); j += 2 {
			name, value := body.Content[j].Value, body.Content[j+1]
			key := section + "." + name
			if secretKeys[key] {
				return yamlParsed{}, fmt.Errorf("config: secret key %q is not allowed in YAML", key)
			}
			if !slices.Contains(keys, name) {
				return yamlParsed{}, fmt.Errorf("config: unknown key %q", key)
			}
			if _, dup := values[key]; dup {
				return yamlParsed{}, fmt.Errorf("config: duplicate key %q", key)
			}
			if value.Kind != yaml.ScalarNode || isNull(value) {
				return yamlParsed{}, fmt.Errorf("config: invalid %s", key)
			}
			values[key] = value.Value
		}
	}
	return yamlParsed{values: values, models: models}, nil
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}
