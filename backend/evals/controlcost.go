// Cost estimation for control commands.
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
	Calls          int     `json:"calls"`
	Basis          string  `json:"basis"`
	TotalUSD       float64 `json:"total_usd"`
	InputChars     int     `json:"input_chars"`
	SecondsPerItem float64 `json:"seconds_per_item,omitempty"`
	BasisSeconds   string  `json:"basis_seconds,omitempty"`
	// Items is how many items the run will judge, which is what the measured duration
	// is per. Calls includes the reading calls, so it is larger than Items.
	Items int `json:"items,omitempty"`
}

func (c CostBasis) ProjectTime(from ControlResults) CostBasis {
	if from.SecondsPerCall <= 0 || c.Items <= 0 {
		return c
	}
	c.SecondsPerItem = from.SecondsPerCall
	c.BasisSeconds = fmt.Sprintf("%.0fs per judged item, measured on label %q",
		from.SecondsPerCall, from.Label)
	return c
}

// Hours is the projected wall clock, or zero when nothing measured it.
func (c CostBasis) Hours() float64 {
	if c.SecondsPerItem <= 0 || c.Items <= 0 {
		return 0
	}
	return float64(c.Items) * c.SecondsPerItem / 3600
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

// EstimateControlsJudge prices a judged controls run: every item, every repeat, with
// every judge vote counted on each call the runner makes.
func EstimateControlsJudge(prices model.PriceTable, provider, name string, items, reps, inputCharsPerItem, readingDims, votes int) CostBasis {
	if votes < 1 {
		votes = 1
	}
	callsPerItem := (1 + readingDims) * votes
	calls := items * reps * callsPerItem
	total := EstimateJudgeOne(prices, provider, name, inputCharsPerItem, readingDims) * float64(items*reps*votes)
	return CostBasis{
		Calls: calls,
		Basis: fmt.Sprintf("%d item(s) × %d repeat(s), main call%s × %d judge vote(s)",
			items, reps, readingSuffix(readingDims), votes),
		TotalUSD:   total,
		InputChars: inputCharsPerItem,
		Items:      items * reps,
	}
}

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
