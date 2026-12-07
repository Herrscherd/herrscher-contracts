package contracts

import (
	"errors"
	"fmt"
	"slices"
)

// Capability is a role a connector declares with [Connector.WithCapabilities] for the host to give its operations.
type Capability string

const (
	// CapabilityPropose lets an agent propose the create operation, which needs effect [EffectWrite].
	CapabilityPropose Capability = "propose"
	// CapabilityAgenda declares the read operation [AgendaOperation] as the events of a calendar, which needs effect [EffectRead].
	CapabilityAgenda Capability = "agenda"
)

// AgendaOperation is the name of the read operation that returns the events of a connector declaring [CapabilityAgenda].
const AgendaOperation = "events"

// FreeOperation is the name of the read operation that returns the free slots of a connector declaring [CapabilityAgenda].
const FreeOperation = "free"

const createOperation = "create"

// ErrUnmetCapability reports a capability declared on a connector whose operations do not have the shape it needs.
var ErrUnmetCapability = errors.New("capability needs an operation of another effect")

// ErrUnknownCapability reports a capability that no connector can declare.
var ErrUnknownCapability = errors.New("capability is not one the host knows")

// WithCapabilities adds capabilities to those the connector already declares and returns it.
func (c *Connector) WithCapabilities(capabilities ...Capability) *Connector {
	c.capabilities = slices.Concat(c.capabilities, capabilities)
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
		return c.requireEffect(createOperation, EffectWrite)
	case CapabilityAgenda:
		if err := c.requireEffect(AgendaOperation, EffectRead); err != nil {
			return err
		}
		if _, ok := c.Operation(FreeOperation); ok {
			return c.requireEffect(FreeOperation, EffectRead)
		}
		return nil
	default:
		return &ConnectorDeclarationError{Err: fmt.Errorf("%w: %q", ErrUnknownCapability, string(capability))}
	}
}

func (c *Connector) requireEffect(operation string, effect Effect) error {
	spec, ok := c.Operation(operation)
	if !ok || spec.Effect != effect {
		return &ConnectorDeclarationError{Operation: operation, Err: ErrUnmetCapability}
	}
	return nil
}
