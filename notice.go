package contracts

import (
	"fmt"
	"maps"
	"slices"
)

// Notice is a message for a human: a code and the arguments its text needs.
type Notice struct {
	Code Code  `json:"Code"`
	Args []Arg `json:"Args"`
}

// Detail returns the text of the Detail argument, or "" when the notice has none.
func (n Notice) Detail() string {
	for _, arg := range n.Args {
		if arg.Name() == detailParam {
			return fmt.Sprint(arg.Value())
		}
	}
	return ""
}

func (n Notice) params() (map[string]any, error) {
	entry, known := n.Code.row()
	if !known {
		return nil, fmt.Errorf("code %d: %w", uint16(n.Code), ErrUnknownCode)
	}
	params := make(map[string]any, len(n.Args))
	for _, arg := range n.Args {
		if err := n.bind(entry, arg, params); err != nil {
			return nil, err
		}
	}
	for _, spec := range entry.required {
		if _, given := params[spec.name]; !given {
			return nil, fmt.Errorf("code %q takes %v, given %v: %w", n.Code.Key(), n.Code.Params(), slices.Sorted(maps.Keys(params)), ErrNoticeArgs)
		}
	}
	return params, nil
}

func (n Notice) bind(entry row, arg Arg, params map[string]any) error {
	value, valid := arg.param()
	if !valid {
		return fmt.Errorf("argument of kind %d: %w", uint8(arg.kind), ErrNoticeArgs)
	}
	if err := arg.checkKind(); err != nil {
		return err
	}
	spec, declared := entry.spec(arg.name)
	if !declared || spec.kind != arg.kind {
		return fmt.Errorf("argument of kind %d does not match code %q: %w", uint8(arg.kind), n.Code.Key(), ErrNoticeArgs)
	}
	if _, given := params[arg.name]; given {
		return fmt.Errorf("argument %q given twice: %w", arg.name, ErrNoticeArgs)
	}
	if err := n.checkValue(spec, value); err != nil {
		return err
	}
	params[arg.name] = value
	return nil
}

func (n Notice) checkValue(spec paramSpec, value any) error {
	if list, isList := value.([]string); isList && len(list) == 0 {
		return fmt.Errorf("code %q: list of no value: %w", n.Code.Key(), ErrNoticeArgs)
	}
	return spec.check(n.Code, value)
}
