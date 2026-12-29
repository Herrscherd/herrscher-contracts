package contracts

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-contracts/echotest"
)

func TestToolCallStateParsesItsOwnText(t *testing.T) {
	for _, want := range ToolCallStates() {
		got, err := ParseToolCallState(want.String())
		if err != nil || got != want {
			t.Errorf("ParseToolCallState(%q) = %v, %v, want %v", want.String(), got, err, want)
		}
	}
}

func TestToolCallStateRoundTripsThroughJSON(t *testing.T) {
	for _, want := range ToolCallStates() {
		raw, err := json.Marshal(want)
		if err != nil {
			t.Errorf("Marshal(%v): %v", want, err)
			continue
		}
		var got ToolCallState
		if err := json.Unmarshal(raw, &got); err != nil || got != want {
			t.Errorf("Unmarshal(%s) = %v, %v, want %v", raw, got, err, want)
		}
	}
}

func TestToolCallStateZeroValueDoesNotMarshal(t *testing.T) {
	var unset ToolCallState
	if _, err := unset.MarshalText(); !errors.Is(err, ErrUnknownToolCallState) {
		t.Fatalf("MarshalText(zero state) error = %v, want ErrUnknownToolCallState", err)
	}
	if _, err := json.Marshal(ToolCallState(99)); !errors.Is(err, ErrUnknownToolCallState) {
		t.Fatalf("Marshal(unknown state) error = %v, want ErrUnknownToolCallState", err)
	}
}

func TestParseToolCallStateRefusesUnknownText(t *testing.T) {
	if _, err := ParseToolCallState("running"); !errors.Is(err, ErrUnknownToolCallState) {
		t.Fatalf("ParseToolCallState(running) error = %v, want ErrUnknownToolCallState", err)
	}
}

func TestToolCallStateFinishedOnlyWhenResultCame(t *testing.T) {
	cases := map[ToolCallState]bool{
		ToolCallStarted:   false,
		ToolCallSucceeded: true,
		ToolCallFailed:    true,
		ToolCallState(0):  false,
	}
	for state, want := range cases {
		if got := state.Finished(); got != want {
			t.Errorf("%v.Finished() = %v, want %v", state, got, want)
		}
	}
}

