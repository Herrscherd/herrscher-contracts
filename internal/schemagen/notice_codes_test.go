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
					Enum  []uint16     `json:"enum"`
					Codes []noticeCode `json:"x-notice-codes"`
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
	codes := contracts.Codes()
	if len(code.Codes) != len(codes) {
		t.Fatalf("x-notice-codes lists %d codes, contracts.Codes() has %d", len(code.Codes), len(codes))
	}
	if len(code.Enum) != len(codes) {
		t.Fatalf("enum lists %d codes, contracts.Codes() has %d", len(code.Enum), len(codes))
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
		if !slices.Equal(entry.Params, value.Params()) {
			t.Errorf("code %d (%s): params %v, want %v", value, value.Key(), entry.Params, value.Params())
		}
		if !slices.Contains(code.Enum, uint16(value)) {
			t.Errorf("enum lacks code %d (%s)", value, value.Key())
		}
	}
}
