// The admin balance routes: one user's reading and the instance account's.
package admin

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/commoddity/tributary/backend/balance"
	"github.com/commoddity/tributary/backend/database/store"
)

// BalanceReader reads one provider's remaining balance with that account's key.
type BalanceReader interface {
	Read(ctx context.Context, req balance.Request) (balance.Reading, error)
}

// BalanceStore keeps the readings the weekly delta is computed from.
type BalanceStore interface {
	Record(ctx context.Context, s store.BalanceSample) error
	Latest(ctx context.Context, provider, subject string) (store.BalanceSample, bool, error)
	Delta(ctx context.Context, provider, subject string, now time.Time) (store.BalanceDelta, error)
	LatestBySubject(ctx context.Context, provider string, subjects []string) (map[string]store.BalanceSample, error)
}

// BalanceAdapter adapts *store.Store to BalanceStore.
type BalanceAdapter struct{ Store *store.Store }

func (a BalanceAdapter) Record(ctx context.Context, s store.BalanceSample) error {
	return a.Store.RecordBalanceSample(ctx, s)
}

func (a BalanceAdapter) Latest(ctx context.Context, provider, subject string) (store.BalanceSample, bool, error) {
	return a.Store.LatestBalanceSample(ctx, provider, subject)
}

func (a BalanceAdapter) Delta(ctx context.Context, provider, subject string, now time.Time) (store.BalanceDelta, error) {
	return a.Store.WeeklyBalanceDelta(ctx, provider, subject, now)
}

func (a BalanceAdapter) LatestBySubject(ctx context.Context, provider string, subjects []string) (map[string]store.BalanceSample, error) {
	return a.Store.LatestBalanceBySubject(ctx, provider, subjects)
}

// KeyRevealer reveals a subject's stored key for one provider.
type KeyRevealer interface {
	RevealProviderKey(ctx context.Context, subject, provider string) (string, error)
}

// InstanceBalance is the account the instance itself spends from, which is one
// shared balance rather than a per-user one.
type InstanceBalance struct {
	Provider string
	Kind     string
	BaseURL  string
	Key      string
}

const instanceKeyNote = "calls use the instance key"

type balanceJSON struct {
	Provider      string   `json:"provider"`
	BalanceUSD    *float64 `json:"balance_usd,omitempty"`
	WeeklyDropUSD *float64 `json:"weekly_drop_usd,omitempty"`
	ReadAt        string   `json:"read_at,omitempty"`
	Note          string   `json:"note,omitempty"`
}

func (h *handler) getUserBalance(w http.ResponseWriter, r *http.Request) {
	if h.deps.Balance == nil || h.deps.Balances == nil {
		writeError(w, http.StatusServiceUnavailable, "balance_unavailable", "the balance reader is not configured")
		return
	}
	subject := r.PathValue("id")
	provider := h.deps.Instance.Provider
	key := ""
	if h.deps.Reveal != nil {
		revealed, err := h.deps.Reveal.RevealProviderKey(r.Context(), subject, provider)
		switch {
		case err == nil:
			key = revealed
		case errors.Is(err, store.ErrProviderKeyNotFound):
		default:
			h.internalError(w, r, "reveal_key", err)
			return
		}
	}
	note := ""
	if key == "" {
		key = h.deps.Instance.Key
		note = instanceKeyNote
	}
	if key == "" {
		writeError(w, http.StatusServiceUnavailable, "balance_unavailable", "no key can read this balance")
		return
	}
	reading, err := h.deps.Balance.Read(r.Context(), balance.Request{
		ProviderKind: h.deps.Instance.Kind, BaseURL: h.deps.Instance.BaseURL, Key: key,
	})
	if err != nil {
		h.log.InfoContext(r.Context(), "admin", "outcome", "error", "operation", "read_balance",
			"error_class", "provider")
		writeError(w, http.StatusBadGateway, "balance_unavailable", "the provider balance could not be read")
		return
	}
	if note == "" {
		_ = h.deps.Balances.Record(r.Context(), store.BalanceSample{
			Provider: provider, Subject: subject, RemainingUSD: reading.RemainingUSD,
			Source: "read", ReadAt: reading.At,
		})
	}
	writeJSON(w, http.StatusOK, h.balanceBody(r, provider, subject, reading, note))
}