func invalidToolCalls() map[string]ToolCall {
	return map[string]ToolCall{
		"zero state":                {ID: "c1", Tool: "Bash"},
		"empty id":                  {Tool: "Bash", State: ToolCallStarted},
		"empty tool":                {ID: "c1", State: ToolCallSucceeded},
		"error on a started call":   {ID: "c1", Tool: "Bash", State: ToolCallStarted, Error: "exit 1"},
		"error on a succeeded call": {ID: "c1", Tool: "Bash", State: ToolCallSucceeded, Error: "exit 1"},
		"succeeded with detail":     {ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallSucceeded},
		"succeeded with command":    {ID: "c1", Tool: "Bash", Command: "ls", State: ToolCallSucceeded},
		"failed with command":       {ID: "c1", Tool: "Bash", Command: "ls", State: ToolCallFailed, Error: "exit 1"},
		"succeeded with skill":      {ID: "c1", Tool: "Skill", Skill: "lint", State: ToolCallSucceeded},
		"failed with skill":         {ID: "c1", Tool: "Skill", Skill: "lint", State: ToolCallFailed, Error: "exit 1"},
		"blank skill":               {ID: "c1", Tool: "Skill", Skill: " \t ", State: ToolCallStarted},
		"skill with control char":   {ID: "c1", Tool: "Skill", Skill: "li\nnt", State: ToolCallStarted},
		"failed with detail":        {ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallFailed, Error: "exit 1"},
		"unknown state value":       {ID: "c1", Tool: "Bash", State: ToolCallState(42)},
		"sub-minute offset":         {ID: "c1", Tool: "Bash", State: ToolCallStarted, At: time.Date(2026, 11, 22, 10, 0, 0, 0, time.FixedZone("lmt", 19*60+32))},
		"year 10000":                {ID: "c1", Tool: "Bash", State: ToolCallStarted, At: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)},
		"year -1":                   {ID: "c1", Tool: "Bash", State: ToolCallStarted, At: time.Date(-1, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func TestToolCallValidateRefusesMalformedCalls(t *testing.T) {
	for name, call := range invalidToolCalls() {
		if err := call.Validate(); !errors.Is(err, ErrInvalidToolCall) {
			t.Errorf("%s: Validate() = %v, want ErrInvalidToolCall", name, err)
		}
	}
}

func TestToolCallValidateAcceptsFinishedCallWithTool(t *testing.T) {
	finished := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}
	if err := finished.Validate(); err != nil {
		t.Fatalf("Validate(finished call with tool) = %v, want nil", err)
	}
	failed := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallFailed, Error: "exit 1"}
	if err := failed.Validate(); err != nil {
		t.Fatalf("Validate(failed call with error) = %v, want nil", err)
	}
}

func TestToolCallUnmarshalRefusesMalformedWire(t *testing.T) {
	cases := map[string]string{
		"absent state":          `{"id":"c1","tool":"Bash"}`,
		"zero state":            `{"id":"c1","tool":"Bash","state":""}`,
		"empty id":              `{"id":"","tool":"Bash","state":"started"}`,
		"absent id":             `{"tool":"Bash","state":"started"}`,
		"empty tool":            `{"id":"c1","tool":"","state":"started"}`,
		"absent tool":           `{"id":"c1","state":"started"}`,
		"error on succeeded":    `{"id":"c1","tool":"Bash","state":"succeeded","error":"exit 1"}`,
		"succeeded with detail": `{"id":"c1","tool":"Bash","state":"succeeded","detail":"ls"}`,
		"succeeded with skill":  `{"id":"c1","tool":"Skill","state":"succeeded","skill":"lint"}`,
		"blank skill":           `{"id":"c1","tool":"Skill","state":"started","skill":"   "}`,
		"failed with detail":    `{"id":"c1","tool":"Bash","state":"failed","detail":"ls","error":"exit 1"}`,
		"negative output size":  `{"id":"c1","tool":"Bash","state":"succeeded","output_bytes":-1}`,
		"output size on start":  `{"id":"c1","tool":"Bash","state":"started","output_bytes":10}`,
	}
	for name, raw := range cases {
		var call ToolCall
		err := json.Unmarshal([]byte(raw), &call)
		if !errors.Is(err, ErrInvalidToolCall) {
			t.Errorf("%s: Unmarshal(%s) error = %v, want ErrInvalidToolCall", name, raw, err)
			continue
		}
		if strings.Contains(err.Error(), "ToolCallState") {
			t.Errorf("%s: Unmarshal(%s) error = %v, names the Go type ToolCallState", name, raw, err)
		}
	}
}

func TestToolCallCarriesTheWholeCommandOfAStartedCall(t *testing.T) {
	want := ToolCall{ID: "c1", Tool: "Bash", Detail: "go test", Command: "cd core &&\n\tgo test ./...", State: ToolCallStarted}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got ToolCall
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal(%s): %v", raw, err)
	}
	if got.Command != want.Command || got.Detail != want.Detail {
		t.Fatalf("decoded call = %+v, want the command and the detail of %+v", got, want)
	}
}

func TestToolCallUnmarshalDecodesValidWire(t *testing.T) {
	const raw = `{"id":"c1","tool":"Bash","state":"succeeded"}`
	var call ToolCall
	if err := json.Unmarshal([]byte(raw), &call); err != nil {
		t.Fatalf("Unmarshal(%s): %v", raw, err)
	}
	want := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}
	if !sameWire(call, want) {
		t.Fatalf("Unmarshal(%s) = %+v, want %+v", raw, call, want)
	}
}

