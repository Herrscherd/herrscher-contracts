package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ContextPart names a block the host writes into the context of every turn, beside the prompt of the vendor it drives.
type ContextPart string

// The blocks the host injects into a turn.
const (
	ContextMemory       ContextPart = "memory"
	ContextSkills       ContextPart = "skills"
	ContextDelegation   ContextPart = "delegation"
	ContextCapabilities ContextPart = "capabilities"
	ContextIdentity     ContextPart = "identity"
	ContextTurn         ContextPart = "turn"
	// ContextSelfTools is the declarations of the herrscher MCP server a session gets, which the vendor sends with every turn.
	ContextSelfTools ContextPart = "self_tools"
)

// InjectedPart is the estimated size of one block the host injected into a turn, and the number of entries it carries when it is a list.
type InjectedPart struct {
	Part   ContextPart `json:"part"`
	Tokens int         `json:"tokens" jsonschema:"minimum=0"`
	// Items is the number of entries the block carries, one recalled memory each for the memory block; nil when the host gives no count, zero when the block carries none, even though it keeps its frame.
	Items *int     `json:"items,omitempty" jsonschema:"minimum=0"`
	Keys  []string `json:"keys,omitempty"`
}

// ErrInvalidInjectedPart is returned when an injected block has a field of the wrong JSON type or a number out of range.
var ErrInvalidInjectedPart = errors.New("invalid injected part")

// ErrNegativeInjectedItems is returned when a block reports a negative number of entries.
var ErrNegativeInjectedItems = errors.New("negative injected item count")

// ErrNegativeInjectedTokens is returned when a block reports a negative token size.
var ErrNegativeInjectedTokens = errors.New("negative injected token count")

// ErrInvalidInjectedKeys is returned when a block's keys are not one non-empty, unique key per counted entry.
var ErrInvalidInjectedKeys = errors.New("invalid injected keys")

type injectedPartWire InjectedPart

// MarshalJSON writes the part as its wire form, refusing a count or a size below zero with [ErrNegativeInjectedItems] or [ErrNegativeInjectedTokens].
func (p InjectedPart) MarshalJSON() ([]byte, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return json.Marshal(injectedPartWire(p))
}

// UnmarshalJSON decodes a part and refuses an item count or a token size below zero with [ErrNegativeInjectedItems] or [ErrNegativeInjectedTokens].
func (p *InjectedPart) UnmarshalJSON(data []byte) error {
	var decoded injectedPartWire
	if err := json.Unmarshal(data, &decoded); err != nil {
		if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return injectedPartTypeError{typeErr: typeErr}
		}
		return err
	}
	candidate := InjectedPart(decoded)
	if err := candidate.validate(); err != nil {
		return err
	}
	*p = candidate
	return nil
}

func (p InjectedPart) validate() error {
	if p.Items != nil && *p.Items < 0 {
		return fmt.Errorf("%w: %d", ErrNegativeInjectedItems, *p.Items)
	}
	if p.Tokens < 0 {
		return fmt.Errorf("%w: %d", ErrNegativeInjectedTokens, p.Tokens)
	}
	return p.validateKeys()
}

func (p InjectedPart) validateKeys() error {
	if p.Keys == nil {
		return nil
	}
	if p.Items == nil || *p.Items != len(p.Keys) {
		return fmt.Errorf("%w: %d keys do not match the counted items", ErrInvalidInjectedKeys, len(p.Keys))
	}
	seen := make(map[string]struct{}, len(p.Keys))
	for _, key := range p.Keys {
		if key == "" {
			return fmt.Errorf("%w: a key is empty", ErrInvalidInjectedKeys)
		}
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: key %q appears twice", ErrInvalidInjectedKeys, key)
		}
		seen[key] = struct{}{}
	}
	return nil
}

type injectedPartTypeError struct {
	typeErr *json.UnmarshalTypeError
}

func (e injectedPartTypeError) Error() string {
	return e.named().Error()
}

func (e injectedPartTypeError) Unwrap() error {
	return e.named()
}

func (e injectedPartTypeError) named() error {
	return nameWrongJSONType(e.typeErr, ErrInvalidInjectedPart, "part", injectedPartWireFields())
}

func injectedPartWireFields() []string {
	return []string{"part", "tokens", "items", "keys"}
}