func (h *handler) balanceBody(r *http.Request, provider, subject string, reading balance.Reading, note string) balanceJSON {
	body := balanceJSON{Provider: provider, Note: note}
	if note == "" {
		remaining := reading.RemainingUSD
		body.BalanceUSD = &remaining
		body.ReadAt = reading.At.UTC().Format(time.RFC3339)
	}
	delta, err := h.deps.Balances.Delta(r.Context(), provider, subject, time.Now().UTC())
	if err != nil {
		h.log.InfoContext(r.Context(), "admin", "outcome", "error", "operation", "balance_delta",
			"error_class", "internal")
		return body
	}
	if delta.Known {
		drop := delta.DropUSD
		body.WeeklyDropUSD = &drop
	}
	return body
}

type instanceBalanceJSON struct {
	Provider      string   `json:"provider"`
	TotalUSD      *float64 `json:"total_usd,omitempty"`
	GrantedUSD    *float64 `json:"granted_usd,omitempty"`
	ToppedUpUSD   *float64 `json:"topped_up_usd,omitempty"`
	Available     bool     `json:"available"`
	WeeklyDropUSD *float64 `json:"weekly_drop_usd,omitempty"`
	ReadAt        string   `json:"read_at,omitempty"`
}

func (h *handler) getInstanceBalance(w http.ResponseWriter, r *http.Request) {
	if h.deps.Balance == nil || h.deps.Balances == nil {
		writeError(w, http.StatusServiceUnavailable, "balance_unavailable", "the balance reader is not configured")
		return
	}
	inst := h.deps.Instance
	if inst.Key == "" {
		writeError(w, http.StatusServiceUnavailable, "balance_unavailable", "the instance holds no key for that provider")
		return
	}
	reading, err := h.deps.Balance.Read(r.Context(), balance.Request{
		ProviderKind: inst.Kind, BaseURL: inst.BaseURL, Key: inst.Key,
	})
	if err != nil {
		h.log.InfoContext(r.Context(), "admin", "outcome", "error", "operation", "read_instance_balance",
			"error_class", "provider")
		writeError(w, http.StatusBadGateway, "balance_unavailable", "the provider balance could not be read")
		return
	}
	_ = h.deps.Balances.Record(r.Context(), store.BalanceSample{
		Provider: inst.Provider, Subject: "", RemainingUSD: reading.RemainingUSD,
		Source: "read", ReadAt: reading.At,
	})
	body := instanceBalanceJSON{
		Provider: inst.Provider, Available: reading.Available,
		ReadAt: reading.At.UTC().Format(time.RFC3339),
	}
	if reading.TotalUSD != 0 {
		total := reading.TotalUSD
		body.TotalUSD = &total
	}
	if reading.GrantedUSD != 0 {
		granted := reading.GrantedUSD
		body.GrantedUSD = &granted
	}
	if reading.ToppedUpUSD != 0 {
		toppedUp := reading.ToppedUpUSD
		body.ToppedUpUSD = &toppedUp
	}
	if delta, err := h.deps.Balances.Delta(r.Context(), inst.Provider, "", time.Now().UTC()); err == nil && delta.Known {
		drop := delta.DropUSD
		body.WeeklyDropUSD = &drop
	}
	writeJSON(w, http.StatusOK, body)
}

type storedBalance struct {
	balance *float64
	note    string
}

func (h *handler) storedBalances(r *http.Request, subjects []string) (map[string]storedBalance, error) {
	out := make(map[string]storedBalance, len(subjects))
	if h.deps.Balances == nil {
		return out, nil
	}
	provider := h.deps.Instance.Provider
	if provider == "" {
		return out, nil
	}
	latest, err := h.deps.Balances.LatestBySubject(r.Context(), provider, subjects)
	if err != nil {
		return nil, err
	}
	for _, subject := range subjects {
		sample, ok := latest[subject]
		if !ok {
			out[subject] = storedBalance{note: instanceKeyNote}
			continue
		}
		remaining := sample.RemainingUSD
		out[subject] = storedBalance{balance: &remaining}
	}
	return out, nil
}

// BalanceReaderFunc adapts a plain function to BalanceReader.
type BalanceReaderFunc func(ctx context.Context, req balance.Request) (balance.Reading, error)

func (f BalanceReaderFunc) Read(ctx context.Context, req balance.Request) (balance.Reading, error) {
	return f(ctx, req)
}
