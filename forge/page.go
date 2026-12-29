package forge

import (
	"fmt"
)

// MaxPageLimit is the largest number of items one page holds.
const MaxPageLimit = 100

// PageCursor is the opaque position of a page in a listing.
type PageCursor string

// PageRequest asks for one page of a listing.
type PageRequest struct {
	Cursor PageCursor
	Limit  int
}

// Validate returns an error matching [ErrInvalidPageLimit] when Limit is below 0 or above [MaxPageLimit].
func (r PageRequest) Validate() error {
	if r.Limit < 0 || r.Limit > MaxPageLimit {
		return fmt.Errorf("%d: %w", r.Limit, ErrInvalidPageLimit)
	}
	return nil
}

// Page is one page of a listing.
type Page[T any] struct {
	Items []T
	Next  PageCursor
}
