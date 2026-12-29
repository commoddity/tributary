package model

import (
	"context"
	"strings"
	"sync"
	"unicode"
)

type fallbackHoldKey struct{}

// FallbackHold keeps a research job on the fallback hop after a sensitive refusal,
// for as long as a later prompt still carries the held question's terms.
type FallbackHold struct {
	mu       sync.Mutex
	Question string
	Pinned   bool
	Reason   string
}

// The route reasons a pinned or failed-over call carries onto its ledger row.
const (
	TriggerReason       = "trigger"
	PinReason           = "pin"
	RefusalReason       = "refusal"
	ProviderErrorReason = "provider_error"
)

// WithFallbackHold returns ctx carrying hold.
func WithFallbackHold(ctx context.Context, hold *FallbackHold) context.Context {
	if hold == nil {
		return ctx
	}
	return context.WithValue(ctx, fallbackHoldKey{}, hold)
}

// FallbackHoldFromContext returns the hold carried by ctx, or nil.
func FallbackHoldFromContext(ctx context.Context) *FallbackHold {
	hold, _ := ctx.Value(fallbackHoldKey{}).(*FallbackHold)
	return hold
}

// Pin records that a sensitive refusal moved this job onto the fallback hop.
func (h *FallbackHold) Pin() {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.Pinned = true
	if h.Reason == "" {
		h.Reason = RefusalReason
	}
	h.mu.Unlock()
}

// RouteReason names why the hold pinned the job, PinReason when it pinned with no
// recorded reason and empty when it never pinned.
func (h *FallbackHold) RouteReason() string {
	if h == nil {
		return ""
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Reason != "" {
		return h.Reason
	}
	if h.Pinned {
		return PinReason
	}
	return ""
}

// IsPinned reports whether a sensitive refusal has already moved this job.
func (h *FallbackHold) IsPinned() bool {
	if h == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Pinned
}

// SkipPrimary reports whether this call should start on the fallback hop.
func (h *FallbackHold) SkipPrimary(req GenerateRequest) bool {
	if h == nil {
		return false
	}
	h.mu.Lock()
	pinned := h.Pinned
	question := h.Question
	h.mu.Unlock()
	return pinned && FallbackTermsRemain(question, requestText(req))
}

// FallbackTermsRemain reports whether text still carries any distinctive term
// from the held question.
func FallbackTermsRemain(question, text string) bool {
	terms := FallbackTerms(question)
	if len(terms) == 0 {
		held := strings.ToLower(strings.TrimSpace(question))
		return held != "" && strings.Contains(strings.ToLower(text), held)
	}
	lower := strings.ToLower(text)
	for _, term := range terms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

// FallbackTerms are the distinctive words of a held question.
func FallbackTerms(question string) []string {
	fields := strings.FieldsFunc(strings.ToLower(question), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if len([]rune(field)) < 3 || fallbackStop[field] || seen[field] {
			continue
		}
		seen[field] = true
		out = append(out, field)
	}
	return out
}

func requestText(req GenerateRequest) string {
	var b strings.Builder
	for _, msg := range req.Messages {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(msg.Content)
	}
	return b.String()
}

var fallbackStop = map[string]bool{
	"the": true, "and": true, "for": true, "how": true, "does": true, "did": true,
	"what": true, "when": true, "where": true, "which": true, "who": true, "why": true,
	"with": true, "from": true, "that": true, "this": true, "into": true, "about": true,
	"are": true, "was": true, "were": true, "been": true, "have": true, "has": true,
	"had": true, "not": true, "but": true, "its": true, "their": true, "them": true,
	"they": true, "you": true, "your": true, "our": true, "can": true, "could": true,
	"would": true, "should": true, "will": true, "may": true, "might": true,
}
