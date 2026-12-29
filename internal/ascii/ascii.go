// Package ascii checks a text byte by byte against a set of ASCII characters.
package ascii

import "unicode/utf8"

// All reports whether allowed accepts every byte of text.
func All(text string, allowed func(byte) bool) bool {
	for index := range len(text) {
		if !allowed(text[index]) {
			return false
		}
	}
	return true
}

// Is reports whether the byte is an ASCII character.
func Is(character byte) bool {
	return character < utf8.RuneSelf
}

// IsDigit reports whether the byte is a decimal digit.
func IsDigit(character byte) bool {
	return character >= '0' && character <= '9'
}

// IsLetterOrDigit reports whether the byte is an ASCII letter or digit.
func IsLetterOrDigit(character byte) bool {
	return (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || IsDigit(character)
}

// IsLowerHex reports whether the byte is a lowercase hexadecimal digit.
func IsLowerHex(character byte) bool {
	return IsDigit(character) || (character >= 'a' && character <= 'f')
}
