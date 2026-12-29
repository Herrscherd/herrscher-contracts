package contracts

import (
	"errors"
)

// Errors a forge plugin returns and a caller tells apart, matched with errors.Is.
var (
	// ErrInvalidForgeHost reports text that names no forge host.
	ErrInvalidForgeHost = errors.New("not a forge host")
)