func TestEventWithToolCallKeepsWireForm(t *testing.T) {
	want := Event{Body: StatusToolEvent{ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted}}}
	const wantJSON = `{"t":"status","tool_call":{"id":"c1","tool":"Bash","state":"started"}}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Event
		err := json.Unmarshal(raw, &got)
		status, isStatus := got.Body.(StatusToolEvent)
		if err == nil && (!isStatus || status.ToolCall == nil || !sameWire(*status.ToolCall, *bodyAs[StatusToolEvent](t, want.Body).ToolCall)) {
			t.Fatalf("Event decoded ToolCall %+v, want %+v", status.ToolCall, want.Body)
		}
		return got, err
	})
}

func TestEventWithFailedToolCallKeepsWireForm(t *testing.T) {
	want := Event{Body: StatusToolEvent{ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallFailed, Error: "exit 1"}}}
	const wantJSON = `{"t":"status","tool_call":{"id":"c1","tool":"Bash","state":"failed","error":"exit 1"}}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Event
		err := json.Unmarshal(raw, &got)
		status, isStatus := got.Body.(StatusToolEvent)
		if err == nil && (!isStatus || status.ToolCall == nil || !sameWire(*status.ToolCall, *bodyAs[StatusToolEvent](t, want.Body).ToolCall)) {
			t.Fatalf("Event decoded ToolCall %+v, want %+v", status.ToolCall, want.Body)
		}
		return got, err
	})
}

func TestEventWithoutToolCallOmitsIt(t *testing.T) {
	got, err := json.Marshal(Event{Body: StatusTextEvent{}})
	if err != nil {
		t.Fatalf("Marshal(Event without ToolCall): %v", err)
	}
	if want := `{"t":"status"}`; string(got) != want {
		t.Fatalf("Event without ToolCall marshals as %s, want %s", got, want)
	}
}

