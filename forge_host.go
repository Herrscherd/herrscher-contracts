package contracts

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
	"github.com/Herrscherd/herrscher-contracts/internal/netport"
)

const (
	maxForgeHostBytes = 253
	maxDNSLabelBytes  = 63
	defaultHTTPSPort  = 443
)

// ForgeHost names the host a forge lives on, such as "github.com" or "forge.example.com:8443": a lowercase DNS name of at least two labels, with an optional port.
type ForgeHost struct{ name string }

// ParseForgeHost reads a forge host and keeps it lowercase, with its port in canonical digits and the default https port 443 dropped, so "github.com:443" and "github.com" name the same host.
func ParseForgeHost(text string) (ForgeHost, error) {
	if !ascii.All(text, ascii.Is) {
		return ForgeHost{}, ErrInvalidForgeHost
	}
	name, port, hasPort := strings.Cut(strings.ToLower(text), ":")
	if !validDNSName(name) {
		return ForgeHost{}, ErrInvalidForgeHost
	}
	canonical := name
	if hasPort {
		number, ok := netport.Parse(port)
		if !ok {
			return ForgeHost{}, ErrInvalidForgeHost
		}
		if number != defaultHTTPSPort {
			canonical += ":" + strconv.Itoa(number)
		}
	}
	if len(canonical) > maxForgeHostBytes {
		return ForgeHost{}, ErrInvalidForgeHost
	}
	return ForgeHost{name: canonical}, nil
}

// String renders the host as ParseForgeHost reads it back.
func (h ForgeHost) String() string { return h.name }

func validDNSName(name string) bool {
	if !strings.Contains(name, ".") {
		return false
	}
	for _, label := range strings.Split(name, ".") {
		if !validDNSLabel(label) {
			return false
		}
	}
	return true
}

func validDNSLabel(label string) bool {
	return label != "" && len(label) <= maxDNSLabelBytes &&
		label[0] != '-' && label[len(label)-1] != '-' && ascii.All(label, isLabelByte)
}

func isLabelByte(character byte) bool {
	return ascii.IsLetterOrDigit(character) || character == '-'
}

// ErrInvalidForgeHost reports text that names no forge host.
var ErrInvalidForgeHost = errors.New("not a forge host")
