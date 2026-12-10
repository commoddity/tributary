// Prices and the window that applies to a call.
//
// A provider may charge one sheet at peak hours and a cheaper one outside them, and
// which sheet applies is decided per call from the provider's published windows. A
// rate resolved once at startup would price a run that straddles a boundary wrong, and
// the boundary is the operator's busiest hour of the day.
//
// Nothing here names a provider. The windows arrive as config, because they are the
// provider's terms rather than a property of this program: a provider may move its
// boundaries, and a run must be priced by the terms in force when the call was made.
package model

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/config"
)

// PriceTable maps provider/model ids to per-million token USD rates, and knows which
// window's sheet applies at a given hour.
//
// It is a struct rather than a bare map because the windows are part of the pricing
// terms, not a caller's concern: a cost function that took a map and a separate window
// list would let a caller pass the wrong pair, and the mistake would show up as a bill
// rather than an error.
type PriceTable struct {
	rates   map[string]config.PriceRow
	windows []config.PriceWindow
}

// Lookup returns one row, so a caller can ask whether a model is priced at all.
func (t PriceTable) Lookup(provider, name string) (config.PriceRow, bool) {
	row, ok := t.rates[Key(provider, name)]
	return row, ok
}

// Cost is computed spend for one Usage snapshot.
type Cost struct {
	USD float64
}

// Key returns the lookup key for a provider and model id.
func Key(provider, model string) string {
	return fmt.Sprintf("%s/%s", provider, model)
}

// SheetAt returns the rates in force at an instant for one model.
//
// The peak sheet is the row's own fields. A row with no OffPeak charges the same at
// every hour, which is what most providers do, so the peak/off-peak distinction costs
// nothing until a row asks for it.
func (t PriceTable) SheetAt(provider, name string, at time.Time) (config.PriceRates, bool) {
	row, ok := t.rates[Key(provider, name)]
	if !ok {
		return config.PriceRates{}, false
	}
	peak := config.PriceRates{
		InputPerMtok:       row.InputPerMtok,
		OutputPerMtok:      row.OutputPerMtok,
		ReasoningPerMtok:   row.ReasoningPerMtok,
		CachedInputPerMtok: row.CachedInputPerMtok,
	}
	if row.OffPeak == nil {
		return peak, true
	}
	if peakApplies(at, t.windows) {
		return peak, true
	}
	return *row.OffPeak, true
}

// WindowAt names the pricing window in force at an instant, for a report.
//
// A run that does not say which window it paid is a number a reader cannot check
// against their own bill: two runs of the same work can differ by a factor of two.
func (t PriceTable) WindowAt(at time.Time) string {
	if len(t.windows) == 0 {
		return "flat"
	}
	for _, w := range t.windows {
		if windowApplies(w, at) {
			return w.Name
		}
	}
	return "off-peak"
}

// WithWindows returns a table that resolves peak rates against these windows.
func (t PriceTable) WithWindows(windows []config.PriceWindow) PriceTable {
	out := PriceTable{rates: make(map[string]config.PriceRow, len(t.rates)), windows: windows}
	for k, v := range t.rates {
		out.rates[k] = v
	}
	return out
}

// ResolvedAt returns a flat table priced for one instant.
//
// Each row's peak fields are replaced by the sheet in force at `at`, and the window
// list is dropped, so a caller that prices with WithCost — which has no time of its
// own — gets the right answer. That matters for estimates: the dry run prints which
// window it is in, and an estimate priced at the other sheet would disagree with its
// own banner by a factor of two.
func (t PriceTable) ResolvedAt(at time.Time) PriceTable {
	out := PriceTable{rates: make(map[string]config.PriceRow, len(t.rates))}
	for key, row := range t.rates {
		rates, ok := t.SheetAt(row.Provider, row.Model, at)
		if !ok {
			out.rates[key] = row
			continue
		}
		out.rates[key] = config.PriceRow{
			Provider:           row.Provider,
			Model:              row.Model,
			InputPerMtok:       rates.InputPerMtok,
			OutputPerMtok:      rates.OutputPerMtok,
			ReasoningPerMtok:   rates.ReasoningPerMtok,
			CachedInputPerMtok: rates.CachedInputPerMtok,
		}
	}
	return out
}

