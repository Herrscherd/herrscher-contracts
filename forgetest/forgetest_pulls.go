package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const pullRequestsCall = "PullRequests"

// CheckPullRequestListerRefusesInvalidInput lists the pull requests of repo with a limit below 0 and above [contracts.MaxPageLimit], and with a state outside the declared ones, and fails the test unless each returns [contracts.ErrInvalidPageLimit] or [contracts.ErrInvalidPullRequestQuery].
func CheckPullRequestListerRefusesInvalidInput(tb testing.TB, lister contracts.PullRequestLister, repo contracts.ForgeRepoRef) {
	tb.Helper()
	checkPullRequestListerRefusesInvalidInput(tb, lister, repo, callTimeout)
}

func checkPullRequestListerRefusesInvalidInput(report reporter, lister contracts.PullRequestLister, repo contracts.ForgeRepoRef, timeout time.Duration) {
	report.Helper()
	for _, limit := range []int{-1, contracts.MaxPageLimit + 1} {
		call := namedCall{name: pullRequestsCall, run: func(ctx context.Context) error {
			_, err := lister.PullRequests(ctx, repo, contracts.PullRequestQuery{}, contracts.PageRequest{Limit: limit})
			return err
		}}
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, contracts.ErrInvalidPageLimit) {
			report.Errorf("PullRequests with limit %d: error = %v, want ErrInvalidPageLimit", limit, callErr)
		}
	}
	undeclared := contracts.PullRequestQuery{States: []contracts.PullRequestState{0}}
	call := namedCall{name: pullRequestsCall, run: func(ctx context.Context) error {
		_, err := lister.PullRequests(ctx, repo, undeclared, contracts.PageRequest{})
		return err
	}}
	if callErr := runWithDeadline(call, timeout); !errors.Is(callErr, contracts.ErrInvalidPullRequestQuery) {
		report.Errorf("PullRequests with an undeclared state: error = %v, want ErrInvalidPullRequestQuery", callErr)
	}
}
