package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/echotest"
)

func richEvent() Event {
	return Event{
		SessionIncarnation: "session-42-v3", TurnID: "turn-8f31", Agent: "reviewer", AtMillis: 1795000000123,
		Body: ReplyEvent{
			Text: "done", Outcome: TurnInterrupted,
			Spend:    Spend{Cost: 0.0042, Tokens: 55, TokensIn: 30, CacheRead: 12, CacheCreate: 3, Models: []ModelUsage{{Model: "opus", In: 30, Out: 55, Cost: 0.004}}},
			Injected: []InjectedPart{{Part: ContextMemory, Tokens: 120}},
			Resume:   "resume-1", Project: "acme",
			Summary: &TurnSummary{Files: new(3), Tests: TestsPassed, DurationMs: new(int64(42000)), ReadyToPush: true},
		},
	}
}

const everyWireField = `{"t":"input","who":"alice","origin":"discord","from":"lead","author_id":"42","message_id":"m-1","text":"done","notice":{"code":55,"args":[{"name":"Name","kind":1,"value":"notion"}]},"value":"2","done":true,"outcome":"interrupted","cost":0.0042,"tokens":55,"tokens_in":30,"cache_read":12,"cache_create":3,"models":[{"model":"opus","in":30,"out":55,"cost":0.004}],"injected":[{"part":"memory","tokens":120}],"resume":"resume-1","project":"acme","attachments":["shot.png"],"turn":{"place":{"platform":"Discord","platform_kind":"discord","server":"herrscher","room":"general","room_kind":"channel"},"speaker":{"name":"alice","id":"42"},"shared":true,"opening":true},"summary":{"files":3,"tests":"passed","duration_ms":42000,"ready_to_push":true},"session_incarnation":"session-42-v3","turn_id":"turn-8f31","agent":"reviewer","delegated":true,"coordination":{"kind":"delegated","source_session":"lead"},"queue":{"op":"added"},"todos":[{"text":"write the test","state":"doing"}],"subagent":{"id":"sub-1","name":"scout","kind":"explore","state":"active"},"tool_call":{"id":"call-1","tool":"bash","detail":"go test","state":"started","at":"2026-11-22T10:30:15.25+01:00"},"at_ms":1795000000123}`

func TestEventRoundTripKeepsEveryField(t *testing.T) {
	encoded, err := json.Marshal(richEvent())
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	got, err := DecodeEvent(encoded)
	if err != nil {
		t.Fatalf("DecodeEvent(%s) error = %v", encoded, err)
	}
	again, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal(decoded) error = %v", err)
	}
	if !bytes.Equal(again, encoded) {
		t.Fatalf("round trip changed the event:\n got %s\nwant %s", again, encoded)
	}
}

func TestEveryWireFieldOfAnEventHasAType(t *testing.T) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(everyWireField), &fields); err != nil {
		t.Fatalf("Unmarshal(fields) error = %v", err)
	}
	if got := len(fields); got != len(eventWireFields()) {
		t.Fatalf("sample names %d fields, the wire has %d", got, len(eventWireFields()))
	}
}

func TestEventFrameDecodesFlatAndKeepsItsStamp(t *testing.T) {
	var frame EventFrame
	if err := json.Unmarshal([]byte(`{"t":"reply","done":true,"protocol":1,"session":"s1","seq":7,"turn_id":"turn-1"}`), &frame); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if frame.Session != "s1" || frame.Seq != 7 || frame.Protocol != 1 || frame.TurnID != "turn-1" {
		t.Fatalf("frame = %+v, want the session, seq, protocol and turn read flat", frame)
	}
	if _, ok := frame.Body.(ReplyEvent); !ok {
		t.Fatalf("Body = %T, want ReplyEvent", frame.Body)
	}
}

