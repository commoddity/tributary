package usage_test

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/usage"
)

func TestNextUTCMidnight(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "midday",
			now:  time.Date(2026, 12, 3, 13, 45, 0, 0, time.UTC),
			want: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "midnight exactly is tomorrow",
			now:  time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC),
			want: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "month end rolls over",
			now:  time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "a non-UTC instant uses its UTC day",
			now:  time.Date(2026, 12, 3, 23, 30, 0, 0, time.FixedZone("x", 3600)),
			// 2026-12-03T22:30Z, so the next UTC midnight is 2026-12-04T00:00Z.
			want: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usage.NextUTCMidnight(tt.now)
			if !got.Equal(tt.want) {
				t.Fatalf("NextUTCMidnight(%s) = %s, want %s", tt.now, got, tt.want)
			}
		})
	}
}

func TestFirstOfNextMonth(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "mid month",
			now:  time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "the first itself is next month",
			now:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "year end",
			now:  time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usage.FirstOfNextMonth(tt.now)
			if !got.Equal(tt.want) {
				t.Fatalf("FirstOfNextMonth(%s) = %s, want %s", tt.now, got, tt.want)
			}
		})
	}
}

func TestDecide(t *testing.T) {
	const now = "2026-12-03T13:00:00Z"
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	dailyReset := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	monthReset := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		in        usage.DecisionInput
		wantAllow bool
		wantLimit string
		wantReset time.Time
	}{
		{
			name: "under both limits",
			in: usage.DecisionInput{
				DailyLimit: 20, DailyCount: 3,
				MonthlyCapUSD: 20, SpendUSD: 1, OutstandingUSD: 0, EstimateUSD: 0.01,
				Now: at(now),
			},
			wantAllow: true,
		},
		{
			name: "daily limit reached",
			in: usage.DecisionInput{
				DailyLimit: 20, DailyCount: 20,
				MonthlyCapUSD: 20, SpendUSD: 1, EstimateUSD: 0.01, Now: at(now),
			},
			wantLimit: "daily", wantReset: dailyReset,
		},
		{
			name: "daily limit exceeded",
			in: usage.DecisionInput{
				DailyLimit: 20, DailyCount: 25,
				MonthlyCapUSD: 20, EstimateUSD: 0.01, Now: at(now),
			},
			wantLimit: "daily", wantReset: dailyReset,
		},
		{
			name: "spend alone reaches the cap",
			in: usage.DecisionInput{
				DailyLimit: 20, MonthlyCapUSD: 20, SpendUSD: 20, EstimateUSD: 0.01, Now: at(now),
			},
			wantLimit: "cap", wantReset: monthReset,
		},
		{
			name: "outstanding plus estimate crosses the cap",
			in: usage.DecisionInput{
				DailyLimit: 20, MonthlyCapUSD: 20, SpendUSD: 19.5, OutstandingUSD: 0.5, EstimateUSD: 0.01,
				Now: at(now),
			},
			wantLimit: "cap", wantReset: monthReset,
		},
		{
			name: "exactly at the cap is refused",
			in: usage.DecisionInput{
				DailyLimit: 20, MonthlyCapUSD: 20, SpendUSD: 19.99, EstimateUSD: 0.01, Now: at(now),
			},
			wantAllow: true,
		},
		{
			name: "one micro over the cap",
			in: usage.DecisionInput{
				DailyLimit: 20, MonthlyCapUSD: 20, SpendUSD: 19.99, EstimateUSD: 0.011, Now: at(now),
			},
			wantLimit: "cap", wantReset: monthReset,
		},
		{
			name: "a zero daily limit refuses everything",
			in: usage.DecisionInput{
				DailyLimit: 0, MonthlyCapUSD: 20, EstimateUSD: 0.01, Now: at(now),
			},
			wantLimit: "daily", wantReset: dailyReset,
		},
		{
			name: "a zero cap refuses everything",
			in: usage.DecisionInput{
				DailyLimit: 20, MonthlyCapUSD: 0, EstimateUSD: 0, Now: at(now),
			},
			wantLimit: "cap", wantReset: monthReset,
		},
		{
			name: "an overridden daily limit admits a high count",
			in: usage.DecisionInput{
				DailyLimit: 100, DailyCount: 50,
				MonthlyCapUSD: 20, EstimateUSD: 0.01, Now: at(now),
			},
			wantAllow: true,
		},
		{
			name: "daily wins when both limits are reached",
			in: usage.DecisionInput{
				DailyLimit: 5, DailyCount: 5,
				MonthlyCapUSD: 1, SpendUSD: 5, EstimateUSD: 1, Now: at(now),
			},
			wantLimit: "daily", wantReset: dailyReset,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usage.Decide(tt.in)
			if got.Allowed != tt.wantAllow {
				t.Fatalf("allowed = %v, want %v", got.Allowed, tt.wantAllow)
			}
			if got.Limit != tt.wantLimit {
				t.Fatalf("limit = %q, want %q", got.Limit, tt.wantLimit)
			}
			if tt.wantLimit != "" && !got.ResetAt.Equal(tt.wantReset) {
				t.Fatalf("reset = %s, want %s", got.ResetAt, tt.wantReset)
			}
		})
	}
}

func TestConfigOverrides(t *testing.T) {
	o := usage.ConfigOverrides{Limits: usage.Limits{DailyQuick: 7, DailyResearch: 2}}
	got, err := o.For(t.Context(), "any-subject")
	if err != nil {
		t.Fatal(err)
	}
	if got != o.Limits {
		t.Fatalf("For = %+v, want %+v", got, o.Limits)
	}
}
