package contracts

import (
	"context"
	"testing"
)

func TestPrincipalRoundTrips(t *testing.T) {
	ctx := WithPrincipal(context.Background(), "chat:1234")
	if got := PrincipalFrom(ctx); got != "chat:1234" {
		t.Fatalf("PrincipalFrom = %q, want %q", got, "chat:1234")
	}
}

func TestPrincipalFromIsEmptyWhenNobodyNamedOne(t *testing.T) {
	if got := PrincipalFrom(context.Background()); got != "" {
		t.Fatalf("PrincipalFrom = %q, want empty", got)
	}
}

func TestPrincipalEmptyStringIsNotAName(t *testing.T) {
	ctx := WithPrincipal(context.Background(), "")
	if got := PrincipalFrom(ctx); got != "" {
		t.Fatalf("PrincipalFrom = %q, want empty", got)
	}
}

func TestPrincipalGroupsRoundTrip(t *testing.T) {
	ctx := WithPrincipalGroups(context.Background(), []string{"discord-role:1:2", "chatnet-role:1"})
	got := PrincipalGroupsFrom(ctx)
	if len(got) != 2 || got[0] != "discord-role:1:2" || got[1] != "chatnet-role:1" {
		t.Fatalf("PrincipalGroupsFrom = %q", got)
	}
}

func TestPrincipalGroupsAreEmptyWhenNoneAttached(t *testing.T) {
	if got := PrincipalGroupsFrom(context.Background()); got != nil {
		t.Fatalf("PrincipalGroupsFrom = %q, want nil", got)
	}
	if got := PrincipalGroupsFrom(WithPrincipalGroups(context.Background(), nil)); got != nil {
		t.Fatalf("PrincipalGroupsFrom(nil groups) = %q, want nil", got)
	}
}

func TestPrincipalGroupsAreCopied(t *testing.T) {
	groups := []string{"chatnet-role:1"}
	ctx := WithPrincipalGroups(context.Background(), groups)
	groups[0] = "tampered"
	if got := PrincipalGroupsFrom(ctx); got[0] != "chatnet-role:1" {
		t.Fatalf("stored group changed with the caller's slice: %q", got)
	}
	got := PrincipalGroupsFrom(ctx)
	got[0] = "tampered"
	if again := PrincipalGroupsFrom(ctx); again[0] != "chatnet-role:1" {
		t.Fatalf("returned slice aliases the stored one: %q", again)
	}
}
