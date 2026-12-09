package model

import (
	"context"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// RawBackend calls OpenAI-compatible HTTP with openai-go v3.
type RawBackend struct {
	client   openai.Client
	provider string
}

// NewRawBackend dials baseURL with a provider label.
func NewRawBackend(provider, baseURL, apiKey string) *RawBackend {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(baseURL),
		option.WithMaxRetries(0),
	)
	return &RawBackend{client: client, provider: provider}
}

// Generate runs a chat completion.
func (b *RawBackend) Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error) {
	params := openai.ChatCompletionNewParams{
		Model:    modelID,
		Messages: toOpenAIMessages(req.Messages),
	}
	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}
	applySampling(&params, req)
	resp, err := b.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return GenerateResponse{}, err
	}
	return b.toResponse(resp, modelID), nil
}

// applySampling copies the optional sampling controls onto a request.
//
// One function for both call paths so Generate and Stream cannot diverge: a temperature
// applied to the blocking call and forgotten on the streaming one would make the same job
// behave differently depending on which path ran.
func applySampling(params *openai.ChatCompletionNewParams, req GenerateRequest) {
	if req.Temperature != nil {
		params.Temperature = openai.Float(*req.Temperature)
	}
	if req.Seed != nil {
		params.Seed = openai.Int(*req.Seed)
	}
}

// Stream collects SSE chunks from the v3 client.
func (b *RawBackend) Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error) {
	params := openai.ChatCompletionNewParams{
		Model:    modelID,
		Messages: toOpenAIMessages(req.Messages),
	}
	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}
	applySampling(&params, req)
	stream := b.client.Chat.Completions.NewStreaming(ctx, params)
	var tokens []string
	var acc openai.ChatCompletionAccumulator
	for stream.Next() {
		chunk := stream.Current()
		acc.AddChunk(chunk)
		if t := chunk.Choices[0].Delta.Content; t != "" {
			tokens = append(tokens, t)
		}
	}
	if err := stream.Err(); err != nil {
		if len(tokens) > 0 {
			return nil, ErrStreamAfterToken
		}
		return nil, err
	}
	out := GenerateResponse{
		Text:     acc.Choices[0].Message.Content,
		Provider: b.provider,
		Model:    modelID,
	}
	if u := acc.Usage; u.PromptTokens+u.CompletionTokens > 0 {
		out.Usage.InputTokens = int(u.PromptTokens)
		out.Usage.OutputTokens = int(u.CompletionTokens)
	}
	return &bufferedStream{tokens: tokens, final: out}, nil
}

func (b *RawBackend) toResponse(resp *openai.ChatCompletion, modelID string) GenerateResponse {
	text := ""
	if len(resp.Choices) > 0 {
		text = resp.Choices[0].Message.Content
	}
	usage := Usage{}
	if u := resp.Usage; u.PromptTokens+u.CompletionTokens > 0 {
		usage.InputTokens = int(u.PromptTokens)
		usage.OutputTokens = int(u.CompletionTokens)
	}
	reason := ""
	if len(resp.Choices) > 0 {
		reason = resp.Choices[0].FinishReason
	}
	return GenerateResponse{
		Text: text, Usage: usage, Provider: b.provider, Model: modelID, FinishReason: reason,
	}
}

func toOpenAIMessages(msgs []Message) []openai.ChatCompletionMessageParamUnion {
	out := make([]openai.ChatCompletionMessageParamUnion, 0, len(msgs))
	for _, m := range msgs {
		switch strings.ToLower(m.Role) {
		case "system":
			out = append(out, openai.SystemMessage(m.Content))
		case "assistant":
			out = append(out, openai.AssistantMessage(m.Content))
		default:
			out = append(out, openai.UserMessage(m.Content))
		}
	}
	return out
}
