package model

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const maxRateLimitAttempts = 3

var rateLimitSleep = func(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// StatusError carries an HTTP status from a provider call.
type StatusError struct {
	Status int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("model: status %d", e.Status)
}

func rateLimited(err error) bool {
	if err == nil {
		return false
	}
	var se *StatusError
	if errors.As(err, &se) {
		return se.Status == http.StatusTooManyRequests
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") || strings.Contains(msg, "too many requests")
}

func rateLimitDelay(attempt int) time.Duration {
	const base = 200 * time.Millisecond
	d := base << attempt
	if d > 5*time.Second {
		return 5 * time.Second
	}
	return d
}

func (c *Chain) callGenerate(ctx context.Context, hop Hop, caller Caller, req GenerateRequest) (GenerateResponse, error) {
	var last error
	for attempt := 0; attempt < maxRateLimitAttempts; attempt++ {
		resp, err := caller.Generate(ctx, hop.Model, req)
		if err == nil || !rateLimited(err) {
			return resp, err
		}
		last = err
		if attempt+1 == maxRateLimitAttempts {
			break
		}
		if err := rateLimitSleep(ctx, rateLimitDelay(attempt)); err != nil {
			return GenerateResponse{}, err
		}
	}
	return GenerateResponse{}, last
}

func (c *Chain) callStream(ctx context.Context, hop Hop, caller Caller, req GenerateRequest) (Stream, error) {
	var last error
	for attempt := 0; attempt < maxRateLimitAttempts; attempt++ {
		stream, err := caller.Stream(ctx, hop.Model, req)
		if err == nil || !rateLimited(err) {
			return stream, err
		}
		last = err
		if attempt+1 == maxRateLimitAttempts {
			break
		}
		if err := rateLimitSleep(ctx, rateLimitDelay(attempt)); err != nil {
			return nil, err
		}
	}
	return nil, last
}
