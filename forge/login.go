package forge

import (
	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
)

const maxForgeLoginBytes = 39

// Login is the login of an account on a forge, the name a mention carries.
type Login struct {
	text string
}

// ParseLogin checks text against the rules of a forge login: 1 to 39 bytes of ASCII letters, digits, hyphens, underscores and dots, not starting with a hyphen or a dot.
func ParseLogin(text string) (Login, error) {
	if !validForgeLogin(text) {
		return Login{}, ErrInvalidLogin
	}
	return Login{text: text}, nil
}

// String is the login, empty for the zero value.
func (l Login) String() string { return l.text }

// IsZero reports whether l names no account.
func (l Login) IsZero() bool { return l.text == "" }

func validForgeLogin(text string) bool {
	if text == "" || len(text) > maxForgeLoginBytes || text[0] == '-' || text[0] == '.' {
		return false
	}
	return ascii.All(text, isForgeLoginByte)
}

func isForgeLoginByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '_' || b == '.'
}
