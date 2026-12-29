package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/forge"
)

const pullRequestsCall = "PullRequests"

// CheckPullRequestListerRefusesInvalidInput lists the pull requests of repo with a limit below 0 and above [forge.MaxPageLimit], and with a state outside the declared ones, and fails the test unless each returns [forge.ErrInvalidPageLimit] or [forge.ErrInvalidPullRequestQuery].
func CheckPullRequestListerRefusesInvalidInput(tb testing.TB, lister forge.PullRequestLister, repo forge.RepoRef) {
	tb.Helper()
	checkPullRequestListerRefusesInvalidInput(tb, lister, repo, callTimeout)
}

func checkPullRequestListerRefusesInvalidInput(report reporter, lister forge.PullRequestLister, repo forge.RepoRef, timeout time.Duration) {
	report.Helper()
	for _, limit := range []int{-1, forge.MaxPageLimit + 1} {
		call := namedCall{name: pullRequestsCall, run: func(ctx context.Context) error {
			_, err := lister.PullRequests(ctx, repo, forge.PullRequestQuery{}, forge.PageRequest{Limit: limit})
			return err
		}}
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, forge.ErrInvalidPageLimit) {
			report.Errorf("PullRequests with limit %d: error = %v, want ErrInvalidPageLimit", limit, callErr)
		}
	}
	undeclared := forge.PullRequestQuery{States: []contracts.PullRequestState{0}}
	call := namedCall{name: pullRequestsCall, run: func(ctx context.Context) error {
		_, err := lister.PullRequests(ctx, repo, undeclared, forge.PageRequest{})
		return err
	}}
	if callErr := runWithDeadline(call, timeout); !errors.Is(callErr, forge.ErrInvalidPullRequestQuery) {
		report.Errorf("PullRequests with an undeclared state: error = %v, want ErrInvalidPullRequestQuery", callErr)
	}
}
