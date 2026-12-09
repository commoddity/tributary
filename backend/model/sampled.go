package model

import "context"

// sampled wraps a model and sets sampling controls on every request it forwards.
//
// This exists because one chain serves several callers. Setting a temperature on the chain
// itself would change the chat path too, and a research setting must not reach a caller it was
// not configured for. Wrapping gives the research service its own view of the same chain.
//
// A request that already carries a value keeps it: the wrapper fills a gap, it does not
// override a deliberate choice made by the caller or by a replay.
type sampled struct {
	inner       Model
	temperature *float64
	seed        *int64
}

// WithSampling returns a model that applies temperature and seed to every call. Both nil
// returns the inner model unchanged, so an unconfigured instance adds no indirection.
func WithSampling(inner Model, temperature *float64, seed *int64) Model {
	if inner == nil || (temperature == nil && seed == nil) {
		return inner
	}
	return &sampled{inner: inner, temperature: temperature, seed: seed}
}

func (s *sampled) Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	return s.inner.Generate(ctx, s.apply(req))
}

func (s *sampled) Stream(ctx context.Context, req GenerateRequest) (Stream, error) {
	return s.inner.Stream(ctx, s.apply(req))
}

func (s *sampled) apply(req GenerateRequest) GenerateRequest {
	if req.Temperature == nil {
		req.Temperature = s.temperature
	}
	if req.Seed == nil {
		req.Seed = s.seed
	}
	return req
}
