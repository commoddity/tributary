package model

import "context"

// FakeCaller adapts Fake to Caller.
type FakeCaller struct{ Fake *Fake }

func (f FakeCaller) Generate(ctx context.Context, _ string, req GenerateRequest) (GenerateResponse, error) {
	return f.Fake.Generate(ctx, req)
}

func (f FakeCaller) Stream(ctx context.Context, _ string, req GenerateRequest) (Stream, error) {
	return f.Fake.Stream(ctx, req)
}

// Assert FakeCaller implements Caller.
var _ Caller = FakeCaller{}
