package model

import "context"

// Caller is one provider implementation behind the chain.
type Caller interface {
	Generate(ctx context.Context, modelID string, req GenerateRequest) (GenerateResponse, error)
	Stream(ctx context.Context, modelID string, req GenerateRequest) (Stream, error)
}
