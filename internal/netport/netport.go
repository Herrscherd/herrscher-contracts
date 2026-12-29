// Package netport reads the port number of a network address.
package netport

import (
	"strconv"

	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
)

const maxPort = 65535

// Parse reads a port of 1 to 65535 written in decimal digits.
func Parse(text string) (int, bool) {
	if text == "" || !ascii.All(text, ascii.IsDigit) {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	if err != nil || number < 1 || number > maxPort {
		return 0, false
	}
	return number, true
}

// Valid reports whether text is a port [Parse] reads.
func Valid(text string) bool {
	_, ok := Parse(text)
	return ok
}