func TestEventToolCallKeepsObservedTime(t *testing.T) {
	at := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	want := Event{Body: StatusToolEvent{ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallFailed, At: at, Error: "exit 1"}}}
	const wantJSON = `{"t":"status","tool_call":{"id":"c1","tool":"Bash","state":"failed","at":"2026-11-22T10:00:00Z","error":"exit 1"}}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Event
		err := json.Unmarshal(raw, &got)
		status, isStatus := got.Body.(StatusToolEvent)
		if err == nil && (!isStatus || status.ToolCall == nil || !status.ToolCall.At.Equal(at) || status.ToolCall.State != ToolCallFailed) {
			t.Fatalf("Event decoded ToolCall %+v, want %+v", status.ToolCall, want.Body)
		}
		return got, err
	})
}

func TestToolCallMarshalRefusesMalformedCallsInEvent(t *testing.T) {
	for name, call := range invalidToolCalls() {
		t.Run(name, func(t *testing.T) {
			_, err := json.Marshal(Event{Body: StatusToolEvent{ToolCall: &call}})
			if !errors.Is(err, ErrInvalidToolCall) {
				t.Fatalf("Marshal(Event with %s) error = %v, want ErrInvalidToolCall", name, err)
			}
		})
	}
}

func TestEventMarshalWrapsToolCallRefusalInMarshalerError(t *testing.T) {
	_, err := json.Marshal(Event{Body: StatusToolEvent{ToolCall: &ToolCall{Tool: "Bash", State: ToolCallStarted}}})
	if !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("Marshal(Event with empty id) error = %v, want ErrInvalidToolCall", err)
	}
	if _, ok := errors.AsType[*json.MarshalerError](err); !ok {
		t.Fatalf("Marshal(Event with empty id) error = %v, want a *json.MarshalerError", err)
	}
}

func TestToolCallMarshalDirectRefusalNamesNoGoType(t *testing.T) {
	call := ToolCall{Tool: "Bash", State: ToolCallStarted}
	_, err := call.MarshalJSON()
	if !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("MarshalJSON(empty id) error = %v, want ErrInvalidToolCall", err)
	}
	if strings.Contains(err.Error(), "contracts.") {
		t.Fatalf("MarshalJSON(empty id) error = %q, want no Go type name", err)
	}
}

func TestToolCallMarshalRoundTripsValidCalls(t *testing.T) {
	at := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	cases := map[string]ToolCall{
		"started":                            {ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallStarted},
		"started with skill":                 {ID: "c1", Tool: "Skill", Skill: "release notes", State: ToolCallStarted},
		"succeeded":                          {ID: "c1", Tool: "Bash", State: ToolCallSucceeded},
		"failed with error":                  {ID: "c1", Tool: "Bash", State: ToolCallFailed, Error: "exit 1"},
		"failed with stamped at":             {ID: "c1", Tool: "Bash", State: ToolCallFailed, At: at, Error: "exit 1"},
		"stamped at +02:00 with nanoseconds": {ID: "c1", Tool: "Bash", State: ToolCallFailed, At: time.Date(2026, 11, 22, 12, 0, 0, 123456789, time.FixedZone("cest", 2*60*60)), Error: "exit 1"},
		"stamped at -05:30":                  {ID: "c1", Tool: "Bash", State: ToolCallFailed, At: time.Date(2026, 11, 22, 4, 30, 0, 0, time.FixedZone("ist", -(5*60+30)*60)), Error: "exit 1"},
		"year 0":                             {ID: "c1", Tool: "Bash", State: ToolCallFailed, At: time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC), Error: "exit 1"},
		"year 9999":                          {ID: "c1", Tool: "Bash", State: ToolCallFailed, At: time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC), Error: "exit 1"},
		"succeeded with output size":         {ID: "c1", Tool: "Bash", State: ToolCallSucceeded, OutputBytes: sizeOf(4096)},
		"failed with output size":            {ID: "c1", Tool: "Bash", State: ToolCallFailed, Error: "exit 1", OutputBytes: sizeOf(17)},
		"succeeded with measured empty size": {ID: "c1", Tool: "Bash", State: ToolCallSucceeded, OutputBytes: sizeOf(0)},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(want)
			if err != nil {
				t.Fatalf("Marshal(%s): %v", name, err)
			}
			var got ToolCall
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("Unmarshal(%s): %v", raw, err)
			}
			if !sameToolCall(got, want) {
				t.Fatalf("round trip of %s = %+v, want %+v", raw, got, want)
			}
		})
	}
}

func sizeOf(bytes int) *int {
	return &bytes
}

func sameSize(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func sameToolCall(a, b ToolCall) bool {
	_, aOffset := a.At.Zone()
	_, bOffset := b.At.Zone()
	return a.ID == b.ID && a.Tool == b.Tool && a.Detail == b.Detail && a.Skill == b.Skill && a.State == b.State &&
		a.Error == b.Error && sameSize(a.OutputBytes, b.OutputBytes) && a.At.Equal(b.At) && aOffset == bOffset
}

func TestToolCallUnmarshalReadsOutputBytesFromItsWireKey(t *testing.T) {
	const raw = `{"id":"c1","tool":"Bash","state":"succeeded","output_bytes":42}`
	var call ToolCall
	if err := json.Unmarshal([]byte(raw), &call); err != nil {
		t.Fatalf("Unmarshal(%s): %v", raw, err)
	}
	if !sameSize(call.OutputBytes, sizeOf(42)) {
		t.Fatalf("Unmarshal(%s).OutputBytes = %v, want 42", raw, call.OutputBytes)
	}
}

func TestToolCallOmitsOutputBytesWhenNotMeasured(t *testing.T) {
	raw, err := json.Marshal(ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if strings.Contains(string(raw), "output_bytes") {
		t.Fatalf("Marshal of an unmeasured call = %s, want no output_bytes key", raw)
	}
}

func TestToolCallWritesOutputBytesZeroWhenMeasuredEmpty(t *testing.T) {
	raw, err := json.Marshal(ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded, OutputBytes: sizeOf(0)})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"output_bytes":0`) {
		t.Fatalf("Marshal of a measured empty result = %s, want output_bytes:0", raw)
	}
}

func TestToolCallDecodesAbsentOutputBytesAsNotMeasured(t *testing.T) {
	var call ToolCall
	if err := json.Unmarshal([]byte(`{"id":"c1","tool":"Bash","state":"succeeded"}`), &call); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if call.OutputBytes != nil {
		t.Fatalf("absent output_bytes decoded as %d, want nil", *call.OutputBytes)
	}
}

func TestToolCallValidateRefusesOutputBytesOnAStartedCall(t *testing.T) {
	call := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted, OutputBytes: sizeOf(1)}
	if err := call.Validate(); !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("Validate(started with output size) = %v, want ErrInvalidToolCall", err)
	}
}

