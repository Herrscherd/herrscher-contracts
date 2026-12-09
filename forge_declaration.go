package contracts

import (
	"errors"
	"time"
)

// ErrInvalidIssueWebhook reports an issue webhook declaration missing the route, a header name, the signature prefix or its parser.
var ErrInvalidIssueWebhook = errors.New("issue webhook declaration is incomplete")

// ForgeDeclaration is what a forge plugin declares about the service it talks to, beside its [Forge] port: the git config key that names the account on the forge, and the webhook the forge posts issue events to.
type ForgeDeclaration struct {
	IdentityKey string
	Webhook     *IssueWebhook
}

// IssueWebhook is how a forge posts its issue events: the route the host serves, the headers that carry the event, the delivery and the HMAC-SHA256 signature, and the parser that reads one delivery. Signature is the hex digest of the body under the webhook secret, behind SignaturePrefix.
type IssueWebhook struct {
	Route           string
	EventHeader     string
	DeliveryHeader  string
	SignatureHeader string
	SignaturePrefix string
	Parse           func(event string, body []byte) (IssueAnnouncement, bool, error)
}

// IssueAnnouncement is one issue a verified delivery announces: the repository and the issue, the texts a mention may sit in, and the time the forge last changed the item the delivery concerns.
type IssueAnnouncement struct {
	Repo  ForgeRepoRef
	Issue Issue
	Texts []string
	Stamp time.Time
}

// Validate reports whether the webhook names a route, its three headers and its signature prefix, and carries a parser.
func (w *IssueWebhook) Validate() error {
	if w == nil || w.Route == "" || w.EventHeader == "" || w.DeliveryHeader == "" || w.SignatureHeader == "" || w.SignaturePrefix == "" || w.Parse == nil {
		return ErrInvalidIssueWebhook
	}
	return nil
}
