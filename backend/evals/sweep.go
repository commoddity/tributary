// Sweeps: comparing several configurations in one report.
//
// A sweep multiplies spend by the number of variants and baselines, so the estimate
// is computed for the whole matrix before the first call and the cap is checked
// against that estimate. A cap that is only checked as the matrix runs would let an
// operator approve a figure and receive a bill four times larger.
package evals

import (
	"fmt"
	"sort"
)

// ComponentRef names one chat model a sweep may use.
type ComponentRef struct {
	Provider string
	Model    string
}

func (c ComponentRef) String() string { return c.Provider + "/" + c.Model }

// Variant is one configuration: a chat model, optionally a reranker.
type Variant struct {
	Name     string
	Provider string
	Model    string
	// Reranker is empty when the configured reranker is used unchanged.
	Reranker string
}

// SweepMatrix builds one variant per model and reranker pair.
//
// An empty reranker list means "the configured reranker", which is one variant per
// model rather than none. The order is the cross product in the order given, so a
// report describes the matrix the operator asked for rather than an arbitrary one.
func SweepMatrix(models []ComponentRef, rerankers []string) []Variant {
	if len(rerankers) == 0 {
		rerankers = []string{""}
	}
	out := make([]Variant, 0, len(models)*len(rerankers))
	for _, m := range models {
		for _, r := range rerankers {
			name := m.String()
			label := r
			if label == "" {
				label = "default"
			}
			out = append(out, Variant{
				Name:     name + "+" + label,
				Provider: m.Provider,
				Model:    m.Model,
				Reranker: r,
			})
		}
	}
	return out
}

// SweepRequest describes what an estimate is for.
type SweepRequest struct {
	Matrix    []Variant
	Baselines []Baseline
	Questions int
	// CostEach is the estimated cost of one question under one variant and one
	// baseline, in the units of the arm that dominates. A caller that measured it
	// says so in Basis; one that guessed says that instead.
	CostEach float64
	Basis    string
}

// SweepEstimate is the cost of a whole matrix before anything runs.
type SweepEstimate struct {
	// Cells is the number of question-baseline-variant runs.
	Cells int
	// TotalUSD is the whole matrix.
	TotalUSD float64
	// Basis records how CostEach was reached, because an estimate with no
	// provenance is a guess presented as a measurement.
	Basis string
	// PerBaseline is the matrix's cost split by baseline, so an operator can see
	// which arm is the expensive one and drop it.
	PerBaseline map[Baseline]float64
}

// researchCostFactor prices a research question against a grounded one.
//
// A research question runs a plan, a harvest and a write, and reads many passages;
// a grounded question is one retrieval and one generation. The factor is a named
// constant rather than a guess buried in arithmetic so a measured number can replace
// it.
const researchCostFactor = 8.0

// EstimateSweep prices a whole matrix.
func EstimateSweep(req SweepRequest) SweepEstimate {
	est := SweepEstimate{
		Basis:       req.Basis,
		PerBaseline: make(map[Baseline]float64, len(req.Baselines)),
	}
	if req.Questions < 0 {
		req.Questions = 0
	}
	variants := len(req.Matrix)
	if variants == 0 {
		// A run with no sweep still runs the configured model once.
		variants = 1
	}
	for _, b := range req.Baselines {
		cost := req.CostEach
		if cost < 0 {
			cost = 0
		}
		if b == BaselineResearch {
			cost *= researchCostFactor
		}
		subtotal := cost * float64(req.Questions) * float64(variants)
		est.PerBaseline[b] = subtotal
		est.TotalUSD += subtotal
		est.Cells += req.Questions * variants
	}
	return est
}

// WithinCap refuses an estimate above the cap before any call is made.
func (e SweepEstimate) WithinCap(capUSD float64) error {
	if capUSD <= 0 {
		return fmt.Errorf("evals: a sweep needs a positive cost cap")
	}
	if e.TotalUSD > capUSD {
		return fmt.Errorf(
			"evals: the matrix is estimated at $%.2f, above the $%.2f cap; lower the variants, the question set or the cap before running",
			e.TotalUSD, capUSD)
	}
	return nil
}

// SweepPlan records which cells ran and which were skipped, so a partial matrix
// cannot be reported as a whole one.
type SweepPlan struct {
	Variants  []Variant
	Baselines []Baseline
	Questions int
	cells     []SweepCell
}

// SweepCell is one variant and baseline pair's outcome.
type SweepCell struct {
	Variant   string   `json:"variant"`
	Baseline  Baseline `json:"baseline"`
	Ran       bool     `json:"ran"`
	Questions int      `json:"questions"`
	// Reason explains a skip: the cap, a provider failure, or an arm that cannot
	// score this baseline.
	Reason string `json:"reason,omitempty"`
}

// NewSweepPlan builds a plan with every cell unrun.
func NewSweepPlan(variants []Variant, baselines []Baseline, questions int) *SweepPlan {
	p := &SweepPlan{Variants: variants, Baselines: baselines, Questions: questions}
	for _, v := range variants {
		for _, b := range baselines {
			p.cells = append(p.cells, SweepCell{Variant: v.Name, Baseline: b, Questions: questions})
		}
	}
	return p
}

// MarkRun records a cell that completed.
func (p *SweepPlan) MarkRun(v Variant, b Baseline, questions int) {
	for i := range p.cells {
		if p.cells[i].Variant == v.Name && p.cells[i].Baseline == b {
			p.cells[i].Ran = true
			p.cells[i].Questions = questions
			p.cells[i].Reason = ""
			return
		}
	}
}

// MarkSkipped records a cell that did not run and why.
func (p *SweepPlan) MarkSkipped(v Variant, b Baseline, reason string) {
	for i := range p.cells {
		if p.cells[i].Variant == v.Name && p.cells[i].Baseline == b {
			p.cells[i].Ran = false
			p.cells[i].Reason = reason
			return
		}
	}
}

// Skipped returns the cells that did not run, sorted by variant then baseline, so a
// report's "not run" list is deterministic.
func (p *SweepPlan) Skipped() []SweepCell {
	out := make([]SweepCell, 0, len(p.cells))
	for _, c := range p.cells {
		if !c.Ran {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Variant != out[j].Variant {
			return out[i].Variant < out[j].Variant
		}
		return out[i].Baseline < out[j].Baseline
	})
	return out
}

// Complete reports whether every cell ran.
func (p *SweepPlan) Complete() bool {
	for _, c := range p.cells {
		if !c.Ran {
			return false
		}
	}
	return true
}
