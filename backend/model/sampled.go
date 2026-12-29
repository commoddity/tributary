package model

import "context"

var _ Model = (*sampled)(nil)

// sampled wraps a model and sets sampling controls on every request it forwards.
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
