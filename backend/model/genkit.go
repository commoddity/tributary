package model

import (
	"context"
	"io"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/compat_oai"
	"github.com/firebase/genkit/go/plugins/compat_oai/deepseek"
	"github.com/openai/openai-go/option"
)

var _ Stream = (*bufferedStream)(nil)
var _ Caller = (*GenkitBackend)(nil)

const deepseekProvider = "deepseek"

// GenkitBackend calls one OpenAI-compatible endpoint through Genkit.
type GenkitBackend struct {
	g               *genkit.Genkit
	provider        string
	camelCaseConfig bool
}

// NewGenkitBackend wires compat_oai against baseURL.
func NewGenkitBackend(ctx context.Context, provider, baseURL, apiKey string) *GenkitBackend {
	return NewGenkitBackendWithHeaders(ctx, provider, baseURL, apiKey, nil)
}

// NewGenkitBackendWithHeaders wires compat_oai and sends extra headers on every
// request, for a router that selects behaviour by header rather than by body field.
func NewGenkitBackendWithHeaders(ctx context.Context, provider, baseURL, apiKey string, headers map[string]string) *GenkitBackend {
	opts := []option.RequestOption{option.WithMaxRetries(0)}
	for name, value := range headers {
		opts = append(opts, option.WithHeader(name, value))
	}
	plugin := &compat_oai.OpenAICompatible{
		Provider: provider,
		APIKey:   apiKey,
		BaseURL:  baseURL,
		Opts:     opts,
	}
	g := genkit.Init(ctx, genkit.WithPlugins(plugin))
	return &GenkitBackend{g: g, provider: provider}
}

// NewDeepSeekBackend wires Genkit's DeepSeek plugin, the only one whose config carries the
// thinking switch. baseURL and apiKey ride in Opts, which the plugin applies after its own
// defaults, so a proxy endpoint needs no code change.
func NewDeepSeekBackend(ctx context.Context, baseURL, apiKey string) *GenkitBackend {
	opts := []option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(0)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	plugin := &deepseek.DeepSeek{APIKey: apiKey, Opts: opts}
	g := genkit.Init(ctx, genkit.WithPlugins(plugin))
	return &GenkitBackend{g: g, provider: deepseekProvider, camelCaseConfig: true}
}

func deepseekConfig(req GenerateRequest) *deepseek.ChatConfig {
	config := &deepseek.ChatConfig{}
	if req.MaxTokens > 0 {
		config.MaxOutputTokens = req.MaxTokens
	}
	if req.Temperature != nil {
		config.Temperature = req.Temperature
	}
	if req.Seed != nil {
		if config.Extra == nil {
			config.Extra = map[string]any{}
		}
		config.Extra["seed"] = *req.Seed
	}
	if req.ReasoningEffort != "" {
		config.ReasoningEffort = deepseek.ReasoningEffort(req.ReasoningEffort)
	}
	if req.NoThinking {
		config.Thinking = &deepseek.ThinkingConfig{Type: deepseek.ThinkingTypeDisabled}
	}
	if config.MaxOutputTokens == 0 && config.Temperature == nil && len(config.Extra) == 0 &&
		config.ReasoningEffort == "" && config.Thinking == nil {
		return nil
	}
	return config
}

// Generate calls the configured model id under this provider prefix.
func (b *GenkitBackend) Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error) {
	ctx, cancel := withCallTimeout(ctx)
	defer cancel()
	resp, err := genkit.Generate(ctx, b.g, b.opts(modelID, req)...)
	if err != nil {
		return GenerateResponse{}, err
	}
	return b.toResponse(resp, modelID), nil
}

// Stream returns incremental tokens via the Genkit streaming callback.
func (b *GenkitBackend) Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error) {
	ctx, cancel := withCallTimeout(ctx)
	defer cancel()
	var tokens []string
	opts := b.opts(modelID, req)
	opts = append(opts, ai.WithStreaming(func(_ context.Context, chunk *ai.ModelResponseChunk) error {
		if t := chunk.Text(); t != "" {
			tokens = append(tokens, t)
		}
		return nil
	}))
	resp, err := genkit.Generate(ctx, b.g, opts...)
	if err != nil {
		return nil, err
	}
	out := b.toResponse(resp, modelID)
	return &bufferedStream{tokens: tokens, final: out}, nil
}

func (b *GenkitBackend) opts(modelID string, req GenerateRequest) []ai.GenerateOption {
	opts := []ai.GenerateOption{
		ai.WithModelName(b.provider + "/" + modelID),
		ai.WithMessages(toAIMessages(req.Messages)...),
	}
	if b.camelCaseConfig {
		if config := deepseekConfig(req); config != nil {
			opts = append(opts, ai.WithConfig(config))
		}
		return opts
	}
	config := map[string]any{}
	if req.MaxTokens > 0 {
		config["max_tokens"] = req.MaxTokens
	}
	switch {
	case req.NoThinking:
		config["reasoning_effort"] = "none"
	case req.ReasoningEffort != "":
		config["reasoning_effort"] = string(req.ReasoningEffort)
	}
	if req.Temperature != nil {
		config["temperature"] = *req.Temperature
	}
	if req.Seed != nil {
		config["seed"] = *req.Seed
	}
	if len(config) > 0 {
		opts = append(opts, ai.WithConfig(config))
	}
	return opts
}

func (b *GenkitBackend) toResponse(resp *ai.ModelResponse, modelID string) GenerateResponse {
	usage := Usage{}
	if u := resp.TotalUsage; u != nil {
		usage.InputTokens = u.InputTokens
		usage.OutputTokens = u.OutputTokens
		usage.ReasoningTokens = u.ThoughtsTokens
		usage.CachedInputTokens = u.CachedContentTokens
	}
	reason := ""
	if fr := resp.FinishReason; fr != "" {
		reason = string(fr)
	}
	return GenerateResponse{
		Text:         resp.Text(),
		Usage:        usage,
		Provider:     b.provider,
		Model:        modelID,
		FinishReason: reason,
	}
}

func toAIMessages(msgs []Message) []*ai.Message {
	out := make([]*ai.Message, 0, len(msgs))
	for _, m := range msgs {
		part := ai.NewTextPart(m.Content)
		switch strings.ToLower(m.Role) {
		case "system":
			out = append(out, ai.NewSystemMessage(part))
		case "assistant":
			out = append(out, ai.NewModelMessage(part))
		default:
			out = append(out, ai.NewUserMessage(part))
		}
	}
	return out
}

// bufferedStream is a simple token iterator for genkit/raw completions.
type bufferedStream struct {
	tokens []string
	i      int
	final  GenerateResponse
}

func (s *bufferedStream) Next(context.Context) (string, error) {
	if s.i >= len(s.tokens) {
		return "", io.EOF
	}
	t := s.tokens[s.i]
	s.i++
	return t, nil
}

func (s *bufferedStream) Complete() GenerateResponse { return s.final }
