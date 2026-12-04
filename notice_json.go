package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrNoticeLimit reports a notice whose argument count, argument name or argument size exceeds its JSON limits.
var ErrNoticeLimit = errors.New("notice exceeds the wire limits")

const (
	maxNoticeArgs      = 16
	maxNoticeArgBytes  = 1 << 16
	maxNoticeRawBytes  = 4 * maxNoticeArgBytes
	maxNoticeNameBytes = 256
)

const (
	jsonNull       = "null"
	noticeWireArgs = "args"
)

type argWire struct {
	Name  string          `json:"name"`
	Kind  uint8           `json:"kind"`
	Value json.RawMessage `json:"value"`
}

type noticeWire struct {
	Code uint16 `json:"code"`
	Args []Arg  `json:"args,omitempty"`
}

type noticeWireIn struct {
	Code uint16          `json:"code"`
	Args json.RawMessage `json:"args"`
}

func noticeWireFields() []string {
	return []string{"code", noticeWireArgs}
}

func refuseMiscasedFields(fields map[string]json.RawMessage) error {
	for _, name := range noticeWireFields() {
		for key := range fields {
			if key != name && strings.EqualFold(key, name) {
				return fmt.Errorf("%w: notice fields are named in lower case", ErrNoticeArgs)
			}
		}
	}
	return nil
}

// MarshalJSON encodes the notice as {"code":N,"args":[...]}, args omitted when empty.
func (n Notice) MarshalJSON() ([]byte, error) {
	if len(n.Args) > maxNoticeArgs {
		return nil, fmt.Errorf("notice code %d takes at most %d arguments: %w", uint16(n.Code), maxNoticeArgs, ErrNoticeLimit)
	}
	return json.Marshal(noticeWire{Code: uint16(n.Code), Args: n.Args})
}

// UnmarshalJSON reads the form MarshalJSON writes; null leaves the notice unchanged.
// A field named in another case, such as the capitalised form of the earlier
// protocol, is refused with [ErrNoticeArgs], since encoding/json would otherwise
// match it to the wire field. A wrong shape, a wrong JSON type or a number out of
// range is refused with [ErrNoticeArgs], and an argument list or a value over its
// limit with [ErrNoticeLimit].
func (n *Notice) UnmarshalJSON(data []byte) error {
	if string(data) == jsonNull {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nameWrongJSONType(err, ErrNoticeArgs, "notice", noticeWireFields())
	}
	if err := refuseMiscasedFields(fields); err != nil {
		return err
	}
	var envelope noticeWireIn
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nameWrongJSONType(err, ErrNoticeArgs, "notice", noticeWireFields())
	}
	args, err := decodeNoticeArgs(envelope.Args)
	if err != nil {
		return err
	}
	*n = Notice{Code: Code(envelope.Code), Args: args}
	return nil
}

// MarshalJSON encodes the argument as {"name":...,"kind":...,"value":...}.
func (a Arg) MarshalJSON() ([]byte, error) {
	if len(a.name) > maxNoticeNameBytes {
		return nil, fmt.Errorf("argument name is longer than %d bytes: %w", maxNoticeNameBytes, ErrNoticeLimit)
	}
	value, err := encodeValue(a.value)
	if err != nil {
		return nil, fmt.Errorf("argument: %w", err)
	}
	return json.Marshal(argWire{Name: a.name, Kind: uint8(a.kind), Value: value})
}

// UnmarshalJSON reads an argument. A null argument or a malformed shape is
// refused with [ErrNoticeArgs], and a wrong JSON type or a number out of range
// is named args, never the Go type or the value. A name or a value over its
// limit is refused with [ErrNoticeLimit].
func (a *Arg) UnmarshalJSON(data []byte) error {
	if string(data) == jsonNull {
		return fmt.Errorf("notice argument is null: %w", ErrNoticeArgs)
	}
	var frame argWire
	if err := json.Unmarshal(data, &frame); err != nil {
		return nameWrongArgJSONType(err, ErrNoticeArgs)
	}
	if len(frame.Name) > maxNoticeNameBytes {
		return fmt.Errorf("argument name is longer than %d bytes: %w", maxNoticeNameBytes, ErrNoticeLimit)
	}
	decoded := Arg{name: frame.Name, kind: ArgKind(frame.Kind)}
	if err := decodeValue(&decoded, frame.Value); err != nil {
		return fmt.Errorf("argument: %w", err)
	}
	if _, err := encodeValue(decoded.value); err != nil {
		return fmt.Errorf("argument: %w", err)
	}
	*a = decoded
	return nil
}

func encodeValue(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if len(encoded) > maxNoticeArgBytes {
		return nil, fmt.Errorf("value of %d bytes is longer than %d: %w", len(encoded), maxNoticeArgBytes, ErrNoticeLimit)
	}
	return encoded, nil
}

func decodeValue(arg *Arg, raw json.RawMessage) error {
	if isNullOrAbsent(raw) {
		if arg.kind == ArgText || arg.kind == ArgCount || arg.kind == ArgRef {
			return fmt.Errorf("%w: a value is required for kind %d", ErrNoticeArgs, arg.kind)
		}
		return nil
	}
	if len(raw) > maxNoticeRawBytes {
		return fmt.Errorf("value of %d raw bytes is longer than %d: %w", len(raw), maxNoticeRawBytes, ErrNoticeLimit)
	}
	switch arg.kind {
	case ArgText, ArgRef:
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return nameWrongArgJSONType(err, ErrNoticeArgs)
		}
		arg.value = text
	case ArgCount:
		var count int
		if err := json.Unmarshal(raw, &count); err != nil {
			return nameWrongArgJSONType(err, ErrNoticeArgs)
		}
		arg.value = count
	default:
		arg.value = append(json.RawMessage(nil), raw...)
	}
	return nil
}

func isNullOrAbsent(raw []byte) bool {
	return len(raw) == 0 || string(raw) == jsonNull
}

func decodeNoticeArgs(raw json.RawMessage) ([]Arg, error) {
	if isNullOrAbsent(raw) {
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	open, err := decoder.Token()
	if err != nil {
		return nil, noticeArgsError(err)
	}
	if open != json.Delim('[') {
		return nil, wrongWireType(ErrNoticeArgs, noticeWireArgs)
	}
	var args []Arg
	for decoder.More() {
		if len(args) == maxNoticeArgs {
			return nil, fmt.Errorf("notice takes at most %d arguments: %w", maxNoticeArgs, ErrNoticeLimit)
		}
		var arg Arg
		if err := decoder.Decode(&arg); err != nil {
			return nil, noticeArgsError(err)
		}
		args = append(args, arg)
	}
	return args, nil
}

func noticeArgsError(err error) error {
	if errors.Is(err, ErrNoticeArgs) || errors.Is(err, ErrNoticeLimit) {
		return err
	}
	if _, isType := errors.AsType[*json.UnmarshalTypeError](err); isType {
		return nameWrongArgJSONType(err, ErrNoticeArgs)
	}
	return fmt.Errorf("%w: args is malformed", ErrNoticeArgs)
}
