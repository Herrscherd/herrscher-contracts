package backend

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/echotest"
)

func TestToolCallRefusalsDoNotEchoDetail(t *testing.T) {
	const secret = "token=sk-live-7f3a9c"
	started := contracts.ToolCall{ID: "c1", Tool: "Bash", Detail: secret, State: contracts.ToolCallStarted}
	cases := map[string]error{
		"event detail differs from call": Event{Kind: KindTool, Tool: "Bash", Detail: "ls", ToolCall: &started}.ValidateToolCall(),
		"detail on a finished call":      contracts.ToolCall{ID: "c1", Tool: "Bash", Detail: secret, State: contracts.ToolCallSucceeded}.Validate(),
		"tool_done carrying a detail":    Event{Kind: KindToolDone, Detail: secret, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallSucceeded}}.ValidateToolCall(),
		"unmarshal of a finished detail": unmarshalErr(`{"id":"c1","tool":"Bash","state":"succeeded","detail":"` + secret + `"}`),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			echotest.RequireRefusalWithoutEcho(t, err, contracts.ErrInvalidToolCall, secret)
		})
	}
}

func unmarshalErr(raw string) error {
	var call contracts.ToolCall
	return json.Unmarshal([]byte(raw), &call)
}

func TestBackendEventValidateToolCallRefusesBrokenShapes(t *testing.T) {
	started := contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted}
	finished := contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallSucceeded}
	cases := map[string]Event{
		"call that fails its own validation":   {Kind: KindTool, Tool: "Bash", ToolCall: &contracts.ToolCall{Tool: "Bash", State: contracts.ToolCallStarted}},
		"start carrying a finished call":       {Kind: KindTool, Tool: "Bash", ToolCall: &finished},
		"start whose tool differs from call":   {Kind: KindTool, Tool: "Read", ToolCall: &started},
		"start whose detail differs from call": {Kind: KindTool, Tool: "Bash", Detail: "rm -rf x", ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: contracts.ToolCallStarted}},
		"start with a stamped at":              {Kind: KindTool, Tool: "Bash", ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted, At: time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)}},
		"result without a call":                {Kind: KindToolDone},
		"result still started":                 {Kind: KindToolDone, ToolCall: &started},
		"result with tool on the event":        {Kind: KindToolDone, Tool: "Bash", ToolCall: &finished},
		"result with detail on the event":      {Kind: KindToolDone, Detail: "ls", ToolCall: &finished},
		"result with detail on the call":       {Kind: KindToolDone, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: contracts.ToolCallSucceeded}},
		"result with a stamped at":             {Kind: KindToolDone, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallSucceeded, At: time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)}},
		"text carrying a call":                 {Kind: "text", ToolCall: &started},
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			if err := event.ValidateToolCall(); !errors.Is(err, contracts.ErrInvalidToolCall) {
				t.Fatalf("ValidateToolCall() = %v, want ErrInvalidToolCall", err)
			}
		})
	}
}

func TestBackendEventValidateToolCallAcceptsWellFormedShapes(t *testing.T) {
	cases := map[string]Event{
		"start without a call":                      {Kind: KindTool, Tool: "Bash", Detail: "ls"},
		"start with its shim and a call":            {Kind: KindTool, Tool: "Bash", Detail: "ls", ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: contracts.ToolCallStarted}},
		"start with matching shim and empty detail": {Kind: KindTool, Tool: "Bash", ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted}},
		"result succeeded":                          {Kind: KindToolDone, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallSucceeded}},
		"result failed with error":                  {Kind: KindToolDone, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallFailed, Error: "exit 1"}},
		"text without a call":                       {Kind: "text", Detail: "hello"},
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			if err := event.ValidateToolCall(); err != nil {
				t.Fatalf("ValidateToolCall() = %v, want nil", err)
			}
		})
	}
}

func TestToolCallRefusalsDoNotEchoWireText(t *testing.T) {
	const secret = "token=sk-live-7f3a9c"
	cases := map[string]struct {
		raw  string
		want []error
	}{
		"secret in state": {
			raw:  `{"id":"c1","tool":"Bash","state":"` + secret + `"}`,
			want: []error{contracts.ErrInvalidToolCall, contracts.ErrUnknownToolCallState},
		},
		"secret in at": {
			raw:  `{"id":"c1","tool":"Bash","state":"started","at":"` + secret + `"}`,
			want: []error{contracts.ErrInvalidToolCall},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var call contracts.ToolCall
			err := json.Unmarshal([]byte(tc.raw), &call)
			for _, want := range tc.want {
				if !errors.Is(err, want) {
					t.Fatalf("Unmarshal(%s) error = %v, want %v", tc.raw, err, want)
				}
			}
			echotest.RequireNoSecretFragment(t, err.Error(), secret)
		})
	}
	refusals := map[string]error{
		"tool on a start":         Event{Kind: KindTool, Tool: secret, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted}}.ValidateToolCall(),
		"tool on tool_done":       Event{Kind: KindToolDone, Tool: secret, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallSucceeded}}.ValidateToolCall(),
		"error on a started call": contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted, Error: secret}.Validate(),
		"kind of the event":       Event{Kind: secret, ToolCall: &contracts.ToolCall{ID: "c1", Tool: "Bash", State: contracts.ToolCallStarted}}.ValidateToolCall(),
	}
	for name, err := range refusals {
		t.Run(name, func(t *testing.T) {
			echotest.RequireRefusalWithoutEcho(t, err, contracts.ErrInvalidToolCall, secret)
		})
	}
	_, err := contracts.ParseToolCallState(secret)
	if !errors.Is(err, contracts.ErrUnknownToolCallState) {
		t.Fatalf("ParseToolCallState(secret) error = %v, want ErrUnknownToolCallState", err)
	}
	echotest.RequireNoSecretFragment(t, err.Error(), secret)
}
