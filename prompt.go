package contracts

import (
	"errors"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Prompt is the platform-neutral input a backend answers: the message text, who sent it, its identity, and local filesystem paths to any attachments already downloaded for the backend to reference.
type Prompt struct {
	Content     string        `json:"Content"`
	Context     string        `json:"Context"`
	Author      string        `json:"Author"`
	MessageID   string        `json:"MessageID"`
	ChannelID   string        `json:"ChannelID"`
	Attachments []string      `json:"Attachments"`
	Language    i18n.Language `json:"Language"`
	Outbox      string        `json:"Outbox"`
}

// OutboundFile is a file a backend rendered to disk while it answered.
type OutboundFile struct {
	Path        string `json:"Path"`
	Name        string `json:"Name"`
	ContentType string `json:"ContentType"`
}

// ErrInvalidOutboundFile is returned by [ValidateOutboundFile] for a file whose path is not a clean path inside the outbox, whose name is empty, a dot entry or holds a path separator or a NUL, or whose content type does not parse.
var ErrInvalidOutboundFile = errors.New("invalid outbound file")

// ValidateOutboundFile checks a file before the host hands it to a gateway: Path is clean and lies strictly inside outbox, the absolute directory the host gave the turn in [Prompt.Outbox], Name names a file and no directory, and ContentType, when set, is a valid media type.
func ValidateOutboundFile(file OutboundFile, outbox string) error {
	if err := validateOutboundPath(file.Path, outbox); err != nil {
		return err
	}
	switch {
	case strings.TrimSpace(file.Name) == "", file.Name == ".", file.Name == "..":
		return fmt.Errorf("%w: file has no usable name", ErrInvalidOutboundFile)
	case strings.ContainsAny(file.Name, "/\\\x00"):
		return fmt.Errorf("%w: name holds a path separator or a NUL", ErrInvalidOutboundFile)
	}
	if file.ContentType == "" {
		return nil
	}
	if _, _, err := mime.ParseMediaType(file.ContentType); err != nil {
		return fmt.Errorf("%w: content type: %w", ErrInvalidOutboundFile, err)
	}
	return nil
}

func validateOutboundPath(path, outbox string) error {
	switch {
	case !filepath.IsAbs(outbox) || filepath.Clean(outbox) != outbox || filepath.Dir(outbox) == outbox:
		return fmt.Errorf("%w: outbox %q is not a clean absolute directory below the root", ErrInvalidOutboundFile, outbox)
	case !filepath.IsAbs(path) || filepath.Clean(path) != path:
		return fmt.Errorf("%w: path is not a clean absolute path", ErrInvalidOutboundFile)
	}
	rel, err := filepath.Rel(outbox, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: path is outside the outbox %q", ErrInvalidOutboundFile, outbox)
	}
	return nil
}
