package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-contracts/forge"
)

// CheckPullRequestCommitListerRefusesInvalidInput lists the commits of ref with a limit below 0 and above [forge.MaxPageLimit], and fails the test unless both return [forge.ErrInvalidPageLimit].
func CheckPullRequestCommitListerRefusesInvalidInput(tb testing.TB, lister forge.PullRequestCommitLister, ref forge.PullRequestRef) {
	tb.Helper()
	checkPullRequestCommitListerRefusesInvalidInput(tb, lister, ref, callTimeout)
}

func checkPullRequestCommitListerRefusesInvalidInput(report reporter, lister forge.PullRequestCommitLister, ref forge.PullRequestRef, timeout time.Duration) {
	report.Helper()
	for _, limit := range []int{-1, forge.MaxPageLimit + 1} {
		call := namedCall{name: "PullRequestCommits", run: func(ctx context.Context) error {
			_, err := lister.PullRequestCommits(ctx, ref, forge.PageRequest{Limit: limit})
			return err
		}}
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, forge.ErrInvalidPageLimit) {
			report.Errorf("PullRequestCommits with limit %d: error = %v, want ErrInvalidPageLimit", limit, callErr)
		}
	}
}

// CheckPullRequestReviewersSortedOnce lists the reviewers of ref, and fails the test unless the listing succeeds and its accounts are strictly increasing, so that each account is listed once and in name order.
func CheckPullRequestReviewersSortedOnce(tb testing.TB, lister forge.PullRequestReviewerLister, ref forge.PullRequestRef) {
	tb.Helper()
	checkPullRequestReviewersSortedOnce(tb, lister, ref, callTimeout)
}

func checkPullRequestReviewersSortedOnce(report reporter, lister forge.PullRequestReviewerLister, ref forge.PullRequestRef, timeout time.Duration) {
	report.Helper()
	reviewers, err := withDeadline(context.Background(), timeout, func(ctx context.Context) ([]forge.PullRequestReviewer, error) {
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
