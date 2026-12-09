package contracts

import (
	"errors"
	"strings"
	"testing"
)

func TestParseProfileName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "plain", input: "perso"},
		{name: "digits and separators", input: "work-2_b"},
		{name: "single digit", input: "7"},
		{name: "longest allowed", input: strings.Repeat("a", 32)},
		{name: "empty", input: "", wantErr: true},
		{name: "too long", input: strings.Repeat("a", 33), wantErr: true},
		{name: "reserved native", input: NativeProfile, wantErr: true},
		{name: "leading dash", input: "-work", wantErr: true},
		{name: "leading underscore", input: "_work", wantErr: true},
		{name: "upper case", input: "Work", wantErr: true},
		{name: "path separator", input: "../work", wantErr: true},
		{name: "space", input: "my work", wantErr: true},
		{name: "non ascii", input: "trabajé", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseProfileName(tt.input)
			if tt.wantErr {
				if !errors.Is(err, ErrProfileName) {
					t.Fatalf("ParseProfileName(%q) error = %v, want ErrProfileName", tt.input, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseProfileName(%q): %v", tt.input, err)
			}
			if string(got) != tt.input {
				t.Fatalf("ParseProfileName(%q) = %q", tt.input, got)
			}
		})
	}
}