func TestToolCallRefusalsDoNotEchoDetail(t *testing.T) {
	const secret = "token=sk-live-7f3a9c"
	started := ToolCall{ID: "c1", Tool: "Bash", Detail: secret, State: ToolCallStarted}
	cases := map[string]error{
		"event detail differs from call": BackendEvent{Kind: BackendKindTool, Tool: "Bash", Detail: "ls", ToolCall: &started}.ValidateToolCall(),
		"detail on a finished call":      ToolCall{ID: "c1", Tool: "Bash", Detail: secret, State: ToolCallSucceeded}.Validate(),
		"tool_done carrying a detail":    BackendEvent{Kind: BackendKindToolDone, Detail: secret, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}}.ValidateToolCall(),
		"unmarshal of a finished detail": unmarshalErr(`{"id":"c1","tool":"Bash","state":"succeeded","detail":"` + secret + `"}`),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			echotest.RequireRefusalWithoutEcho(t, err, ErrInvalidToolCall, secret)
		})
	}
}

func unmarshalErr(raw string) error {
	var call ToolCall
	return json.Unmarshal([]byte(raw), &call)
}

func TestToolCallUnmarshalRefusesUnknownStateWithBothSentinels(t *testing.T) {
	const raw = `{"id":"c1","tool":"Bash","state":"running"}`
	var call ToolCall
	err := json.Unmarshal([]byte(raw), &call)
	if !errors.Is(err, ErrInvalidToolCall) || !errors.Is(err, ErrUnknownToolCallState) {
		t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall and ErrUnknownToolCallState", raw, err)
	}
}

func TestToolCallUnmarshalRefusesWrongJSONTypeWithoutGoNames(t *testing.T) {
	const secret = "token=sk-live-7f3a9c"
	cases := map[string]string{
		"fields of the wrong type":      `{"id":true,"tool":"Bash","state":5,"at":5}`,
		"a value that is not an object": `5`,
		"secret in a wrong type":        `{"id":"c1","tool":"Bash","state":"started","detail":["` + secret + `"]}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			var call ToolCall
			err := json.Unmarshal([]byte(raw), &call)
			if !errors.Is(err, ErrInvalidToolCall) {
				t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall", raw, err)
			}
			for _, leak := range []string{"toolCallInput", "true", "5"} {
				if strings.Contains(err.Error(), leak) {
					t.Fatalf("Unmarshal(%s) error %q contains %q", raw, err, leak)
				}
			}
			echotest.RequireNoSecretFragment(t, err.Error(), secret)
		})
	}
}

func TestToolCallUnmarshalNamesWrongTypeFieldInWireSpelling(t *testing.T) {
	const raw = `{"ID":true,"tool":"Bash","state":"started"}`
	var call ToolCall
	err := json.Unmarshal([]byte(raw), &call)
	if !errors.Is(err, ErrInvalidToolCall) || !strings.Contains(err.Error(), "id has the wrong JSON type") {
		t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall naming id in its wire spelling", raw, err)
	}
}

func TestToolCallUnmarshalRefusesErrorOnStartedCall(t *testing.T) {
	const raw = `{"id":"c1","tool":"Bash","state":"started","error":"exit 1"}`
	var call ToolCall
	if err := json.Unmarshal([]byte(raw), &call); !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall", raw, err)
	}
}

func TestEventUnmarshalRefusesInvalidToolCall(t *testing.T) {
	cases := map[string]string{
		"empty id":      `{"t":"status","tool_call":{"id":"","tool":"Bash","state":"started"}}`,
		"unknown state": `{"t":"status","tool_call":{"id":"c1","tool":"Bash","state":"running"}}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			var event Event
			if err := json.Unmarshal([]byte(raw), &event); !errors.Is(err, ErrInvalidToolCall) {
				t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall", raw, err)
			}
		})
	}
}

