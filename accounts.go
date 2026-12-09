package contracts

import "errors"

// NativeProfile names the implicit profile: the login already present on the machine.
const NativeProfile = "native"

const maxProfileNameLength = 32

// ErrProfileName reports a profile name outside the allowed shape or equal to NativeProfile.
var ErrProfileName = errors.New("account profile name must be 1 to 32 characters of a-z, 0-9, '-' or '_', start with a letter or a digit, and not be \"native\"")

// ProfileName is a validated account profile name.
type ProfileName string

// ParseProfileName validates a profile name, wrapping [ErrProfileName] when it is refused.
func ParseProfileName(name string) (ProfileName, error) {
	if !validProfileName(name) {
		return "", ErrProfileName
	}
	return ProfileName(name), nil
}

func validProfileName(name string) bool {
	if name == NativeProfile || name == "" || len(name) > maxProfileNameLength {
		return false
	}
	for index := range len(name) {
		if !profileNameByte(name[index], index == 0) {
			return false
		}
	}
	return true
}

func profileNameByte(character byte, first bool) bool {
	lowerOrDigit := (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9')
	if first {
		return lowerOrDigit
	}
	return lowerOrDigit || character == '-' || character == '_'
}
