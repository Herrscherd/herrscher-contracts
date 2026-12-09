package contracts

import (
	"errors"
	"testing"
)

func completeWebhook() *IssueWebhook {
	return &IssueWebhook{
		Route:           "/hooks/forge",
		EventHeader:     "X-Event",
		DeliveryHeader:  "X-Delivery",
		SignatureHeader: "X-Signature",
		SignaturePrefix: "sha256=",
		Parse:           func(string, []byte) (IssueAnnouncement, bool, error) { return IssueAnnouncement{}, false, nil },
	}
}

func TestIssueWebhookValidateAcceptsCompleteDeclaration(t *testing.T) {
	if err := completeWebhook().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestIssueWebhookValidateRefusesEachMissingPart(t *testing.T) {
	cases := map[string]func(*IssueWebhook){
		"route":            func(w *IssueWebhook) { w.Route = "" },
		"event header":     func(w *IssueWebhook) { w.EventHeader = "" },
		"delivery header":  func(w *IssueWebhook) { w.DeliveryHeader = "" },
		"signature header": func(w *IssueWebhook) { w.SignatureHeader = "" },
		"signature prefix": func(w *IssueWebhook) { w.SignaturePrefix = "" },
		"parser":           func(w *IssueWebhook) { w.Parse = nil },
	}
	for name, blank := range cases {
		t.Run(name, func(t *testing.T) {
			webhook := completeWebhook()
			blank(webhook)
			if err := webhook.Validate(); !errors.Is(err, ErrInvalidIssueWebhook) {
				t.Fatalf("Validate() = %v, want ErrInvalidIssueWebhook", err)
			}
		})
	}
}

func TestIssueWebhookValidateRefusesAbsentDeclaration(t *testing.T) {
	var webhook *IssueWebhook
	if err := webhook.Validate(); !errors.Is(err, ErrInvalidIssueWebhook) {
		t.Fatalf("nil Validate() = %v, want ErrInvalidIssueWebhook", err)
	}
}

func TestIssueWebhookValidateAcceptsPlainPaths(t *testing.T) {
	for _, route := range []string{"/hooks/forge", "/webhooks/testforge", "/a/b.c", "/a_b-c~d"} {
		t.Run(route, func(t *testing.T) {
			webhook := completeWebhook()
			webhook.Route = route
			if err := webhook.Validate(); err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestIssueWebhookValidateRefusesRoutesThatAreNotPlainPaths(t *testing.T) {
	for _, route := range []string{"webhooks/github", "/", "/hooks/", "/a//b", "/x{", "/x/{id}", "/a b", "/a/../b", "/a/./b", "/x?y=1", "/a%20b", "/a\tb", "/hooks/.."} {
		t.Run(route, func(t *testing.T) {
			webhook := completeWebhook()
			webhook.Route = route
			if err := webhook.Validate(); !errors.Is(err, ErrInvalidIssueWebhook) {
				t.Fatalf("Validate(%q) = %v, want ErrInvalidIssueWebhook", route, err)
			}
		})
	}
}
