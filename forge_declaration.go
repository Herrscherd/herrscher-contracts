package contracts

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ErrInvalidIssueWebhook reports an issue webhook declaration missing a part, or a route that is not a safe path.
var ErrInvalidIssueWebhook = errors.New("issue webhook declaration is incomplete")

// ForgeDeclaration is what a forge plugin declares beside its [Forge] port: the name the forge shows under, the git config key that names the account, and the webhook.
type ForgeDeclaration struct {
	Name        string
	IdentityKey string
	Webhook     *IssueWebhook
}

// IssueWebhook is how a forge posts its issue events: the route, the headers, the HMAC-SHA256 signature prefix, and the parser of one delivery.
type IssueWebhook struct {
	Route           string
	EventHeader     string
	DeliveryHeader  string
	SignatureHeader string
	SignaturePrefix string
	Parse           func(event string, body []byte) (IssueAnnouncement, bool, error)
}

// IssueAnnouncement is one issue a verified delivery announces, with the texts a mention may sit in and the time the forge last changed it.
type IssueAnnouncement struct {
	Repo  ForgeRepoRef
	Issue Issue
	Texts []string
	Stamp time.Time
}

var routePattern = regexp.MustCompile(`^/[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$`)

// Validate reports whether the webhook has its route, headers, signature prefix and parser, and whose route is a plain path.
func (w *IssueWebhook) Validate() error {
	if w == nil || w.EventHeader == "" || w.DeliveryHeader == "" || w.SignatureHeader == "" || w.SignaturePrefix == "" || w.Parse == nil {
		return ErrInvalidIssueWebhook
	}
	if !validRoute(w.Route) {
		return fmt.Errorf("%w: route %q", ErrInvalidIssueWebhook, w.Route)
	}
	return nil
}

func validRoute(route string) bool {
	if !routePattern.MatchString(route) {
		return false
	}
	return !slices.ContainsFunc(strings.Split(route, "/"), isDotSegment)
}

func isDotSegment(segment string) bool {
	return segment == "." || segment == ".."
}
