// Package envname checks the names of environment variables.
package envname

// Valid reports whether name is a variable name: letters, digits and underscores, not starting with a digit.
func Valid(name string) bool {
	if name == "" || name[0] >= '0' && name[0] <= '9' {
		return false
	}
	for index := range len(name) {
		if !envNameByte(name[index]) {
			return false
		}
	}
	return true
}

func envNameByte(character byte) bool {
	return character == '_' || character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z' || character >= '0' && character <= '9'
}
