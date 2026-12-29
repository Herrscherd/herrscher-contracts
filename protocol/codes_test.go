package protocol_test

import (
	"encoding/json"
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestCommandResponseReadsAnUnknownCodeAsUnknownAndKeepsItsText(t *testing.T) {
	for _, code := range []string{"malformed_cursor", "boom", ""} {
		var response protocol.CommandResponse
		if err := json.Unmarshal([]byte(`{"protocol":2,"err":"x","code":"`+code+`"}`), &response); err != nil {
			t.Fatalf("code %q: decode: %v", code, err)
		}
		if response.Code != protocol.ErrorUnknown {
			t.Errorf("code %q read as %q, want %q", code, response.Code, protocol.ErrorUnknown)
		}
		if response.Err == nil || *response.Err != "x" {
			t.Errorf("code %q dropped the error text: %v", code, response.Err)
		}
	}
}

func TestParseApprovalOutcomeReadsOnlyTheClosedSet(t *testing.T) {
	for _, outcome := range contracts.ApprovalOutcomes() {
		if got, err := contracts.ParseApprovalOutcome(string(outcome)); err != nil || got != outcome {
			t.Errorf("outcome %q: got %q, err %v", outcome, got, err)
		}
	}
	for _, text := range []string{"", "maybe", "Allow", "denied"} {
		if _, err := contracts.ParseApprovalOutcome(text); !errors.Is(err, contracts.ErrInvalidEventVocabulary) {
			t.Errorf("outcome %q: err = %v, want ErrInvalidApprovalOutcome", text, err)
		}
	}
}

func TestCommandResponseReadsItsOwnCodes(t *testing.T) {
	for _, code := range protocol.CommandErrorCodes() {
		var response protocol.CommandResponse
		if err := json.Unmarshal([]byte(`{"protocol":2,"err":"x","code":"`+string(code)+`"}`), &response); err != nil {
			t.Errorf("code %q: decode: %v", code, err)
		}
		if response.Code != code {
			t.Errorf("code %q read as %q", code, response.Code)
		}
	}
}

func TestParseEventErrorCodeRefusesCommandSocketCode(t *testing.T) {
	if _, err := contracts.ParseEventErrorCode(string(protocol.ErrorCommandFailed)); !errors.Is(err, contracts.ErrInvalidEventVocabulary) {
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
	var failure contracts.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":"out of tokens"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != contracts.CompactReasonUnknown {
		t.Fatalf("reason = %q, want %q", failure.Reason, contracts.CompactReasonUnknown)
	}
}

func TestCompactionFailureReadsAnEmptyReasonAsUnknown(t *testing.T) {
	var failure contracts.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":""}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != contracts.CompactReasonUnknown {
		t.Fatalf("reason = %q, want %q", failure.Reason, contracts.CompactReasonUnknown)
	}
}

func TestCompactionFailureWithoutReasonIsReadAsANotice(t *testing.T) {
	var failure contracts.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != "" {
		t.Fatalf("reason = %q, want none", failure.Reason)
	}
}

func TestCompactionFailureReadsAKnownReason(t *testing.T) {
	var failure contracts.CompactionFailure
	if err := json.Unmarshal([]byte(`{"trigger":"manual","reason":"`+contracts.CompactReasonHistoryTimeout+`"}`), &failure); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if failure.Reason != contracts.CompactReasonHistoryTimeout {
		t.Fatalf("reason = %q", failure.Reason)
	}
}
