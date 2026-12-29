// Package connectorword checks the words a connector is named by: its instances, families, kinds, operations, parameters and settings.
package connectorword

const maxBytes = 32

// Valid reports whether raw is 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit.
func Valid(raw string) bool {
	if raw == "" || len(raw) > maxBytes {
		return false
	}
	for index, char := range raw {
		lowerOrDigit := (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')
		if !lowerOrDigit && (index == 0 || (char != '-' && char != '_')) {
			return false
		}
	}
	return true
}
