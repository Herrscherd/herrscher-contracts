package backend

import (
	"testing"
)

type signedInWithIdentity struct{}

func (signedInWithIdentity) SignedIn(output []byte) (bool, error) {
	return SignedInFromText(output)
}

func (signedInWithIdentity) Login(output []byte) (string, bool) {
	if len(output) == 0 {
		return "", false
	}
	return string(output), true
}

func TestLoginIdentityIsOptionalBesideLoginStatus(t *testing.T) {
	var status LoginStatusReader = signedInWithIdentity{}
	if _, ok := status.(LoginIdentityReader); !ok {
		t.Fatalf("a backend that names its account must satisfy LoginIdentityReader")
	}
	var plain LoginStatusReader = plainStatus{}
	if _, ok := plain.(LoginIdentityReader); ok {
		t.Fatalf("a backend that names no account must not satisfy LoginIdentityReader")
	}
}

func TestLoginIdentityReportsAbsentWhenUnknown(t *testing.T) {
	var reader LoginIdentityReader = signedInWithIdentity{}
	if login, ok := reader.Login(nil); ok || login != "" {
		t.Fatalf("Login(nil) = %q, %v; want absent", login, ok)
	}
}

type plainStatus struct{}

func (plainStatus) SignedIn(output []byte) (bool, error) {
	return SignedInFromText(output)
}
