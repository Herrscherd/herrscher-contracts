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
