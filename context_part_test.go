package contracts

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestEventInjectedPartsKeepTheirWire(t *testing.T) {
	want := ReplyEvent{Injected: []InjectedPart{
		{Part: ContextMemory, Tokens: 1200},
		{Part: ContextSkills, Tokens: 340},
	}}
	raw, err := json.Marshal(Event{Body: want})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const wire = `{"t":"reply","done":true,"injected":[{"part":"memory","tokens":1200},{"part":"skills","tokens":340}]}`
	if string(raw) != wire {
		t.Fatalf("wire JSON:\n got %s\nwant %s", raw, wire)
	}
	got, err := DecodeEvent(raw)
	if err != nil {
		t.Fatalf("DecodeEvent() error = %v", err)
	}
	reply, ok := got.Body.(ReplyEvent)
	if !ok {
		t.Fatalf("decoded body = %T, want ReplyEvent", got.Body)
	}
	gotInjected := reply.Injected
	if len(gotInjected) != 2 || !sameInjectedPart(gotInjected[0], want.Injected[0]) || !sameInjectedPart(gotInjected[1], want.Injected[1]) {
		t.Fatalf("decoded injected = %+v, want %+v", gotInjected, want.Injected)
	}
}

func TestDecodeEventKeepsAnInjectedPartItDoesNotKnow(t *testing.T) {
	got, err := DecodeEvent([]byte(`{"t":"reply","done":true,"injected":[{"part":"routines","tokens":80}]}`))
	if err != nil {
		t.Fatalf("DecodeEvent() error = %v", err)
	}
	reply, ok := got.Body.(ReplyEvent)
	if !ok {
		t.Fatalf("decoded body = %T, want ReplyEvent", got.Body)
	}
	if injected := reply.Injected; len(injected) != 1 || !sameInjectedPart(injected[0], InjectedPart{Part: "routines", Tokens: 80}) {
		t.Fatalf("decoded injected = %+v, want the unknown part kept", injected)
	}
}

func TestDecodeEventNamesAWrongInjectedTypeByItsWireName(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"reply","injected":[{"part":"memory","tokens":"many"}]}`))
	if !errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("error = %v, want it to match ErrInvalidEvent", err)
	}
	if !errors.Is(err, ErrInvalidInjectedPart) {
		t.Fatalf("error = %v, want it to match ErrInvalidInjectedPart", err)
	}
	requireNamedWireType(t, err, ErrInvalidEvent, "injected")
}

func TestInjectedPartDecodedAloneNamesItsWrongField(t *testing.T) {
	var part InjectedPart
	err := json.Unmarshal([]byte(`{"part":"memory","tokens":"x"}`), &part)
	requireNamedWireType(t, err, ErrInvalidInjectedPart, "tokens")
	if msg := err.Error(); strings.Contains(msg, "injected.") || strings.Contains(msg, "injectedPartWire") {
		t.Fatalf("message %q exposes the event path or the internal wire type", msg)
	}
}

func TestInjectedPartWhollyWrongTypeNamesThePart(t *testing.T) {
	var part InjectedPart
	err := json.Unmarshal([]byte(`"x"`), &part)
	if !errors.Is(err, ErrInvalidInjectedPart) {
		t.Fatalf("error = %v, want it to match ErrInvalidInjectedPart", err)
	}
	const want = "invalid injected part: part has the wrong JSON type"
	if got := err.Error(); got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}
}

func TestInjectedPartWire(t *testing.T) {
	tests := []struct {
		name  string
		value InjectedPart
		wire  string
	}{
		{name: "an absent count is unknown", value: InjectedPart{Part: ContextSkills, Tokens: 340}, wire: `{"part":"skills","tokens":340}`},
		{name: "a present zero is a block with no entry", value: InjectedPart{Part: ContextMemory, Tokens: 120, Items: sizeOf(0)}, wire: `{"part":"memory","tokens":120,"items":0}`},
		{name: "a counted list keeps its items", value: InjectedPart{Part: ContextMemory, Tokens: 120, Items: sizeOf(12)}, wire: `{"part":"memory","tokens":120,"items":12}`},
		{name: "an empty block costs no tokens", value: InjectedPart{Part: ContextTurn, Tokens: 0}, wire: `{"part":"turn","tokens":0}`},
		{name: "counted keys name each recalled memory", value: InjectedPart{Part: ContextMemory, Tokens: 120, Items: sizeOf(2), Keys: []string{"deploy/rollback", "ops/alerts"}}, wire: `{"part":"memory","tokens":120,"items":2,"keys":["deploy/rollback","ops/alerts"]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(raw) != tc.wire {
				t.Fatalf("wire JSON:\n got %s\nwant %s", raw, tc.wire)
			}
			var got InjectedPart
			if err := json.Unmarshal([]byte(tc.wire), &got); err != nil {
				t.Fatalf("json.Unmarshal() error = %v", err)
			}
			if !sameInjectedPart(got, tc.value) {
				t.Fatalf("decoded = %+v, want %+v", got, tc.value)
			}
		})
	}
}

