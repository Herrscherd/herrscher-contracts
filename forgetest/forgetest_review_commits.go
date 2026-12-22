package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// CheckPullRequestCommitListerRefusesInvalidInput lists the commits of ref with a limit below 0 and above [contracts.MaxPageLimit], and fails the test unless both return [contracts.ErrInvalidPageLimit].
func CheckPullRequestCommitListerRefusesInvalidInput(tb testing.TB, lister contracts.PullRequestCommitLister, ref contracts.PullRequestRef) {
	tb.Helper()
	checkPullRequestCommitListerRefusesInvalidInput(tb, lister, ref, callTimeout)
}

func checkPullRequestCommitListerRefusesInvalidInput(report reporter, lister contracts.PullRequestCommitLister, ref contracts.PullRequestRef, timeout time.Duration) {
	report.Helper()
	for _, limit := range []int{-1, contracts.MaxPageLimit + 1} {
		call := namedCall{name: "PullRequestCommits", run: func(ctx context.Context) error {
			_, err := lister.PullRequestCommits(ctx, ref, contracts.PageRequest{Limit: limit})
			return err
		}}
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, contracts.ErrInvalidPageLimit) {
			report.Errorf("PullRequestCommits with limit %d: error = %v, want ErrInvalidPageLimit", limit, callErr)
		}
	}
}

// CheckPullRequestReviewersSortedOnce lists the reviewers of ref, and fails the test unless the listing succeeds and its accounts are strictly increasing, so that each account is listed once and in name order.
func CheckPullRequestReviewersSortedOnce(tb testing.TB, lister contracts.PullRequestReviewerLister, ref contracts.PullRequestRef) {
	tb.Helper()
	checkPullRequestReviewersSortedOnce(tb, lister, ref, callTimeout)
}

func checkPullRequestReviewersSortedOnce(report reporter, lister contracts.PullRequestReviewerLister, ref contracts.PullRequestRef, timeout time.Duration) {
	report.Helper()
	reviewers, err := withDeadline(context.Background(), timeout, func(ctx context.Context) ([]contracts.PullRequestReviewer, error) {
		return lister.PullRequestReviewers(ctx, ref)
	})
	if err != nil {
		report.Errorf("PullRequestReviewers: error = %v, want the reviewers", err)
		return
	}
	for index := 1; index < len(reviewers); index++ {
		previous, current := reviewers[index-1].Account(), reviewers[index].Account()
		if previous >= current {
			report.Errorf("PullRequestReviewers lists %q after %q, want each account once in name order", current, previous)
		}
	}
}
