package ui_test

import (
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/ui"
)

func TestCheckIconKeepsAPlainShapeAndRefusesTheRest(t *testing.T) {
	cases := []struct {
		name  string
		icon  string
		plain bool
	}{
		{"shape", `<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h1"/></svg>`, true},
		{"script", `<svg><script>run()</script></svg>`, false},
		{"event handler", `<svg><path onload="run()"/></svg>`, false},
		{"remote reference", `<svg><use href="https://example.test/a.svg"/></svg>`, false},
		{"another root", `<html><svg/></html>`, false},
		{"empty", ``, false},
	}
	for _, each := range cases {
		t.Run(each.name, func(t *testing.T) {
			err := ui.CheckIcon([]byte(each.icon))
			if (err == nil) != each.plain || (err != nil && !errors.Is(err, ui.ErrIconFile)) {
				t.Fatalf("CheckIcon = %v, plain %v", err, each.plain)
			}
		})
	}
}
