package backend

import (
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ValidateToolCall reports whether the event's tool call follows the rules of its kind.
func (e Event) ValidateToolCall() error {
	if e.ToolCall == nil {
		if e.Kind == KindToolDone {
			return fmt.Errorf("%w: %s without a call", contracts.ErrInvalidToolCall, KindToolDone)
		}
		return nil
	}
	if err := e.ToolCall.Validate(); err != nil {
		return err
	}
	switch e.Kind {
	case KindTool:
		return e.validateToolCallStart()
	case KindToolDone:
		return e.validateToolCallResult()
	}
	return fmt.Errorf("%w: only %s and %s events carry a call", contracts.ErrInvalidToolCall, KindTool, KindToolDone)
}

func (e Event) validateToolCallStart() error {
	call := e.ToolCall
	switch {
	case call.State != contracts.ToolCallStarted:
		return fmt.Errorf("%w: %s carries a %v call", contracts.ErrInvalidToolCall, KindTool, call.State)
	case e.Tool != call.Tool:
		return fmt.Errorf("%w: event tool differs from call tool", contracts.ErrInvalidToolCall)
	case e.Detail != call.Detail:
		return fmt.Errorf("%w: event detail differs from call detail", contracts.ErrInvalidToolCall)
	case !call.At.IsZero():
		return fmt.Errorf("%w: %s carries a stamped At", contracts.ErrInvalidToolCall, KindTool)
	}
	return nil
}

func (e Event) validateToolCallResult() error {
	call := e.ToolCall
	switch {
	case !call.State.Finished():
		return fmt.Errorf("%w: %s carries a %v call", contracts.ErrInvalidToolCall, KindToolDone, call.State)
	case e.Tool != "":
		return fmt.Errorf("%w: %s carries a tool", contracts.ErrInvalidToolCall, KindToolDone)
	case e.Detail != "":
		return fmt.Errorf("%w: %s carries a detail", contracts.ErrInvalidToolCall, KindToolDone)
	case !call.At.IsZero():
		return fmt.Errorf("%w: %s carries a stamped At", contracts.ErrInvalidToolCall, KindToolDone)
	}
	return nil
}
