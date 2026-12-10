// Cost estimation for control commands.
//
// A dry-run that guesses a few cents and then spends a dollar is worse than no
// dry-run: the operator approves the small number. These constants come from tokens
// actually billed, divided by characters actually sent, so the estimate is a
// measurement carried forward rather than a round figure.
package evals

import (
	"fmt"

	"github.com/commoddity/tributary/backend/model"
)

const (
	// charsPerToken is the measured ratio on the judge prompts that ran. Dividing
	// characters by it estimates input tokens without a tokeniser, and the judge
	// prompt dominates the input on every call here.
	charsPerToken = 3.6
	// mainJudgeOutput and mainJudgeReasoning are measured per-call medians on
	// stored research judgements: 760 output and 17,400 reasoning tokens, rounded
	// up so the estimate errs towards refusing a run rather than overshooting.
	mainJudgeOutput    = 800
	mainJudgeReasoning = 17_500
	// readingOutput and readingReasoning: one dimension per call, less to say and
	// less to work through than the full rubric.
	readingOutput    = 800
	readingReasoning = 15_000
	// generatorOutput and generatorReasoning: a whole report rewritten, and the
	// rewrite is roughly as long as what it replaces.
	generatorOutput    = 800
	generatorReasoning = 15_000
)

// CostBasis says what an estimate assumed, so the number is never read as measured.
type CostBasis struct {
	Calls      int     `json:"calls"`
	Basis      string  `json:"basis"`
	TotalUSD   float64 `json:"total_usd"`
	InputChars int     `json:"input_chars"`
	// SecondsPerCall and the projection below are set only when a previous label
	// recorded how long a judged item took. A cost estimate is not a time estimate:
	// 312 judge calls were once approved on a 43s/call figure taken from generation
	// calls and took 69s each, which is the difference between one hour and seven.
	SecondsPerCall float64 `json:"seconds_per_call,omitempty"`
	BasisSeconds   string  `json:"basis_seconds,omitempty"`
}

// ProjectTime fills the time basis from a previously measured label.
//
// It reports nothing when no label has recorded its duration, rather than guessing:
// an invented hours figure would be exactly the mistake this field exists to prevent.
func (c CostBasis) ProjectTime(from ControlResults) CostBasis {
	if from.SecondsPerCall <= 0 || c.Calls <= 0 {
		return c
	}
	c.SecondsPerCall = from.SecondsPerCall
	c.BasisSeconds = fmt.Sprintf("%.0fs per judged item, measured on label %q",
		from.SecondsPerCall, from.Label)
	return c
}

// Hours is the projected wall clock, or zero when nothing measured it.
func (c CostBasis) Hours() float64 {
	if c.SecondsPerCall <= 0 || c.Calls <= 0 {
		return 0
	}
	return float64(c.Calls) * c.SecondsPerCall / 3600
}

// EstimateJudgeOne prices one judged item: the main call plus, when the rubric has
// separate reading calls, one per reading dimension.
func EstimateJudgeOne(prices model.PriceTable, provider, name string, inputChars, readingDims int) float64 {
	input := float64(inputChars) / charsPerToken
	usage := model.Usage{InputTokens: int(input), OutputTokens: mainJudgeOutput, ReasoningTokens: mainJudgeReasoning}
	total := usage.WithCost(prices, provider, name).USD
	for i := 0; i < readingDims; i++ {
		u := model.Usage{InputTokens: int(input), OutputTokens: readingOutput, ReasoningTokens: readingReasoning}
		total += u.WithCost(prices, provider, name).USD
	}
	return total
}

// EstimateControlsJudge prices a judged controls run: every item, every repeat.
//
// inputCharsPerItem is one item's rendered prompt, not the whole set: the figure is
// priced per call and then multiplied by the number of calls, so passing a set total
// would multiply it by the item count again.
// readingDims is zero until the reading dimensions have their own calls.
func EstimateControlsJudge(prices model.PriceTable, provider, name string, items, reps, inputCharsPerItem, readingDims int) CostBasis {
	calls := items * reps
	total := EstimateJudgeOne(prices, provider, name, inputCharsPerItem, readingDims) * float64(calls)
	return CostBasis{
		Calls:      calls,
		Basis:      fmt.Sprintf("%d item(s) × %d repeat(s), main call%s", items, reps, readingSuffix(readingDims)),
		TotalUSD:   total,
		InputChars: inputCharsPerItem,
	}
}

// EstimateGenerate prices the model-written controls: one call per original per
// generated transform, with no retry allowance, so a broken rewrite shows as a skip
// rather than an approved bill.
//
// inputCharsPerItem is one original's blocks, for the same reason as above.
func EstimateGenerate(prices model.PriceTable, provider, name string, originals, transforms, inputCharsPerItem int) CostBasis {
	calls := originals * transforms
	in := float64(inputCharsPerItem) / charsPerToken
	usage := model.Usage{InputTokens: int(in), OutputTokens: generatorOutput, ReasoningTokens: generatorReasoning}
	return CostBasis{
		Calls:      calls,
		Basis:      fmt.Sprintf("%d original(s) × %d generated transform(s); no retry allowance", originals, transforms),
		TotalUSD:   float64(calls) * usage.WithCost(prices, provider, name).USD,
		InputChars: inputCharsPerItem,
	}
}

// PerItemChars converts a set's total prompt characters into one item's average.
//
// Every estimate is priced per call, so a total passed straight in is multiplied by
// the item count a second time. Measured: that turned a $0.07 estimate into $1.02.
func PerItemChars(total, items int) int {
	if items <= 0 {
		return 0
	}
	return total / items
}

func readingSuffix(readingDims int) string {
	if readingDims <= 0 {
		return ""
	}
	return fmt.Sprintf(" plus %d reading call(s)", readingDims)
}

// DescribeCost renders one estimate for a dry-run line.
func DescribeCost(c CostBasis) string {
	line := fmt.Sprintf("%d call(s), about $%.4f (%s)", c.Calls, c.TotalUSD, c.Basis)
	if h := c.Hours(); h > 0 {
		line += fmt.Sprintf("\n            about %.1f hour(s) of wall clock (%s)", h, c.BasisSeconds)
	} else {
		line += "\n            wall clock unknown: no stored label has measured it yet"
	}
	return line
}