// peakApplies reports whether any configured window covers this instant.
//
// The provider bills the rate in force when the request arrives, not when it finishes,
// so the caller passes the instant the call started.
func peakApplies(at time.Time, windows []config.PriceWindow) bool {
	for _, w := range windows {
		if windowApplies(w, at) {
			return true
		}
	}
	return false
}

func windowApplies(w config.PriceWindow, at time.Time) bool {
	utc := at.UTC()
	if len(w.Weekdays) > 0 {
		match := false
		for _, d := range w.Weekdays {
			if int(utc.Weekday()) == d {
				match = true
				break
			}
		}
		if !match {
			return false
		}
	}
	hour := utc.Hour()
	return hour >= w.StartHour && hour < w.EndHour
}

// WithCost prices a usage snapshot at the row's peak sheet.
//
// Prefer WithCostAt for anything whose time is known: a peak/off-peak row priced here
// is charged at its peak rate whatever hour the call actually ran.
func (u Usage) WithCost(table PriceTable, provider, model string) Cost {
	return u.WithCostAt(table, provider, model, time.Time{})
}

// WithCostAt prices a usage snapshot at the sheet in force at `at`.
//
// A zero time means "no time known", which prices at the peak sheet: a cap that
// over-reports stops a run early, while one that under-reports spends past it.
func (u Usage) WithCostAt(table PriceTable, provider, model string, at time.Time) Cost {
	row, ok := table.rates[Key(provider, model)]
	if !ok {
		return Cost{}
	}
	rates := config.PriceRates{
		InputPerMtok:       row.InputPerMtok,
		OutputPerMtok:      row.OutputPerMtok,
		ReasoningPerMtok:   row.ReasoningPerMtok,
		CachedInputPerMtok: row.CachedInputPerMtok,
	}
	if row.OffPeak != nil && !at.IsZero() && !peakApplies(at, table.windows) {
		rates = *row.OffPeak
	}
	million := 1_000_000.0
	usd := float64(u.InputTokens)*rates.InputPerMtok/million +
		float64(u.OutputTokens)*rates.OutputPerMtok/million +
		float64(u.ReasoningTokens)*rates.ReasoningPerMtok/million +
		float64(u.CachedInputTokens)*rates.CachedInputPerMtok/million
	return Cost{USD: usd}
}

// NewPriceTable builds a table from validated config rows.
func NewPriceTable(rows []config.PriceRow) PriceTable {
	out := PriceTable{rates: make(map[string]config.PriceRow, len(rows))}
	for _, row := range rows {
		out.rates[Key(row.Provider, row.Model)] = row
	}
	return out
}

// NewPriceTableWithWindows builds a table that resolves peak rates against these
// windows, which is how a config-driven run prices a call at the hour it was made.
func NewPriceTableWithWindows(rows []config.PriceRow, windows []config.PriceWindow) PriceTable {
	return NewPriceTable(rows).WithWindows(windows)
}

// NewPricesFromConfig builds the price table a run should use, windows included.
//
// Every caller that prices a model call goes through this, so a provider's peak and
// off-peak sheets are applied without the caller knowing the provider has them. A
// caller that used NewPriceTable directly would silently charge peak rates all day.
func NewPricesFromConfig(models config.ModelsConfig) PriceTable {
	return NewPriceTableWithWindows(models.Prices, models.PriceWindows)
}

// WindowNames lists the configured window names, for a report.
func (t PriceTable) WindowNames() []string {
	out := make([]string, 0, len(t.windows))
	for _, w := range t.windows {
		out = append(out, w.Name)
	}
	sort.Strings(out)
	return out
}

// DescribePrices renders the rate a run will use, for a dry run and a report header.
//
// It prints the window in force at the given instant beside the sheet, so an operator
// approving a cap knows which of two prices they are approving.
func (t PriceTable) DescribePrices(provider, name string, at time.Time) string {
	rates, ok := t.SheetAt(provider, name, at)
	if !ok {
		return "unpriced"
	}
	parts := []string{
		fmt.Sprintf("input $%g", rates.InputPerMtok),
		fmt.Sprintf("cached $%g", rates.CachedInputPerMtok),
		fmt.Sprintf("output $%g", rates.OutputPerMtok),
		fmt.Sprintf("reasoning $%g", rates.ReasoningPerMtok),
	}
	return fmt.Sprintf("%s/Mtok (%s, %s)", strings.Join(parts, ", "),
		t.WindowAt(at), at.UTC().Format("2006-01-02 15:04 MST"))
}
