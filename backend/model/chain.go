package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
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
	mu             sync.RWMutex
	Chat           []Hop
	Utility        []Hop
	Judge          []Hop
	Recorder       UsageRecorder
	Refusal        *RefusalDetector
	resolver       ProviderKeyResolver
	minAnswerRunes int
	prices         PriceTable
}

// SetChatModel changes the chat and utility model while the server runs, keeping the
// fallback hop so a refusal still fails over. It refuses a model with no price row,
// because a call the ledger cannot price would bypass the monthly cap.
func (c *Chain) SetChatModel(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("model: a chat model is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.Chat) == 0 {
		return fmt.Errorf("model: this instance has no chat chain to change")
	}
	provider := c.Chat[0].Provider
	if _, priced := c.prices.Lookup(provider, name); !priced {
		return fmt.Errorf("model: %s/%s has no price row, so its spend could not be capped", provider, name)
	}
	c.Chat[0].Model = name
	if len(c.Utility) > 0 && c.Utility[0].Provider == provider {
		c.Utility[0].Model = name
	}
	return nil
}

// ChatHead returns the primary hop's provider and model.
func (c *Chain) ChatHead() (provider, model string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.Chat) == 0 {
		return "", ""
	}
	return c.Chat[0].Provider, c.Chat[0].Model
}

// SetInstanceKey replaces the instance key of the primary provider's hops while
// the server runs, keeping each hop's model and router strategy.
func (c *Chain) SetInstanceKey(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("model: a key is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.Chat) == 0 {
		return fmt.Errorf("model: this instance has no chat chain to change")
	}
	provider := c.Chat[0].Provider
	if c.Chat[0].SubjectKey {
		return fmt.Errorf("model: %s uses each reader's own key, so the instance holds none", provider)
	}
	var strategy Strategy
	if router, ok := c.Chat[0].Caller.(*OpenUncensored); ok {
		strategy = router.Strategy()
	}
	rebuild := func(hops []Hop) ([]Hop, error) {
		out := make([]Hop, len(hops))
		copy(out, hops)
		for i, hop := range out {
			if hop.Provider != provider || hop.SubjectKey {
				continue
			}
			caller, err := newCaller(ctx, hop.Provider, hop.ProviderConfig, key)
			if err != nil {
				return nil, err
			}
			if router, ok := caller.(*OpenUncensored); ok && strategy != "" {
				if err := router.SetStrategy(ctx, string(strategy)); err != nil {
					return nil, err
				}
			}
			out[i].Caller = caller
		}
		return out, nil
	}
	chat, err := rebuild(c.Chat)
	if err != nil {
		return err
	}
	util, err := rebuild(c.Utility)
	if err != nil {
		return err
	}
	judge, err := rebuild(c.Judge)
	if err != nil {
		return err
	}
	c.Chat, c.Utility, c.Judge = chat, util, judge
	return nil
}

// Routing reports the primary hop's router strategy and whether the primary
// provider is a router at all.
func (c *Chain) Routing() (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.Chat) == 0 {
		return "", false
	}
	router, ok := c.Chat[0].Caller.(*OpenUncensored)
	if !ok {
		return "", false
	}
	return string(router.Strategy()), true
}

// SetRouting changes the primary hop's router strategy while the server runs.
func (c *Chain) SetRouting(ctx context.Context, name string) error {
	c.mu.RLock()
	var router *OpenUncensored
	if len(c.Chat) > 0 {
		router, _ = c.Chat[0].Caller.(*OpenUncensored)
	}
	c.mu.RUnlock()
	if router == nil {
		return fmt.Errorf("model: the primary provider is not a router, so it has no strategy")
	}
	return router.SetStrategy(ctx, name)
}

// RoutingChoices lists the strategy names a router accepts, empty for a plain
// provider.
func (c *Chain) RoutingChoices() []string {
	if _, ok := c.Routing(); !ok {
		return nil
	}
	return Strategies()
}

