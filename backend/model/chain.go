package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const minAnswerRunes = 16

// Hop is one chain entry.
type Hop struct {
	Provider string
	Model    string
	Caller   Caller
	Limit    *ProviderLimiter
}

// Chain tries ordered hops per role.
type Chain struct {
	Chat           []Hop
	Utility        []Hop
	Recorder       UsageRecorder
	Refusal        *RefusalDetector
	minAnswerRunes int
}

// Generate walks the chain for req.Role.
func (c *Chain) Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	hops := c.hops(req.Role)
	if len(hops) == 0 {
		return GenerateResponse{}, ErrNotConfigured
	}
	// Timed before the call, because a provider bills the rate in force when the
	// request arrives rather than when it finishes. A call that starts at 03:59 UTC
	// and runs for two minutes is a peak call for its whole length.
	started := time.Now().UTC()
	var lastErr error
	for i, hop := range hops {
		if hop.Limit != nil {
			if err := hop.Limit.Acquire(ctx); err != nil {
				lastErr = err
				continue
			}
		}
		resp, err := c.callGenerate(ctx, hop, req)
		if hop.Limit != nil {
			hop.Limit.Release()
		}
		fail, why := c.shouldFailover(ctx, req, resp, err)
		if fail {
			if err != nil {
				lastErr = err
			} else {
				lastErr = why
			}
			continue
		}
		c.record(ctx, req.Role, resp, req, started)
		resp.ProviderFallback = i > 0
		return resp, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return GenerateResponse{}, fmt.Errorf("%w: %v", ErrAllProvidersFailed, lastErr)
}

// Stream applies failover only before the first token.
func (c *Chain) Stream(ctx context.Context, req GenerateRequest) (Stream, error) {
	hops := c.hops(req.Role)
	if len(hops) == 0 {
		return nil, ErrNotConfigured
	}
	// Timed before the call, for the same reason as Generate: the rate in force when
	// the request arrives is the one billed.
	started := time.Now().UTC()
	var lastErr error
	for i, hop := range hops {
		if hop.Limit != nil {
			if err := hop.Limit.Acquire(ctx); err != nil {
				lastErr = err
				continue
			}
		}
		stream, err := c.callStream(ctx, hop, req)
		if err != nil {
			if hop.Limit != nil {
				hop.Limit.Release()
			}
			lastErr = err
			continue
		}
		first, err := stream.Next(ctx)
		peek := GenerateResponse{Text: first}
		if err != nil && errors.Is(err, io.EOF) {
			peek = stream.Complete()
			err = nil
		}
		fail, why := c.shouldFailover(ctx, req, peek, err)
		if fail {
			if hop.Limit != nil {
				hop.Limit.Release()
			}
			if err != nil {
				lastErr = err
			} else {
				lastErr = why
			}
			continue
		}
		if hop.Limit != nil {
			hop.Limit.Release()
		}
		wrapped := &chainStream{
			ctx: ctx, head: first, headErr: err, inner: stream,
			chain: c, role: req.Role, providerFallback: i > 0, started: started,
		}
		return wrapped, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return nil, fmt.Errorf("%w: %v", ErrAllProvidersFailed, lastErr)
}

func (c *Chain) hops(role Role) []Hop {
	if role == RoleUtility {
		return c.Utility
	}
	return c.Chat
}

func (c *Chain) minLen() int {
	if c.minAnswerRunes > 0 {
		return c.minAnswerRunes
	}
	return minAnswerRunes
}

func (c *Chain) shouldFailover(ctx context.Context, req GenerateRequest, resp GenerateResponse, err error) (bool, error) {
	if err != nil {
		return true, err
	}
	if len(resp.ToolCalls) > 0 {
		return false, nil
	}
	// A structured caller may legitimately answer with a few characters, so the
	// length floor is only a chat-answer guard. Its own parser decides whether
	// the shape is usable.
	if !req.AllowShort && len([]rune(strings.TrimSpace(resp.Text))) < c.minLen() {
		return true, fmt.Errorf("near-empty answer")
	}
	if c.Refusal != nil {
		ref, rerr := c.Refusal.Refused(ctx, resp.Text)
		if rerr != nil {
			return true, rerr
		}
		if ref {
			return true, ErrRefused
		}
	}
	return false, nil
}

func (c *Chain) record(ctx context.Context, role Role, resp GenerateResponse, req GenerateRequest, at time.Time) {
	if c.Recorder == nil {
		return
	}
	rec := UsageRecord{
		Usage:    resp.Usage,
		Provider: resp.Provider,
		Model:    resp.Model,
		Role:     role,
		At:       at,
	}
	if req.Extra != nil {
		if v, ok := req.Extra["prompt_version"].(string); ok {
			rec.PromptVersion = v
		}
	}
	_ = c.Recorder.Record(ctx, rec)
}

type chainStream struct {
	ctx              context.Context
	head             string
	headErr          error
	headOut          bool
	inner            Stream
	chain            *Chain
	role             Role
	providerFallback bool
	// started is when the request was made, which decides the price sheet.
	started time.Time
}

func (s *chainStream) Next(ctx context.Context) (string, error) {
	if !s.headOut {
		s.headOut = true
		if s.headErr != nil {
			return "", s.headErr
		}
		if s.head != "" {
			return s.head, nil
		}
	}
	tok, err := s.inner.Next(ctx)
	if err != nil && !errors.Is(err, context.Canceled) && s.head != "" {
		return "", ErrStreamAfterToken
	}
	return tok, err
}

func (s *chainStream) Complete() GenerateResponse {
	resp := s.inner.Complete()
	if s.head != "" && !strings.Contains(resp.Text, s.head) {
		resp.Text = s.head + resp.Text
	}
	resp.ProviderFallback = s.providerFallback
	s.chain.record(s.ctx, s.role, resp, GenerateRequest{Role: s.role}, s.started)
	return resp
}
