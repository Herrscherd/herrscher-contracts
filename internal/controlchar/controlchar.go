// Package controlchar finds control characters in the texts a plugin declares.
package controlchar

import (
	"strings"
	"unicode"
)

// In reports whether text holds a control character.
func In(text string) bool {
	return strings.ContainsFunc(text, unicode.IsControl)
}
