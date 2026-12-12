package model

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/compat_oai"
	"github.com/openai/openai-go/option"
)

// GenkitBackend calls one OpenAI-compatible endpoint through Genkit.
type GenkitBackend struct {
	g        *genkit.Genkit
	provider string
}

// NewGenkitBackend wires compat_oai against baseURL.
func NewGenkitBackend(ctx context.Context, provider, baseURL, apiKey string) *GenkitBackend {
	plugin := &compat_oai.OpenAICompatible{
		Provider: provider,
		APIKey:   apiKey,
		BaseURL:  baseURL,
		Opts:     []option.RequestOption{option.WithMaxRetries(0)},
	}
	g := genkit.Init(ctx, genkit.WithPlugins(plugin))
	return &GenkitBackend{g: g, provider: provider}
}

// Generate calls the configured model id under this provider prefix.
func (b *GenkitBackend) Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error) {
	resp, err := genkit.Generate(ctx, b.g, b.opts(modelID, req)...)
	if err != nil {
		return GenerateResponse{}, err
	}
	return b.toResponse(resp, modelID), nil
}

// Stream returns incremental tokens via the Genkit streaming callback.
func (b *GenkitBackend) Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error) {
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
	// One config map: the provider takes these as sibling fields of the completion body,
	// and two WithConfig calls would leave whichever ran last.
	config := map[string]any{}
	if req.MaxTokens > 0 {
		config["max_tokens"] = req.MaxTokens
	}
	if req.ReasoningEffort != "" {
		// `reasoning_effort`, not DeepSeek's own `thinking: {type}`. Genkit validates the
		// config against OpenAI's declared schema and rejects an unknown key outright
		// ("Additional property thinking is not allowed"), and the pass-through
		// `RequestConfig.Extra` is not in that schema either. `reasoning_effort` is
		// declared, so it validates, and DeepSeek honours it: measured on deepseek-flash,
		// the same prompt spent 171 reasoning tokens at `high` and 55 at `low`.
		config["reasoning_effort"] = string(req.ReasoningEffort)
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

// ErrStreamAfterToken is returned when a stream fails after output started.
var ErrStreamAfterToken = errors.New("model: stream failed after first token")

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
