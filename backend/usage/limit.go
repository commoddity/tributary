package usage

import "time"

// Limit names the limit that refused a request.
const (
	LimitDaily = "daily"
	LimitCap   = "cap"
)

// Decision is the outcome of one admission check.
type Decision struct {
	Allowed bool
	// Limit is LimitDaily or LimitCap when Allowed is false, else empty.
	Limit string
	// ResetAt is when the refusing limit resets, in UTC.
	ResetAt time.Time
}

// DecisionInput is one admission check's inputs.
type DecisionInput struct {
	DailyLimit     int
	DailyCount     int
	MonthlyCapUSD  float64
	SpendUSD       float64
	OutstandingUSD float64
	EstimateUSD    float64
	// Now sets the reporting period the reset times are derived from.
	Now time.Time
}

// Decide reports whether one request may proceed. The daily limit is checked
// first so a user at both limits is told the limit that resets soonest. A
// non-positive daily limit or monthly cap is unlimited: the admin exemption
// sets both to zero rather than naming ceilings.
func Decide(in DecisionInput) Decision {
	if in.DailyLimit > 0 && in.DailyCount >= in.DailyLimit {
		return Decision{Limit: LimitDaily, ResetAt: NextUTCMidnight(in.Now)}
	}
	if in.MonthlyCapUSD > 0 {
		committed := in.SpendUSD + in.OutstandingUSD
		if committed+in.EstimateUSD > in.MonthlyCapUSD {
			return Decision{Limit: LimitCap, ResetAt: FirstOfNextMonth(in.Now)}
		}
	}
	return Decision{Allowed: true}
}

// NextUTCMidnight returns 00:00 UTC on the day after t.
func NextUTCMidnight(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
}

// FirstOfNextMonth returns 00:00 UTC on the first day of the month after t.
func FirstOfNextMonth(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
}
