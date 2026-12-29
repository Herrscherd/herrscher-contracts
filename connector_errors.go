package contracts

import (
	"errors"
)

// Reasons a connector declaration is refused, each wrapped in a [*connector.DeclarationError] by [connector.Connector.Validate].
var (
	// ErrUnknownEffect reports an effect outside the closed set.
	ErrUnknownEffect = errors.New("effect is none of read, write, send and admin")
)
