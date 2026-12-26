package schemagen

import (
	"encoding/json"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type generatedSchema struct {
	Definitions struct {
		Notice struct {
			Properties struct {
				Code struct {
					Enum  json.RawMessage `json:"enum"`
					Codes []noticeCode    `json:"x-notice-codes"`
				} `json:"code"`
			} `json:"properties"`
		} `json:"Notice"`
	} `json:"$defs"`
}

func TestGeneratedNoticeCodesMatchCodes(t *testing.T) {
	data, err := Marshal()
	if err != nil {
		t.Fatalf("generate schema: %v", err)
	}
	var schema generatedSchema
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatalf("decode generated schema: %v", err)
	}
	code := schema.Definitions.Notice.Properties.Code
	if code.Enum != nil {
		t.Errorf("Notice.code has an enum: a client would refuse a code its contracts do not list yet")
	}
	codes := contracts.Codes()
	if len(code.Codes) != len(codes) {
		t.Fatalf("x-notice-codes lists %d codes, contracts.Codes() has %d", len(code.Codes), len(codes))
	}
	listed := make(map[uint16]noticeCode, len(code.Codes))
	for _, entry := range code.Codes {
		listed[entry.Code] = entry
	}
	for _, value := range codes {
		entry, ok := listed[uint16(value)]
		if !ok {
			t.Errorf("x-notice-codes lacks code %d (%s)", value, value.Key())
			continue
		}
		if entry.Key != value.Key() {
			t.Errorf("code %d: key %q, want %q", value, entry.Key, value.Key())
		}
		if !slices.Equal(entry.Optional, value.OptionalParams()) {
			t.Errorf("code %d (%s): optional %v, want %v", value, value.Key(), entry.Optional, value.OptionalParams())
		}
		if !slices.Equal(entry.Params, value.Params()) {
			t.Errorf("code %d (%s): params %v, want %v", value, value.Key(), entry.Params, value.Params())
		}
	}
}

func TestGeneratedTurnSummaryTestsIsAnEnum(t *testing.T) {
	data, err := Marshal()
	if err != nil {
		t.Fatalf("generate schema: %v", err)
	}
	var schema struct {
		Definitions struct {
			Summary struct {
				Properties struct {
					Tests struct {
						Enum []string `json:"enum"`
					} `json:"tests"`
				} `json:"properties"`
			} `json:"TurnSummary"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatalf("decode generated schema: %v", err)
	}
	if want := []string{"passed", "failed"}; !slices.Equal(schema.Definitions.Summary.Properties.Tests.Enum, want) {
		t.Errorf("TurnSummary.tests enum %v, want %v", schema.Definitions.Summary.Properties.Tests.Enum, want)
	}
}
