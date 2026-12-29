package envname

import "testing"

func TestValidEnvName(t *testing.T) {
	tests := map[string]bool{
		"TOOL_HOME": true,
		"tool2":     true,
		"":          false,
		"2TOOL":     false,
		"TOOL-HOME": false,
		"TOOLé":     false,
	}
	for input, want := range tests {
		if got := Valid(input); got != want {
			t.Errorf("Valid(%q) = %v, want %v", input, got, want)
		}
	}
}