func TestInjectedPartRefusesANegativeCounts(t *testing.T) {
	tests := []struct {
		name     string
		value    InjectedPart
		part     string
		event    string
		sentinel error
		notWant  error
	}{
		{
			name:     "an item count of minus three",
			value:    InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(-3)},
			part:     `{"part":"memory","tokens":1,"items":-3}`,
			event:    `{"t":"reply","injected":[{"part":"memory","tokens":1,"items":-3}]}`,
			sentinel: ErrNegativeInjectedItems,
			notWant:  ErrNegativeInjectedTokens,
		},
		{
			name:     "an item count of minus one",
			value:    InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(-1)},
			part:     `{"part":"memory","tokens":1,"items":-1}`,
			event:    `{"t":"reply","injected":[{"part":"memory","tokens":1,"items":-1}]}`,
			sentinel: ErrNegativeInjectedItems,
			notWant:  ErrNegativeInjectedTokens,
		},
		{
			name:     "a token size of minus one",
			value:    InjectedPart{Part: ContextMemory, Tokens: -1},
			part:     `{"part":"memory","tokens":-1}`,
			event:    `{"t":"reply","injected":[{"part":"memory","tokens":-1}]}`,
			sentinel: ErrNegativeInjectedTokens,
			notWant:  ErrNegativeInjectedItems,
		},
		{
			name:     "a token size of minus two hundred with a counted list",
			value:    InjectedPart{Part: ContextMemory, Tokens: -200, Items: sizeOf(2)},
			part:     `{"part":"memory","tokens":-200,"items":2}`,
			event:    `{"t":"reply","injected":[{"part":"memory","tokens":-200,"items":2}]}`,
			sentinel: ErrNegativeInjectedTokens,
			notWant:  ErrNegativeInjectedItems,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			matchesOnly := func(err error) bool {
				return errors.Is(err, tc.sentinel) && !errors.Is(err, tc.notWant)
			}
			if _, err := json.Marshal(tc.value); !matchesOnly(err) {
				t.Fatalf("json.Marshal() = %v, want %v and not %v", err, tc.sentinel, tc.notWant)
			}
			if _, err := json.Marshal(Event{Body: ReplyEvent{Injected: []InjectedPart{tc.value}}}); !matchesOnly(err) {
				t.Fatalf("json.Marshal(event) = %v, want %v and not %v", err, tc.sentinel, tc.notWant)
			}
			var part InjectedPart
			if err := json.Unmarshal([]byte(tc.part), &part); !matchesOnly(err) {
				t.Fatalf("json.Unmarshal() = %v, want %v and not %v", err, tc.sentinel, tc.notWant)
			}
			_, err := DecodeEvent([]byte(tc.event))
			if !errors.Is(err, ErrInvalidEvent) || !matchesOnly(err) {
				t.Fatalf("DecodeEvent() = %v, want ErrInvalidEvent, %v and not %v", err, tc.sentinel, tc.notWant)
			}
		})
	}
}

func TestInjectedPartRefusesKeysThatDoNotNameOneEntryEach(t *testing.T) {
	tests := []struct {
		name  string
		value InjectedPart
		wire  string
	}{
		{name: "keys without a count", value: InjectedPart{Part: ContextMemory, Tokens: 1, Keys: []string{"a"}}, wire: `{"part":"memory","tokens":1,"keys":["a"]}`},
		{name: "fewer keys than items", value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(2), Keys: []string{"a"}}, wire: `{"part":"memory","tokens":1,"items":2,"keys":["a"]}`},
		{name: "more keys than items", value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(1), Keys: []string{"a", "b"}}, wire: `{"part":"memory","tokens":1,"items":1,"keys":["a","b"]}`},
		{name: "an empty key", value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(2), Keys: []string{"a", ""}}, wire: `{"part":"memory","tokens":1,"items":2,"keys":["a",""]}`},
		{name: "a key twice", value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(2), Keys: []string{"a", "a"}}, wire: `{"part":"memory","tokens":1,"items":2,"keys":["a","a"]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := json.Marshal(tc.value); !errors.Is(err, ErrInvalidInjectedKeys) {
				t.Fatalf("json.Marshal() = %v, want ErrInvalidInjectedKeys", err)
			}
			if _, err := json.Marshal(Event{Body: ReplyEvent{Injected: []InjectedPart{tc.value}}}); !errors.Is(err, ErrInvalidInjectedKeys) {
				t.Fatalf("json.Marshal(event) = %v, want ErrInvalidInjectedKeys", err)
			}
			var part InjectedPart
			if err := json.Unmarshal([]byte(tc.wire), &part); !errors.Is(err, ErrInvalidInjectedKeys) {
				t.Fatalf("json.Unmarshal() = %v, want ErrInvalidInjectedKeys", err)
			}
			event := `{"t":"reply","injected":[` + tc.wire + `]}`
			if _, err := DecodeEvent([]byte(event)); !errors.Is(err, ErrInvalidEvent) || !errors.Is(err, ErrInvalidInjectedKeys) {
				t.Fatalf("DecodeEvent() = %v, want ErrInvalidEvent and ErrInvalidInjectedKeys", err)
			}
		})
	}
}

func TestInjectedPartKeysWrongTypeNamesTheKeysField(t *testing.T) {
	_, err := DecodeEvent([]byte(`{"t":"reply","injected":[{"part":"memory","tokens":1,"items":1,"keys":"a"}]}`))
	requireNamedWireType(t, err, ErrInvalidEvent, "injected")
	var part InjectedPart
	requireNamedWireType(t, json.Unmarshal([]byte(`{"part":"memory","tokens":1,"keys":3}`), &part), ErrInvalidInjectedPart, "keys")
}

func sameInjectedPart(a, b InjectedPart) bool {
	return a.Part == b.Part && a.Tokens == b.Tokens && sameSize(a.Items, b.Items) && slices.Equal(a.Keys, b.Keys)
}
