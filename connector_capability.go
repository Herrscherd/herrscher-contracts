package contracts

import (
	"errors"
	"slices"
)

// Capability is a role a connector declares with [Connector.WithCapabilities],
// which the host then gives to the connector's operations. A connector that
// declares none gets none of them.
type Capability string

const (
	// CapabilityPropose lets an agent propose the create operation of the
	// connector: the host keeps the proposal until the operator keeps or
	// ignores it. The create operation must have effect [EffectWrite].
	CapabilityPropose Capability = "propose"
	// CapabilityAgenda declares the read operation named [AgendaOperation] as
	// the events of a calendar: the host checks a slot against it before a
	// proposal is made and reads the agenda from it. That operation must have
	// effect [EffectRead].
	CapabilityAgenda Capability = "agenda"
)

// AgendaOperation is the name of the read operation that returns the events
// of a connector declaring [CapabilityAgenda].
const AgendaOperation = "events"

const createOperation = "create"

// ErrUnmetCapability reports a capability declared on a connector whose
// operations do not have the shape it needs.
var ErrUnmetCapability = errors.New("capability needs an operation of another effect")

// WithCapabilities declares the capabilities of the connector and returns it.
func (c *Connector) WithCapabilities(capabilities ...Capability) *Connector {
	c.capabilities = slices.Clone(capabilities)
	return c
}

// Declares reports whether the connector declares capability.
func (c *Connector) Declares(capability Capability) bool {
	return slices.Contains(c.capabilities, capability)
}

func (c *Connector) validateCapabilities() error {
	for _, capability := range c.capabilities {
		if err := c.validateCapability(capability); err != nil {
			return err
		}
	}
	return nil
}

func (c *Connector) validateCapability(capability Capability) error {
	switch capability {
	case CapabilityPropose:
		return c.requireEffect(createOperation, EffectWrite, capability)
	case CapabilityAgenda:
		return c.requireEffect(AgendaOperation, EffectRead, capability)
	default:
		return &ConnectorDeclarationError{Operation: string(capability), Err: ErrUnmetCapability}
	}
}

func (c *Connector) requireEffect(operation string, effect Effect, capability Capability) error {
	spec, ok := c.Operation(operation)
	if !ok || spec.Effect != effect {
		return &ConnectorDeclarationError{Operation: operation, Err: ErrUnmetCapability}
	}
	return nil
}