func TestDecodeEventRefusesAWrongJSONTypeByItsWireName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		field string
	}{
		{name: "top level field", input: `{"t":5}`, field: "t"},
		{name: "misspelled key is canonical", input: `{"T":5}`, field: "t"},
		{name: "nested in coordination", input: `{"t":"reply","coordination":{"kind":5}}`, field: "coordination"},
		{name: "nested in todos", input: `{"t":"reply","todos":[{"text":5}]}`, field: "todos"},
		{name: "exponent integer", input: `{"t":"x","tokens":1e5}`, field: "tokens"},
		{name: "integer written as a decimal", input: `{"t":"x","tokens":1.0}`, field: "tokens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeEvent([]byte(tt.input))
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("DecodeEvent(%s) = %v, want ErrInvalidEvent", tt.input, err)
			}
			msg := err.Error()
			if !strings.Contains(msg, tt.field+" has the wrong JSON type") {
				t.Fatalf("message %q does not name the wire field %q", msg, tt.field)
			}
			if strings.Contains(msg, "Event") || strings.Contains(msg, "contracts.") {
				t.Fatalf("message %q names a Go type", msg)
			}
		})
	}
}

func TestDecodeEventNamesAnOutOfRangeNumberWithoutItsValue(t *testing.T) {
	tests := []struct {
		name  string
		input string
		field string
		value string
	}{
		{name: "top level integer", input: `{"t":"x","tokens":99999999999999999999}`, field: "tokens", value: "99999999999999999999"},
		{name: "nested integer", input: `{"t":"x","models":[{"model":"m","in":99999999999999999999}]}`, field: "models", value: "99999999999999999999"},
		{name: "float beyond float64", input: `{"t":"reply","cost":1e400}`, field: "cost", value: "1e400"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeEvent([]byte(tt.input))
			requireNamedWireRange(t, err, ErrInvalidEvent, tt.field, tt.value)
		})
	}
}

func TestDecodeEventNamesANonObjectAsEvent(t *testing.T) {
	_, err := DecodeEvent([]byte(`"reply"`))
	if !errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("DecodeEvent() = %v, want ErrInvalidEvent", err)
	}
	if msg := err.Error(); msg != "invalid event: event has the wrong JSON type" {
		t.Fatalf("message = %q, want the event wire name", msg)
	}
}

func TestDecodeEventKeepsAToolCallRefusal(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"reply","tool_call":{"id":5}}`))
	if !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("DecodeEvent() = %v, want ErrInvalidToolCall", err)
	}
	if errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("DecodeEvent() = %v, a tool call refusal must not become ErrInvalidEvent", err)
	}
	if !strings.Contains(err.Error(), "id has the wrong JSON type") {
		t.Fatalf("message %q does not name the call field", err)
	}
}

func TestDecodeEventNamesAToolCallThatIsNotAnObject(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"reply","tool_call":"` + receivedProbe + `"}`))
	if !errors.Is(err, ErrInvalidToolCall) {
		t.Fatalf("DecodeEvent() = %v, want ErrInvalidToolCall", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "tool_call has the wrong JSON type") {
		t.Fatalf("message %q does not name tool_call", msg)
	}
	echotest.RequireNoSecretFragment(t, msg, receivedProbe)
}

