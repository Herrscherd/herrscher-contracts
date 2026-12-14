package forgetest

import (
	"context"
	"errors"
	"fmt"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ReviewTarget names the pull request a review check acts on: an open pull request whose diff holds line Line of Path on the right side. The check merges that pull request, so it must be one the plugin's tests own.
type ReviewTarget struct {
	Pull contracts.PullRequestRef
	Path string
	Line int
}

const (
	staleCommitText = "1111111111111111111111111111111111111111"
	otherCommitText = "2222222222222222222222222222222222222222"
	reviewText      = "conformance review"
	commentText     = "conformance comment"
	maxThreadPages  = 100
)

var errThreadListingEndless = errors.New("ReviewThreads did not end within the page budget")

// CheckReviewerRefusesInvalidInput calls SubmitReview, CommentOnLine and MergeAtHead of reviewer with the zero value of their input, and fails the test unless each returns an error matching [contracts.ErrInvalidRef].
func CheckReviewerRefusesInvalidInput(tb testing.TB, reviewer contracts.ForgeReviewer) {
	tb.Helper()
	checkReviewerRefusesInvalidInput(tb, reviewer)
}

func checkReviewerRefusesInvalidInput(report reporter, reviewer contracts.ForgeReviewer) {
	report.Helper()
	calls := []namedCall{
		{"SubmitReview", func(ctx context.Context) error {
			return reviewer.SubmitReview(ctx, contracts.ReviewSubmission{})
		}},
		{"CommentOnLine", func(ctx context.Context) error {
			return reviewer.CommentOnLine(ctx, contracts.LineComment{})
		}},
		{"MergeAtHead", func(ctx context.Context) error {
			return reviewer.MergeAtHead(ctx, contracts.PullRequestMerge{})
		}},
	}
	for _, call := range calls {
		if callErr := runWithDeadline(call, callTimeout); !errors.Is(callErr, contracts.ErrInvalidRef) {
			report.Errorf("%s with a zero value: error = %v, want ErrInvalidRef", call.name, callErr)
		}
	}
}

// CheckReviewerAnchorsOnHead reads the head of target through forge, then fails the test unless a review, a line comment and a merge anchored on that head succeed, and a review, a line comment and a merge anchored on another head return [contracts.ErrHeadMoved] without writing anything. It merges target last, so target is closed by the check.
func CheckReviewerAnchorsOnHead(tb testing.TB, forge contracts.Forge, reviewer contracts.ForgeReviewer, target ReviewTarget) {
	tb.Helper()
	checkReviewerAnchorsOnHead(tb, forge, reviewer, target)
}

func checkReviewerAnchorsOnHead(report reporter, forge contracts.Forge, reviewer contracts.ForgeReviewer, target ReviewTarget) {
	report.Helper()
	current, err := readPullRequest(forge, target.Pull)
	if err != nil {
		report.Errorf("PullRequest: error = %v, want the pull request to read", err)
		return
	}
	stale, err := staleHead(current.HeadSHA)
	if err != nil {
		report.Errorf("forgetest: stale head: %v", err)
		return
	}
	staleActions, err := newReviewActions(target, stale)
	if err != nil {
		report.Errorf("forgetest: review target %v: %v", target.Pull, err)
		return
	}
	freshActions, err := newReviewActions(target, current.HeadSHA)
	if err != nil {
		report.Errorf("forgetest: review target %v: %v", target.Pull, err)
		return
	}
	for _, call := range staleActions.calls(reviewer) {
		checkRefusedWithoutWriting(report, forge, target.Pull, call)
	}
	for _, call := range freshActions.calls(reviewer) {
		if callErr := runWithDeadline(call, callTimeout); callErr != nil {
			report.Errorf("%s on the current head: error = %v, want nil", call.name, callErr)
		}
	}
	merged, err := readPullRequest(forge, target.Pull)
	if err != nil {
		report.Errorf("PullRequest after the merge: error = %v, want the pull request to read", err)
		return
	}
	if merged.State != contracts.PullRequestMerged {
		report.Errorf("MergeAtHead on the current head: pull request state = %v, want %v", merged.State, contracts.PullRequestMerged)
	}
}

func checkRefusedWithoutWriting(report reporter, forge contracts.Forge, ref contracts.PullRequestRef, call namedCall) {
	report.Helper()
	before, err := readReviewSnapshot(forge, ref)
	if err != nil {
		report.Errorf("PullRequest and ReviewThreads before %s on a head that moved: error = %v, want them to read", call.name, err)
		return
	}
	if callErr := runWithDeadline(call, callTimeout); !errors.Is(callErr, contracts.ErrHeadMoved) {
		report.Errorf("%s on a head that moved: error = %v, want ErrHeadMoved", call.name, callErr)
	}
	after, err := readReviewSnapshot(forge, ref)
	if err != nil {
		report.Errorf("PullRequest and ReviewThreads after %s on a head that moved: error = %v, want them to read", call.name, err)
		return
	}
	if after != before {
		report.Errorf("%s on a head that moved wrote to the pull request: state before %+v, after %+v", call.name, before, after)
	}
}

type reviewActions struct {
	review  contracts.ReviewSubmission
	comment contracts.LineComment
	merge   contracts.PullRequestMerge
}

func newReviewActions(target ReviewTarget, head contracts.CommitSHA) (reviewActions, error) {
	review, err := contracts.NewReviewSubmission(target.Pull, head, contracts.ReviewVerdictComment, reviewText)
	if err != nil {
		return reviewActions{}, err
	}
	comment, err := contracts.NewLineComment(target.Pull, head, target.Path, target.Line, contracts.DiffSideRight, commentText)
	if err != nil {
		return reviewActions{}, err
	}
	merge, err := contracts.NewPullRequestMerge(target.Pull, contracts.MergeMethodMerge, head)
	if err != nil {
		return reviewActions{}, err
	}
	return reviewActions{review: review, comment: comment, merge: merge}, nil
}

func (a reviewActions) calls(reviewer contracts.ForgeReviewer) []namedCall {
	return []namedCall{
		{"SubmitReview", func(ctx context.Context) error {
			return reviewer.SubmitReview(ctx, a.review)
		}},
		{"CommentOnLine", func(ctx context.Context) error {
			return reviewer.CommentOnLine(ctx, a.comment)
		}},
		{"MergeAtHead", func(ctx context.Context) error {
			return reviewer.MergeAtHead(ctx, a.merge)
		}},
	}
}

type reviewSnapshot struct {
	head    contracts.CommitSHA
	state   contracts.PullRequestState
	latest  contracts.ReviewID
	threads int
}

func readReviewSnapshot(forge contracts.Forge, ref contracts.PullRequestRef) (reviewSnapshot, error) {
	pull, err := readPullRequest(forge, ref)
	if err != nil {
		return reviewSnapshot{}, err
	}
	threads, err := readThreadCount(forge, ref)
	if err != nil {
		return reviewSnapshot{}, err
	}
	return reviewSnapshot{head: pull.HeadSHA, state: pull.State, latest: pull.LatestReview, threads: threads}, nil
}

func readThreadCount(forge contracts.Forge, ref contracts.PullRequestRef) (int, error) {
	var cursor contracts.PageCursor
	count := 0
	for range maxThreadPages {
		position := cursor
		page, err := withDeadline(context.Background(), callTimeout, func(ctx context.Context) (contracts.Page[contracts.ReviewThread], error) {
			return forge.ReviewThreads(ctx, ref, contracts.PageRequest{Cursor: position})
		})
		if err != nil {
			return 0, err
		}
		count += len(page.Items)
		if page.Next == "" {
			return count, nil
		}
		cursor = page.Next
	}
	return 0, fmt.Errorf("%w: %d pages", errThreadListingEndless, maxThreadPages)
}

func readPullRequest(forge contracts.Forge, ref contracts.PullRequestRef) (contracts.PullRequest, error) {
	return withDeadline(context.Background(), callTimeout, func(ctx context.Context) (contracts.PullRequest, error) {
		return forge.PullRequest(ctx, ref, "")
	})
}

func staleHead(current contracts.CommitSHA) (contracts.CommitSHA, error) {
	candidate, err := contracts.ParseCommitSHA(staleCommitText)
	if err != nil {
		return contracts.CommitSHA{}, err
	}
	if candidate != current {
		return candidate, nil
	}
	return contracts.ParseCommitSHA(otherCommitText)
}
