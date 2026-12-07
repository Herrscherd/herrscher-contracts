package contracts

import (
	"fmt"
	"unicode/utf8"
)

// BudgetError is returned by Memory.Record when a node's Body exceeds the configured per-node budget.
type BudgetError struct {
	Key   string
	Runes int
	Limit int
}

func (e *BudgetError) Error() string {
	return fmt.Sprintf(
		"memory: node body is %d runes, over the %d-rune budget; consolidate before recording",
		e.Runes, e.Limit,
	)
}

// EnforceBudget returns a *BudgetError when body exceeds limit runes.
func EnforceBudget(key, body string, limit int) error {
	if limit <= 0 {
		return nil
	}
	if r := utf8.RuneCountInString(body); r > limit {
		return &BudgetError{Key: key, Runes: r, Limit: limit}
	}
	return nil
}