func TestDecodeEventLeavesASyntaxErrorUnwrapped(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"reply"`))
	if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
		t.Fatalf("DecodeEvent() = %v, want a *json.SyntaxError", err)
	}
	if errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("DecodeEvent() = %v, a syntax error must not match ErrInvalidEvent", err)
	}
}

func TestDecodeEventNullNamesNoType(t *testing.T) {
	_, err := DecodeEvent([]byte(`null`))
	if !errors.Is(err, ErrUnknownEventType) || !errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("DecodeEvent(null) = %v, want ErrInvalidEvent wrapping ErrUnknownEventType", err)
	}
}

func TestPlainUnmarshalKeepsTheStandardLibraryTypeError(t *testing.T) {
	var e Event
	err := json.Unmarshal([]byte(`{"t":5}`), &e)
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); !ok {
		t.Fatalf("json.Unmarshal() = %v, want the *json.UnmarshalTypeError of encoding/json", err)
	}
	if errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("json.Unmarshal() = %v, must not match ErrInvalidEvent: only DecodeEvent names the field", err)
	}
}

func TestDecodeEventNamesEveryWireFieldOfAWrongJSONType(t *testing.T) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(everyWireField), &fields); err != nil {
		t.Fatalf("Unmarshal(fields) error = %v", err)
	}
	for key, value := range fields {
		t.Run(key, func(t *testing.T) {
			input := fmt.Sprintf("{%q:%s}", key, wrongJSONValueFor(value))
			_, err := DecodeEvent([]byte(input))
			wantSentinel := ErrInvalidEvent
			if key == "tool_call" {
				wantSentinel = ErrInvalidToolCall
			}
			if !errors.Is(err, wantSentinel) {
				t.Fatalf("DecodeEvent(%s) = %v, want %v", input, err, wantSentinel)
			}
			if want := key + " has the wrong JSON type"; !strings.Contains(err.Error(), want) {
				t.Fatalf("DecodeEvent(%s) = %q, want it to contain %q", input, err, want)
			}
		})
	}
}

func wrongJSONValueFor(value json.RawMessage) string {
	switch value[0] {
	case '"':
		return "5"
	case '[':
		return "{}"
	default:
		return `"x"`
	}
}

func TestDecodeEventAcceptsNegativeZeroOnASignedField(t *testing.T) {
	event, err := DecodeEvent([]byte(`{"t":"chunk","tokens":-0}`))
	if err != nil {
		t.Fatalf("DecodeEvent = %v, want -0 accepted on a signed field", err)
	}
	chunk, ok := event.Body.(ChunkEvent)
	if !ok {
		t.Fatalf("decoded body = %T, want ChunkEvent", event.Body)
	}
	if chunk.Tokens != 0 {
		t.Fatalf("Tokens = %d, want 0", chunk.Tokens)
	}
}

func TestEventRoundTripKeepsTurnFailedOutcome(t *testing.T) {
	encoded, err := json.Marshal(Event{Body: ReplyEvent{Outcome: TurnFailed}})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	got, err := DecodeEvent(encoded)
	if err != nil {
		t.Fatalf("DecodeEvent(%s) error = %v", encoded, err)
	}
	reply, ok := got.Body.(ReplyEvent)
	if !ok || reply.Outcome != TurnFailed {
		t.Fatalf("decoded body = %#v, want a ReplyEvent with outcome %q", got.Body, TurnFailed)
	}
	again, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal(decoded) error = %v", err)
	}
	if !bytes.Equal(again, encoded) {
		t.Fatalf("round trip = %s, want %s", again, encoded)
	}
}

func TestEventAtMillisIsMillisecondsAndOmittedWhenUnset(t *testing.T) {
	stamped, err := json.Marshal(Event{Body: ReplyEvent{}, AtMillis: 1795000000123})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if !strings.Contains(string(stamped), `"at_ms":1795000000123`) {
		t.Fatalf("stamped event lost its instant: %s", stamped)
	}
	unset, err := json.Marshal(Event{Body: ReplyEvent{}})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if strings.Contains(string(unset), `"at_ms"`) {
		t.Fatalf("unset instant must be omitted: %s", unset)
	}
}

func TestDecodeEventRefusesAQueueOperationOutsideTheSet(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"queue","value":"q1","queue":{"op":"moved"}}`))
	if !errors.Is(err, ErrInvalidEvent) || !errors.Is(err, ErrInvalidQueueOp) {
		t.Fatalf("DecodeEvent(moved) = %v, want ErrInvalidEvent wrapping ErrInvalidQueueOp", err)
	}
}

func TestDecodeEventRefusesAQueueWithoutOperation(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"queue","value":"q1","queue":{}}`))
	if !errors.Is(err, ErrInvalidEvent) || !errors.Is(err, ErrInvalidQueueOp) {
		t.Fatalf("DecodeEvent(empty queue) = %v, want ErrInvalidEvent wrapping ErrInvalidQueueOp", err)
	}
}

func TestDecodeEventKeepsEveryQueueOperation(t *testing.T) {
	for _, op := range QueueOps() {
		event, err := DecodeEvent([]byte(`{"t":"queue","value":"q1","queue":{"op":"` + string(op) + `"}}`))
		if err != nil {
			t.Fatalf("DecodeEvent(%s) = %v", op, err)
		}
		if queue, ok := event.Body.(QueueEvent); !ok || queue.Op != op {
			t.Fatalf("DecodeEvent(%s) kept %+v, want the operation", op, event.Body)
		}
	}
}
