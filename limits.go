package contracts

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// LimitWindow is the period a vendor usage limit counts over.
type LimitWindow int

const (
	// LimitFiveHour is a rolling window of five hours.
	LimitFiveHour LimitWindow = iota + 1
	// LimitWeekly is a window of seven days.
	LimitWeekly
	// LimitMonthly is a window of one month.
	LimitMonthly
)

// LimitWindows lists every window, in declaration order.
func LimitWindows() []LimitWindow {
	return []LimitWindow{LimitFiveHour, LimitWeekly, LimitMonthly}
}

// String renders the window as its text form, the one [ParseLimitWindow] reads back.
func (w LimitWindow) String() string {
	switch w {
	case LimitFiveHour:
		return "five-hour"
	case LimitWeekly:
		return "weekly"
	case LimitMonthly:
		return "monthly"
	}
	return fmt.Sprintf("LimitWindow(%d)", int(w))
}

// ErrUnknownLimitWindow is returned for text, or a value, that names no limit window.
var ErrUnknownLimitWindow = errors.New("unknown limit window")

// ParseLimitWindow reads a window from the text form [LimitWindow.String] writes.
func ParseLimitWindow(text string) (LimitWindow, error) {
	for _, window := range LimitWindows() {
		if window.String() == text {
			return window, nil
		}
	}
	return 0, ErrUnknownLimitWindow
}

// MarshalText writes the text form of the window.
func (w LimitWindow) MarshalText() ([]byte, error) {
	if !w.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownLimitWindow, int(w))
	}
	return []byte(w.String()), nil
}

// UnmarshalText reads the text form of a window, as [ParseLimitWindow] does.
func (w *LimitWindow) UnmarshalText(text []byte) error {
	parsed, err := ParseLimitWindow(string(text))
	if err != nil {
		return err
	}
	*w = parsed
	return nil
}

func (w LimitWindow) isKnown() bool {
	for _, window := range LimitWindows() {
		if window == w {
			return true
		}
	}
	return false
}

// Limit is one vendor usage limit of an account, as the vendor reports it now.
type Limit struct {
	Window      LimitWindow
	Scope       string
	UsedPercent float64
	ResetsAt    time.Time
	Span        time.Duration
}

// LimitReport is what a [LimitReader] returns for one account: the plan the vendor names, the limits it reports and when the login of the account was last renewed, zero when the reader does not know.
type LimitReport struct {
	Plan      string
	Limits    []Limit
	RenewedAt time.Time
}

// LimitReader reads the plan and the usage limits of one account without a live instance of the backend and without spending a turn.
type LimitReader func(ctx context.Context, access ProbeAccess) (LimitReport, error)

// ErrLimitsUnavailable is returned by a [LimitReader] when the account has no usable credential or its vendor names neither a plan nor a limit; a reader may also wrap a failed read in it.
var ErrLimitsUnavailable = errors.New("limits unavailable")

// ErrLimitsUnauthorized is returned by a [LimitReader] whose vendor refused the credential it was sent, revoked or expired on the vendor side. A caller matches it with errors.Is.
var ErrLimitsUnauthorized = errors.New("limits credential refused")

// ModelUsage is the usage of one model within a turn, so a ledger can split a turn whose backend ran several models.
type ModelUsage struct {
	Model       string  `json:"model"`
	In          int     `json:"in,omitempty"`
	Out         int     `json:"out,omitempty"`
	CacheRead   int     `json:"cache_read,omitempty"`
	CacheCreate int     `json:"cache_create,omitempty"`
	Cost        float64 `json:"cost,omitempty"`
}
