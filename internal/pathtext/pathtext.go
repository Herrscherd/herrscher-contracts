// Package pathtext checks the text of a slash separated path before it reaches a service or a disk.
package pathtext

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Fault says what makes text unfit as a path, in words that follow the path, and is empty for a fit one.
func Fault(text string) string {
	switch {
	case strings.ContainsRune(text, '\\'):
		return "holds a backslash"
	case !utf8.ValidString(text):
		return "not UTF-8"
	case strings.ContainsFunc(text, unicode.IsControl):
		return "holds a control character"
	case strings.ContainsFunc(text, invisibleRune):
		return "holds an invisible or format character"
	}
	for segment := range strings.SplitSeq(text, "/") {
		switch segment {
		case "":
			return "holds an empty segment"
		case ".", "..":
			return "holds a . or .. segment"
		}
	}
	return ""
}

func invisibleRune(char rune) bool {
	if char == ' ' {
		return false
	}
	return unicode.In(char, unicode.Cf, unicode.Co, unicode.Cs, unicode.Zs, unicode.Zl, unicode.Zp,
		unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector, unicode.Noncharacter_Code_Point)
}
