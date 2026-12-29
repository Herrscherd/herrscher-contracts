package contracts

import (
	"testing"
)

func TestParseConnectorNameAcceptsOnlyConnectorWords(t *testing.T) {
	cases := map[string]bool{
		"acme":                              true,
		"r2-prod_1":                         true,
		"0backup":                           true,
		"":                                  false,
		"-acme":                             false,
		"Acme":                              false,
		"g:drive":                           false,
		"g drive":                           false,
		"a23456789012345678901234567890123": false,
	}
	for raw, valid := range cases {
		name, err := ParseConnectorName(raw)
		if (err == nil) != valid || (valid && name.String() != raw) {
			t.Errorf("ParseConnectorName(%q) = %q, %v, want valid %v", raw, name, err, valid)
		}
	}
}
