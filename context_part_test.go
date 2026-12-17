package contracts

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestEventInjectedPartsKeepTheirWire(t *testing.T) {
	want := Event{T: "reply", Done: true, Injected: []InjectedPart{
		{Part: ContextMemory, Tokens: 1200},
		{Part: ContextSkills, Tokens: 340},
	}}
	raw, err := json.Marshal(want)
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
	if len(got.Injected) != 2 || !sameInjectedPart(got.Injected[0], want.Injected[0]) || !sameInjectedPart(got.Injected[1], want.Injected[1]) {
		t.Fatalf("decoded injected = %+v, want %+v", got.Injected, want.Injected)
	}
}

func TestDecodeEventKeepsAnInjectedPartItDoesNotKnow(t *testing.T) {
	got, err := DecodeEvent([]byte(`{"t":"reply","done":true,"injected":[{"part":"routines","tokens":80}]}`))
	if err != nil {
		t.Fatalf("DecodeEvent() error = %v", err)
	}
	if len(got.Injected) != 1 || !sameInjectedPart(got.Injected[0], InjectedPart{Part: "routines", Tokens: 80}) {
		t.Fatalf("decoded injected = %+v, want the unknown part kept", got.Injected)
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

func TestInjectedPartItemsWire(t *testing.T) {
	tests := []struct {
		name  string
		value InjectedPart
		wire  string
	}{
		{name: "an absent count is unknown", value: InjectedPart{Part: ContextSkills, Tokens: 340}, wire: `{"part":"skills","tokens":340}`},
		{name: "a present zero is an empty list", value: InjectedPart{Part: ContextMemory, Tokens: 120, Items: sizeOf(0)}, wire: `{"part":"memory","tokens":120,"items":0}`},
		{name: "a counted list keeps its items", value: InjectedPart{Part: ContextMemory, Tokens: 120, Items: sizeOf(12)}, wire: `{"part":"memory","tokens":120,"items":12}`},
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

func TestInjectedPartRefusesANegativeItemCount(t *testing.T) {
	tests := []struct {
		name  string
		value InjectedPart
		part  string
		event string
	}{
		{
			name:  "a count of minus three",
			value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(-3)},
			part:  `{"part":"memory","tokens":1,"items":-3}`,
			event: `{"t":"reply","injected":[{"part":"memory","tokens":1,"items":-3}]}`,
		},
		{
			name:  "a count of minus one",
			value: InjectedPart{Part: ContextMemory, Tokens: 1, Items: sizeOf(-1)},
			part:  `{"part":"memory","tokens":1,"items":-1}`,
			event: `{"t":"reply","injected":[{"part":"memory","tokens":1,"items":-1}]}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := json.Marshal(tc.value); !errors.Is(err, ErrNegativeInjectedItems) {
				t.Fatalf("json.Marshal() = %v, want ErrNegativeInjectedItems", err)
			}
			var part InjectedPart
			if err := json.Unmarshal([]byte(tc.part), &part); !errors.Is(err, ErrNegativeInjectedItems) {
				t.Fatalf("json.Unmarshal() = %v, want ErrNegativeInjectedItems", err)
			}
			_, err := DecodeEvent([]byte(tc.event))
			if !errors.Is(err, ErrInvalidEvent) || !errors.Is(err, ErrNegativeInjectedItems) {
				t.Fatalf("DecodeEvent() = %v, want ErrInvalidEvent and ErrNegativeInjectedItems", err)
			}
		})
	}
}

func TestEventRefusesAnInjectedPartWithANegativeCountOnEncode(t *testing.T) {
	event := Event{T: "reply", Done: true, Injected: []InjectedPart{{Part: ContextMemory, Tokens: 1, Items: sizeOf(-3)}}}
	if _, err := json.Marshal(event); !errors.Is(err, ErrNegativeInjectedItems) {
		t.Fatalf("json.Marshal(event) = %v, want ErrNegativeInjectedItems", err)
	}
}

func sameInjectedPart(a, b InjectedPart) bool {
	return a.Part == b.Part && a.Tokens == b.Tokens && sameSize(a.Items, b.Items)
}
