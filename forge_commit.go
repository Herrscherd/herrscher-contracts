package contracts

import (
	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
)

const (
	sha1HexLength   = 40
	sha256HexLength = 64
)

// CommitSHA is the identifier of a git commit: 40 lowercase hex digits for SHA-1 or 64 for SHA-256.
type CommitSHA struct{ hex string }

// ParseCommitSHA reads a commit identifier.
func ParseCommitSHA(text string) (CommitSHA, error) {
	lengthOK := len(text) == sha1HexLength || len(text) == sha256HexLength
	if !lengthOK || !ascii.All(text, ascii.IsLowerHex) {
		return CommitSHA{}, ErrInvalidCommitSHA
	}
	return CommitSHA{hex: text}, nil
}

// String renders the identifier as ParseCommitSHA reads it back.
func (c CommitSHA) String() string { return c.hex }
