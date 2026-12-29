// Reading a provider's remaining balance.
package balance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Request is one balance read.
type Request struct {
	ProviderKind string
	BaseURL      string
	Key          string
	Client       *http.Client
}

// Reading is one provider's answer. RemainingUSD is the spendable figure; the
// split fields are the provider's own and are zero when it reports none.
type Reading struct {
	RemainingUSD float64
	TotalUSD     float64
	GrantedUSD   float64
	ToppedUpUSD  float64
	Available    bool
	ProviderKind string
	At           time.Time
}

const readTimeout = 15 * time.Second
const maxBodyBytes = 1 << 20

// Read asks one provider what is left on the account behind key.
func Read(ctx context.Context, req Request) (Reading, error) {
	if strings.TrimSpace(req.Key) == "" {
		return Reading{}, ErrNoKey
	}
	url, ok := Endpoint(req.ProviderKind, req.BaseURL)
	if !ok {
		return Reading{}, fmt.Errorf("%w: %s", ErrNotSupported, req.ProviderKind)
	}
	client := req.Client
	if client == nil {
		client = &http.Client{Timeout: readTimeout}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Reading{}, fmt.Errorf("balance: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+req.Key)
	httpReq.Header.Set("Accept", "application/json")
	resp, err := client.Do(httpReq)
	if err != nil {
		return Reading{}, fmt.Errorf("balance: %s: %w", req.ProviderKind, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Reading{}, fmt.Errorf("balance: %s: read body: %w", req.ProviderKind, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Reading{}, fmt.Errorf("balance: %s answered %d", req.ProviderKind, resp.StatusCode)
	}
	reading, err := parse(req.ProviderKind, body)
	if err != nil {
		return Reading{}, fmt.Errorf("balance: %s: %w", req.ProviderKind, err)
	}
	reading.ProviderKind = req.ProviderKind
	reading.At = time.Now().UTC()
	return reading, nil
}

type routerCredits struct {
	Data struct {
		RemainingUSD *float64 `json:"remaining_usd"`
		BalanceUSD   *float64 `json:"balance_usd"`
		PendingUsage *float64 `json:"pending_usage_usd"`
	} `json:"data"`
}

type deepSeekBalance struct {
	IsAvailable  bool `json:"is_available"`
	BalanceInfos []struct {
		Currency        string `json:"currency"`
		TotalBalance    string `json:"total_balance"`
		GrantedBalance  string `json:"granted_balance"`
		ToppedUpBalance string `json:"topped_up_balance"`
	} `json:"balance_infos"`
}

func parse(kind string, body []byte) (Reading, error) {
	if strings.EqualFold(strings.TrimSpace(kind), "deepseek") {
		return parseDeepSeek(body)
	}
	return parseRouter(body)
}

func parseRouter(body []byte) (Reading, error) {
	var payload routerCredits
	if err := json.Unmarshal(body, &payload); err != nil {
		return Reading{}, fmt.Errorf("decode: %w", err)
	}
	if payload.Data.RemainingUSD == nil {
		return Reading{}, errors.New("decode: no remaining_usd in the response")
	}
	return Reading{
		RemainingUSD: *payload.Data.RemainingUSD,
		Available:    *payload.Data.RemainingUSD > 0,
	}, nil
}

func parseDeepSeek(body []byte) (Reading, error) {
	var payload deepSeekBalance
	if err := json.Unmarshal(body, &payload); err != nil {
		return Reading{}, fmt.Errorf("decode: %w", err)
	}
	for _, info := range payload.BalanceInfos {
		if !strings.EqualFold(info.Currency, "USD") {
			continue
		}
		total, err := strconv.ParseFloat(info.TotalBalance, 64)
		if err != nil {
			return Reading{}, fmt.Errorf("decode: total_balance %q: %w", info.TotalBalance, err)
		}
		granted, err := optionalUSD(info.GrantedBalance)
		if err != nil {
			return Reading{}, fmt.Errorf("decode: granted_balance %q: %w", info.GrantedBalance, err)
		}
		toppedUp, err := optionalUSD(info.ToppedUpBalance)
		if err != nil {
			return Reading{}, fmt.Errorf("decode: topped_up_balance %q: %w", info.ToppedUpBalance, err)
		}
		return Reading{
			RemainingUSD: total, TotalUSD: total,
			GrantedUSD: granted, ToppedUpUSD: toppedUp,
			Available: payload.IsAvailable,
		}, nil
	}
	return Reading{}, errors.New("decode: no USD entry in balance_infos")
}

func optionalUSD(raw string) (float64, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	return strconv.ParseFloat(raw, 64)
}