func TestBackendEventValidateToolCallRefusesBrokenShapes(t *testing.T) {
	started := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted}
	finished := ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}
	cases := map[string]BackendEvent{
		"call that fails its own validation":   {Kind: BackendKindTool, Tool: "Bash", ToolCall: &ToolCall{Tool: "Bash", State: ToolCallStarted}},
		"start carrying a finished call":       {Kind: BackendKindTool, Tool: "Bash", ToolCall: &finished},
		"start whose tool differs from call":   {Kind: BackendKindTool, Tool: "Read", ToolCall: &started},
		"start whose detail differs from call": {Kind: BackendKindTool, Tool: "Bash", Detail: "rm -rf x", ToolCall: &ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallStarted}},
		"start with a stamped at":              {Kind: BackendKindTool, Tool: "Bash", ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted, At: time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)}},
		"result without a call":                {Kind: BackendKindToolDone},
		"result still started":                 {Kind: BackendKindToolDone, ToolCall: &started},
		"result with tool on the event":        {Kind: BackendKindToolDone, Tool: "Bash", ToolCall: &finished},
		"result with detail on the event":      {Kind: BackendKindToolDone, Detail: "ls", ToolCall: &finished},
		"result with detail on the call":       {Kind: BackendKindToolDone, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallSucceeded}},
		"result with a stamped at":             {Kind: BackendKindToolDone, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded, At: time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)}},
		"text carrying a call":                 {Kind: "text", ToolCall: &started},
	}
	for name, event := range cases {
		t.Run(name, func(t *testing.T) {
			if err := event.ValidateToolCall(); !errors.Is(err, ErrInvalidToolCall) {
				t.Fatalf("ValidateToolCall() = %v, want ErrInvalidToolCall", err)
			}
		})
	}
}

func TestBackendEventValidateToolCallAcceptsWellFormedShapes(t *testing.T) {
	cases := map[string]BackendEvent{
		"start without a call":                      {Kind: BackendKindTool, Tool: "Bash", Detail: "ls"},
		"start with its shim and a call":            {Kind: BackendKindTool, Tool: "Bash", Detail: "ls", ToolCall: &ToolCall{ID: "c1", Tool: "Bash", Detail: "ls", State: ToolCallStarted}},
		"start with matching shim and empty detail": {Kind: BackendKindTool, Tool: "Bash", ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted}},
		"result succeeded":                          {Kind: BackendKindToolDone, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}},
		"result failed with error":                  {Kind: BackendKindToolDone, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallFailed, Error: "exit 1"}},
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

func TestEventRefusesMalformedToolCallWire(t *testing.T) {
	var got Event
	const wrongType = `{"t":"status","tool_call":{"id":5,"tool":"Bash","state":"started"}}`
	if err := json.Unmarshal([]byte(wrongType), &got); !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall", wrongType, err)
	}
	const truncated = `{"t":"status","tool_call":{"id":"c1"`
	err := json.Unmarshal([]byte(truncated), &got)
	if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
		t.Fatalf("Unmarshal(%s) error = %v, want *json.SyntaxError", truncated, err)
	}
	if errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("Unmarshal(%s) error = %v, a syntax error must not match ErrInvalidToolCall", truncated, err)
	}
}

func TestToolCallUnmarshalMethodReturnsSyntaxErrorUnwrapped(t *testing.T) {
	const truncated = `{"id":"c1"`
	var call ToolCall
	err := call.UnmarshalJSON([]byte(truncated))
	if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
		t.Fatalf("UnmarshalJSON(%s) error = %v, want *json.SyntaxError", truncated, err)
	}
	if errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("UnmarshalJSON(%s) error = %v, a syntax error must not match ErrInvalidToolCall", truncated, err)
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
			want: []error{ErrInvalidToolCall, ErrUnknownToolCallState},
		},
		"secret in at": {
			raw:  `{"id":"c1","tool":"Bash","state":"started","at":"` + secret + `"}`,
			want: []error{ErrInvalidToolCall},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var call ToolCall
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
		"tool on a start":         BackendEvent{Kind: BackendKindTool, Tool: secret, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted}}.ValidateToolCall(),
		"tool on tool_done":       BackendEvent{Kind: BackendKindToolDone, Tool: secret, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallSucceeded}}.ValidateToolCall(),
		"error on a started call": ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted, Error: secret}.Validate(),
		"kind of the event":       BackendEvent{Kind: secret, ToolCall: &ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted}}.ValidateToolCall(),
	}
	for name, err := range refusals {
		t.Run(name, func(t *testing.T) {
			echotest.RequireRefusalWithoutEcho(t, err, ErrInvalidToolCall, secret)
		})
	}
	_, err := ParseToolCallState(secret)
	if !errors.Is(err, ErrUnknownToolCallState) {
		t.Fatalf("ParseToolCallState(secret) error = %v, want ErrUnknownToolCallState", err)
	}
	echotest.RequireNoSecretFragment(t, err.Error(), secret)
}

