package protocol_test

import (
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestSessionChecksConstantsAreTheContractsChecksWords(t *testing.T) {
	want := map[protocol.SessionChecks]contracts.ChecksState{
		protocol.SessionChecksNone:           contracts.ChecksNone,
		protocol.SessionChecksPending:        contracts.ChecksPending,
		protocol.SessionChecksPassed:         contracts.ChecksPassed,
		protocol.SessionChecksFailed:         contracts.ChecksFailed,
		protocol.SessionChecksActionRequired: contracts.ChecksActionRequired,
	}
	for word, state := range want {
		if word != protocol.SessionChecks(state.String()) {
			t.Fatalf("SessionChecks %q does not carry the contracts word %q", word, state)
		}
	}
	if got := protocol.SessionChecksStates(); len(got) != len(want) {
		t.Fatalf("SessionChecksStates lists %d words, want %d", len(got), len(want))
	}
}

func TestSessionPullRequestConstantsAreTheContractsStateWords(t *testing.T) {
	pairs := []struct {
		word  protocol.SessionPullRequestState
		state contracts.PullRequestState
	}{
		{protocol.SessionPullRequestOpen, contracts.PullRequestOpen},
		{protocol.SessionPullRequestClosed, contracts.PullRequestClosed},
		{protocol.SessionPullRequestMerged, contracts.PullRequestMerged},
	}
	for _, pair := range pairs {
		if pair.word != protocol.SessionPullRequestState(pair.state.String()) {
			t.Fatalf("SessionPullRequestState %q does not carry the contracts word %q", pair.word, pair.state)
		}
	}
	if !slices.Contains(protocol.SessionPullRequestStates(), protocol.SessionPullRequestUnknown) {
		t.Fatal("SessionPullRequestStates omits the unknown state the daemon shows")
	}
}
