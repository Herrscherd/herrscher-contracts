package protocol_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestCommandResponseRefusesAnEventsSocketCode(t *testing.T) {
	var response protocol.CommandResponse
	err := json.Unmarshal([]byte(`{"protocol":1,"err":"x","code":"malformed_cursor"}`), &response)
	if !errors.Is(err, protocol.ErrInvalidErrorCode) {
		t.Fatalf("decode err = %v, want ErrInvalidErrorCode", err)
	}
}

func TestCommandResponseReadsItsOwnCodes(t *testing.T) {
	for _, code := range protocol.CommandErrorCodes() {
		var response protocol.CommandResponse
		if err := json.Unmarshal([]byte(`{"protocol":1,"err":"x","code":"`+string(code)+`"}`), &response); err != nil {
			t.Errorf("code %q: decode: %v", code, err)
		}
		if response.Code != code {
			t.Errorf("code %q read as %q", code, response.Code)
		}
	}
}

func TestParseEventErrorCodeRefusesCommandSocketCode(t *testing.T) {
	if _, err := protocol.ParseEventErrorCode(string(protocol.ErrorCommandFailed)); !errors.Is(err, protocol.ErrInvalidErrorCode) {
		t.Fatalf("err = %v, want ErrInvalidErrorCode", err)
	}
}

func TestParseCommandErrorCodeRefusesEmptyText(t *testing.T) {
	if _, err := protocol.ParseCommandErrorCode(""); !errors.Is(err, protocol.ErrInvalidErrorCode) {
		t.Fatalf("err = %v, want ErrInvalidErrorCode", err)
	}
}

func TestCommandErrorCodeMarshalRefusesUnknownCode(t *testing.T) {
	if _, err := protocol.CommandErrorCode("boom").MarshalText(); !errors.Is(err, protocol.ErrInvalidErrorCode) {
		t.Fatalf("err = %v, want ErrInvalidErrorCode", err)
	}
}

func TestCompactionFailureReadsAReasonOutsideTheSetAsUnknown(t *testing.T) {
	var failure protocol.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":"out of tokens"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != protocol.CompactReasonUnknown {
		t.Fatalf("reason = %q, want %q", failure.Reason, protocol.CompactReasonUnknown)
	}
}

func TestCompactionFailureReadsAnEmptyReasonAsUnknown(t *testing.T) {
	var failure protocol.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":""}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != protocol.CompactReasonUnknown {
		t.Fatalf("reason = %q, want %q", failure.Reason, protocol.CompactReasonUnknown)
	}
}

func TestCompactionFailureWithoutReasonIsReadAsANotice(t *testing.T) {
	var failure protocol.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != "" {
		t.Fatalf("reason = %q, want none", failure.Reason)
	}
}

func TestCompactionFailureReadsAKnownReason(t *testing.T) {
	var failure protocol.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":"`+protocol.CompactReasonHistoryTimeout+`"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != protocol.CompactReasonHistoryTimeout {
		t.Fatalf("reason = %q", failure.Reason)
	}
}