func TestToolCallMeasuresMarshalOnlyWhenTheBackendKnowsThem(t *testing.T) {
	zero := 0
	ten := 10
	call := ToolCall{ID: "c1", Tool: "edit", State: ToolCallStarted, Added: &zero, Removed: &ten, Paths: []string{"a.go"}}
	raw, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, want := range []string{`"added":0`, `"removed":10`, `"paths":["a.go"]`} {
		if !strings.Contains(got, want) {
			t.Fatalf("wire %s lacks %s", got, want)
		}
	}
	for _, absent := range []string{`"results"`, `"files"`, `"lines"`} {
		if strings.Contains(got, absent) {
			t.Fatalf("wire %s carries %s although the backend did not know it", got, absent)
		}
	}
}

func TestToolCallValidateRefusesANegativeMeasure(t *testing.T) {
	negative := -1
	measures := map[string]ToolCall{
		"added":   {Added: &negative},
		"removed": {Removed: &negative},
		"results": {Results: &negative},
		"files":   {Files: &negative},
		"lines":   {Lines: &negative},
	}
	for name, call := range measures {
		call.ID, call.Tool, call.State = "c1", "edit", ToolCallStarted
		if err := call.Validate(); !errors.Is(err, ErrInvalidToolCall) {
			t.Fatalf("negative %s: Validate() = %v, want ErrInvalidToolCall", name, err)
		}
	}
}

func sameWire(one, other ToolCall) bool {
	oneWire, oneErr := json.Marshal(one)
	otherWire, otherErr := json.Marshal(other)
	return oneErr == nil && otherErr == nil && slices.Equal(oneWire, otherWire)
}

func TestToolCallWritesSkillOnStartedCall(t *testing.T) {
	raw, err := json.Marshal(ToolCall{ID: "c1", Tool: "Skill", Skill: "lint", State: ToolCallStarted})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	const want = `{"id":"c1","tool":"Skill","skill":"lint","state":"started"}`
	if string(raw) != want {
		t.Fatalf("Marshal of a started call with skill = %s, want %s", raw, want)
	}
}

func TestToolCallOmitsSkillWhenAbsent(t *testing.T) {
	raw, err := json.Marshal(ToolCall{ID: "c1", Tool: "Bash", State: ToolCallStarted})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if strings.Contains(string(raw), "skill") {
		t.Fatalf("Marshal of a call without skill = %s, want no skill key", raw)
	}
}

func TestToolCallUnmarshalReadsSkillFromItsWireKey(t *testing.T) {
	const raw = `{"id":"c1","tool":"Skill","state":"started","skill":"lint"}`
	var call ToolCall
	if err := json.Unmarshal([]byte(raw), &call); err != nil {
		t.Fatalf("Unmarshal(%s): %v", raw, err)
	}
	if call.Skill != "lint" {
		t.Fatalf("Unmarshal(%s).Skill = %q, want lint", raw, call.Skill)
	}
}

func TestToolCallUnmarshalNamesWrongTypeSkillInWireSpelling(t *testing.T) {
	const raw = `{"id":"c1","tool":"Skill","state":"started","skill":["lint"]}`
	var call ToolCall
	err := json.Unmarshal([]byte(raw), &call)
	if !errors.Is(err, ErrInvalidToolCall) || !strings.Contains(err.Error(), "skill has the wrong JSON type") {
		t.Fatalf("Unmarshal(%s) error = %v, want ErrInvalidToolCall naming skill in its wire spelling", raw, err)
	}
}

func TestToolCallRefusalsDoNotEchoSkill(t *testing.T) {
	const secret = "token=sk-live-7f3a9c"
	cases := map[string]error{
		"skill on a finished call":  ToolCall{ID: "c1", Tool: "Skill", Skill: secret, State: ToolCallSucceeded}.Validate(),
		"skill with a control char": ToolCall{ID: "c1", Tool: "Skill", Skill: secret + "\n", State: ToolCallStarted}.Validate(),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			echotest.RequireRefusalWithoutEcho(t, err, ErrInvalidToolCall, secret)
		})
	}
}
