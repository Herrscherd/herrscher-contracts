package contracts

import (
	"errors"

	"github.com/Herrscherd/herrscher-contracts/internal/connectorword"
)

// ErrInvalidConnectorWord reports a connector instance, family, kind, operation, parameter or setting name outside [a-z0-9][a-z0-9_-]{0,31}.
var ErrInvalidConnectorWord = errors.New("a connector name is 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit")

// ConnectorName is a checked connector instance name, such as the name an operator gives an instance.
type ConnectorName struct {
	value string
}

// ParseConnectorName checks an instance name: 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit.
func ParseConnectorName(raw string) (ConnectorName, error) {
	if !connectorword.Valid(raw) {
		return ConnectorName{}, ErrInvalidConnectorWord
	}
	return ConnectorName{value: raw}, nil
}

// String renders the name as the operator wrote it.
func (n ConnectorName) String() string { return n.value }

// IsZero reports whether the name is the zero value, which names no instance.
func (n ConnectorName) IsZero() bool { return n.value == "" }
