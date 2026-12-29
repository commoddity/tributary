package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/config"
)

var _ Model = (*Chain)(nil)
var _ Stream = (*chainStream)(nil)

const minAnswerRunes = 16

// Hop is one chain entry.
type Hop struct {
	Provider       string
	Model          string
	Caller         Caller
	Limit          *ProviderLimiter
	ProviderKind   string
	ProviderConfig config.ProviderConfig
	SubjectKey     bool
	envCaller      Caller
}

// Chain tries ordered hops per role.
type Chain struct {
	Chat           []Hop
	Utility        []Hop
	Judge          []Hop
	Recorder       UsageRecorder
	Refusal        *RefusalDetector
	resolver       ProviderKeyResolver
	minAnswerRunes int
}

func (c *Chain) hopCaller(ctx context.Context, hop Hop) (Caller, error) {
	if !hop.SubjectKey {
		return hop.Caller, nil
	}
	subject := SubjectFromContext(ctx)
	if subject == "" || IsSubjectless(ctx) {
		if hop.envCaller != nil {
			return hop.envCaller, nil
		}
		return nil, ErrNotConfigured
	}
	if c.resolver == nil {
		return nil, MissingSubjectKey(hop.Provider)
	}
	key, err := c.resolver.ResolveProviderKey(ctx, hop.Provider)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(key) == "" {
		return nil, MissingSubjectKey(hop.Provider)
	}
	return newCaller(ctx, hop.Provider, hop.ProviderConfig, key)
}

// Generate walks the chain for req.Role.
func (c *Chain) Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	hops, offset := c.hopsFor(ctx, req)
	if len(hops) == 0 {
		return GenerateResponse{}, ErrNotConfigured
	}
	started := time.Now().UTC()
	var lastErr error
	for i, hop := range hops {
		caller, cerr := c.hopCaller(ctx, hop)
		if cerr != nil {
			if errors.Is(cerr, ErrSubjectKeyMissing) {
				return GenerateResponse{}, cerr
			}
			lastErr = cerr
			continue
		}
		if hop.Limit != nil {
			if err := hop.Limit.Acquire(ctx); err != nil {
				lastErr = err
				continue
			}
		}
		resp, err := c.callGenerate(ctx, hop, caller, req)
		if hop.Limit != nil {
			hop.Limit.Release()
		}
		fail, why := c.shouldFailover(ctx, req, resp, err)
		if fail {
			c.noteSensitiveFailover(ctx, resp, err, why)
			if err != nil {
				lastErr = err
			} else {
				lastErr = why
			}
			continue
		}
		c.record(ctx, req.Role, resp, req, started)
		resp.ProviderFallback = offset+i > 0
		return resp, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return GenerateResponse{}, fmt.Errorf("%w: %w", ErrAllProvidersFailed, lastErr)
}

// Stream applies failover only before the first token.
func (c *Chain) Stream(ctx context.Context, req GenerateRequest) (Stream, error) {
	hops, offset := c.hopsFor(ctx, req)
	if len(hops) == 0 {
		return nil, ErrNotConfigured
	}
	started := time.Now().UTC()
	var lastErr error
	for i, hop := range hops {
		caller, cerr := c.hopCaller(ctx, hop)
		if cerr != nil {
			if errors.Is(cerr, ErrSubjectKeyMissing) {
				return nil, cerr
			}
			lastErr = cerr
			continue
		}
		if hop.Limit != nil {
			if err := hop.Limit.Acquire(ctx); err != nil {
				lastErr = err
				continue
			}
		}
		stream, err := c.callStream(ctx, hop, caller, req)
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
			c.noteSensitiveFailover(ctx, peek, err, why)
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
			chain: c, role: req.Role, providerFallback: offset+i > 0, started: started,
		}
		return wrapped, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return nil, fmt.Errorf("%w: %w", ErrAllProvidersFailed, lastErr)
}

func (c *Chain) hops(role Role) []Hop {
	switch role {
	case RoleUtility:
		return c.Utility
	case RoleJudge:
		if len(c.Judge) > 0 {
			return c.Judge
		}
		return c.Utility
	default:
		return c.Chat
	}
}

func (c *Chain) hopsFor(ctx context.Context, req GenerateRequest) ([]Hop, int) {
	hops := c.hops(req.Role)
	hold := FallbackHoldFromContext(ctx)
	if hold != nil && hold.SkipPrimary(req) && len(hops) > 1 {
		return hops[1:], 1
	}
	return hops, 0
}

func (c *Chain) noteSensitiveFailover(ctx context.Context, resp GenerateResponse, err error, why error) {
	if !sensitiveFailover(resp, err, why) {
		return
	}
	if hold := FallbackHoldFromContext(ctx); hold != nil {
		hold.Pin()
	}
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
	if blockedFinish(resp.FinishReason) {
		return true, ErrRefused
	}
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

func blockedFinish(reason string) bool {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "blocked", "content_filter", "sensitive":
		return true
	}
	return false
}

func sensitiveFailover(resp GenerateResponse, err error, why error) bool {
	if blockedFinish(resp.FinishReason) {
		return true
	}
	return errors.Is(err, ErrRefused) || errors.Is(why, ErrRefused)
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