// KeyLast4 reports the last four characters of the primary provider's key when
// the instance holds one, so a settings screen can show which key is in use.
func (c *Chain) KeyLast4() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.Chat) == 0 {
		return ""
	}
	if router, ok := c.Chat[0].Caller.(*OpenUncensored); ok {
		return router.KeyLast4()
	}
	return ""
}

// PricedChatModels lists models the primary provider may switch to at runtime.
func (c *Chain) PricedChatModels() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.Chat) == 0 {
		return nil
	}
	return c.prices.ModelsForProvider(c.Chat[0].Provider)
}

// ChatModels lists the chat chain's models in order, so a caller can show the
// primary and the fallback that follows it.
func (c *Chain) ChatModels() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.Chat))
	for _, hop := range c.Chat {
		out = append(out, hop.Model)
	}
	return out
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
	hops, reason := c.hopsFor(ctx, req)
	if len(hops) == 0 {
		return GenerateResponse{}, ErrNotConfigured
	}
	started := time.Now().UTC()
	var lastErr error
	for _, hop := range hops {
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
			if reason == "" {
				reason = failoverReason(resp, err, why)
			}
			if err != nil {
				lastErr = err
			} else {
				lastErr = why
			}
			continue
		}
		c.record(ctx, req.Role, resp, req, started, reason)
		resp.ProviderFallback = reason != ""
		return resp, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return GenerateResponse{}, fmt.Errorf("%w: %w", ErrAllProvidersFailed, lastErr)
}

func failoverReason(resp GenerateResponse, err, why error) string {
	if sensitiveFailover(resp, err, why) {
		return RefusalReason
	}
	return ProviderErrorReason
}

// Stream applies failover only before the first token.
func (c *Chain) Stream(ctx context.Context, req GenerateRequest) (Stream, error) {
	hops, reason := c.hopsFor(ctx, req)
	if len(hops) == 0 {
		return nil, ErrNotConfigured
	}
	started := time.Now().UTC()
	var lastErr error
	for _, hop := range hops {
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
			if reason == "" {
				reason = failoverReason(peek, err, why)
			}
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
			chain: c, role: req.Role, reason: reason, started: started,
		}
		return wrapped, nil
	}
	if lastErr == nil {
		lastErr = ErrAllProvidersFailed
	}
	return nil, fmt.Errorf("%w: %w", ErrAllProvidersFailed, lastErr)
}

func (c *Chain) hops(role Role) []Hop {
	c.mu.RLock()
	defer c.mu.RUnlock()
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

func (c *Chain) hopsFor(ctx context.Context, req GenerateRequest) ([]Hop, string) {
	hops := c.hops(req.Role)
	hold := FallbackHoldFromContext(ctx)
	if hold != nil && hold.SkipPrimary(req) && len(hops) > 1 {
		return hops[1:], hold.RouteReason()
	}
	return hops, ""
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

func (c *Chain) record(ctx context.Context, role Role, resp GenerateResponse, req GenerateRequest, at time.Time, reason string) {
	if c.Recorder == nil {
		return
	}
	rec := UsageRecord{
		Usage:       resp.Usage,
		Provider:    resp.Provider,
		Model:       resp.Model,
		Role:        role,
		RouteReason: reason,
		At:          at,
	}
	if req.Extra != nil {
		if v, ok := req.Extra["prompt_version"].(string); ok {
			rec.PromptVersion = v
		}
	}
	_ = c.Recorder.Record(ctx, rec)
}

type chainStream struct {
	ctx     context.Context
	head    string
	headErr error
	headOut bool
	inner   Stream
	chain   *Chain
	role    Role
	reason  string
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
	resp.ProviderFallback = s.reason != ""
	s.chain.record(s.ctx, s.role, resp, GenerateRequest{Role: s.role}, s.started, s.reason)
	return resp
}
