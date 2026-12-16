package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// CheckPullRequestListerRefusesInvalidInput lists the open pull requests of repo with a limit below 0 and above [contracts.MaxPageLimit], and fails the test unless both return [contracts.ErrInvalidPageLimit].
func CheckPullRequestListerRefusesInvalidInput(tb testing.TB, lister contracts.PullRequestLister, repo contracts.ForgeRepoRef) {
	tb.Helper()
	checkPullRequestListerRefusesInvalidInput(tb, lister, repo, callTimeout)
}

func checkPullRequestListerRefusesInvalidInput(report reporter, lister contracts.PullRequestLister, repo contracts.ForgeRepoRef, timeout time.Duration) {
	report.Helper()
	for _, limit := range []int{-1, contracts.MaxPageLimit + 1} {
		call := namedCall{name: "OpenPullRequests", run: func(ctx context.Context) error {
			_, err := lister.OpenPullRequests(ctx, repo, contracts.PageRequest{Limit: limit})
			return err
		}}
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, contracts.ErrInvalidPageLimit) {
			report.Errorf("OpenPullRequests with limit %d: error = %v, want ErrInvalidPageLimit", limit, callErr)
		}
	}
}
