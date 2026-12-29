// Package usage meters model calls against a per-user daily limit and an
// instance-wide monthly spending cap.
package usage

import (
	"context"

	"github.com/commoddity/tributary/backend/model"
)

var _ Overrides = ConfigOverrides{}

// Estimator turns an assembled prompt into a cost estimate for a model call.
type Estimator struct {
	// Prices is the configured per-model price table. A missing row estimates
	// zero cost; the daily limit still applies.
	Prices model.PriceTable
	// MaxOutput is the output-token budget reserved up front.
	MaxOutput int
}

// bytesPerToken is the documented rough ratio for an English prompt. It only
// sizes a reservation and is never reported as a measurement.
const bytesPerToken = 4

// PromptTokens estimates the input tokens of a prompt from its byte length,
// with a minimum of one token for any non-empty prompt.
func PromptTokens(promptBytes int) int {
	if promptBytes <= 0 {
		return 0
	}
	tokens := promptBytes / bytesPerToken
	if promptBytes%bytesPerToken != 0 {
		tokens++
	}
	if tokens == 0 {
		tokens = 1
	}
	return tokens
}

// Estimate returns the USD to reserve for one answer: the estimated input
// tokens plus the full output budget, priced with the shared price table.
func (e Estimator) Estimate(promptBytes int, provider, modelID string) float64 {
	u := model.Usage{
		InputTokens:  PromptTokens(promptBytes),
		OutputTokens: max(e.MaxOutput, 0),
	}
	return u.WithCost(e.Prices, provider, modelID).USD
}

// Limits are one subject's effective daily limits.
type Limits struct {
	DailyQuick    int
	DailyResearch int
}

// Overrides resolves a subject's limits. A per-user override lives in the auth
// server; the implementation that reads it lands with the admin API, and the
// config-backed implementation ships now.
type Overrides interface {
	For(ctx context.Context, subject string) (Limits, error)
}

// ConfigOverrides returns the same configured limits for every subject.
type ConfigOverrides struct {
	Limits Limits
}

// For returns the configured limits.
func (c ConfigOverrides) For(context.Context, string) (Limits, error) { return c.Limits, nil }
