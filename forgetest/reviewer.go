package forgetest

import (
	"context"
	"errors"
	"fmt"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	forgeport "github.com/Herrscherd/herrscher-contracts/forge"
)

// ReviewTarget names the pull request a review check acts on: an open pull request whose diff holds line Line of Path on the right side. The check merges that pull request, so it must be one the plugin's tests own.
type ReviewTarget struct {
	Pull forgeport.PullRequestRef
	Path string
	Line int
}

const (
	staleCommitText = "1111111111111111111111111111111111111111"
	otherCommitText = "2222222222222222222222222222222222222222"
	reviewText      = "conformance review"
	commentText     = "conformance comment"
)

// CheckReviewerRefusesInvalidInput calls SubmitReview, CommentOnLine and MergeAtHead of reviewer with the zero value of their input, and fails the test unless each returns an error matching [forge.ErrInvalidRef].
func CheckReviewerRefusesInvalidInput(tb testing.TB, reviewer forgeport.Reviewer) {
	tb.Helper()
	checkReviewerRefusesInvalidInput(tb, reviewer)
}

func checkReviewerRefusesInvalidInput(report reporter, reviewer forgeport.Reviewer) {
	report.Helper()
	calls := []namedCall{
		{"SubmitReview", func(ctx context.Context) error {
			return reviewer.SubmitReview(ctx, forgeport.ReviewSubmission{})
		}},
		{"CommentOnLine", func(ctx context.Context) error {
			return reviewer.CommentOnLine(ctx, forgeport.LineComment{})
		}},
		{"MergeAtHead", func(ctx context.Context) error {
			return reviewer.MergeAtHead(ctx, forgeport.PullRequestMerge{})
		}},
	}
	for _, call := range calls {
		if callErr := runWithDeadline(call, callTimeout); !errors.Is(callErr, forgeport.ErrInvalidRef) {
			report.Errorf("%s with a zero value: error = %v, want ErrInvalidRef", call.name, callErr)
		}
	}
}

// CheckReviewerAnchorsOnHead reads the head of target through forge, then fails the test unless a review, a line comment and a merge anchored on that head succeed, and a review, a line comment and a merge anchored on another head return [forge.ErrHeadMoved] without writing anything. It merges target last, so target is closed by the check.
func CheckReviewerAnchorsOnHead(tb testing.TB, forge forgeport.Forge, reviewer forgeport.Reviewer, target ReviewTarget) {
	tb.Helper()
	checkReviewerAnchorsOnHead(tb, forge, reviewer, target)
}

func checkReviewerAnchorsOnHead(report reporter, forge forgeport.Forge, reviewer forgeport.Reviewer, target ReviewTarget) {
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
	checkRefusedWithoutWriting(report, forge, target.Pull, staleActions.calls(reviewer))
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

func checkRefusedWithoutWriting(report reporter, forge forgeport.Forge, ref forgeport.PullRequestRef, calls []namedCall) {
	report.Helper()
	before, err := readReviewSnapshot(forge, ref)
	if err != nil {
		report.Errorf("PullRequest and ReviewThreads before the calls on a head that moved: error = %v, want them to read", err)
		return
	}
	for _, call := range calls {
		if callErr := runWithDeadline(call, callTimeout); !errors.Is(callErr, forgeport.ErrHeadMoved) {
			report.Errorf("%s on a head that moved: error = %v, want ErrHeadMoved", call.name, callErr)
		}
		var after reviewSnapshot
		after, err = readReviewSnapshot(forge, ref)
		if err != nil {
			report.Errorf("PullRequest and ReviewThreads after %s on a head that moved: error = %v, want them to read", call.name, err)
			return
		}
		if after != before {
			report.Errorf("%s on a head that moved wrote to the pull request: state before %+v, after %+v", call.name, before, after)
		}
		before = after
	}
}

type reviewActions struct {
	review  forgeport.ReviewSubmission
	comment forgeport.LineComment
	merge   forgeport.PullRequestMerge
}

func newReviewActions(target ReviewTarget, head forgeport.CommitSHA) (reviewActions, error) {
	review, err := forgeport.NewReviewSubmission(target.Pull, head, forgeport.ReviewVerdictComment, reviewText)
	if err != nil {
		return reviewActions{}, err
	}
	comment, err := forgeport.NewLineComment(target.Pull, head, target.Path, target.Line, forgeport.DiffSideRight, commentText)
	if err != nil {
		return reviewActions{}, err
	}
	merge, err := forgeport.NewPullRequestMerge(target.Pull, forgeport.MergeMethodMerge, head)
	if err != nil {
		return reviewActions{}, err
	}
	return reviewActions{review: review, comment: comment, merge: merge}, nil
}

func (a reviewActions) calls(reviewer forgeport.Reviewer) []namedCall {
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
	head    forgeport.CommitSHA
	state   contracts.PullRequestState
	latest  forgeport.ReviewID
	threads int
}

func readReviewSnapshot(forge forgeport.Forge, ref forgeport.PullRequestRef) (reviewSnapshot, error) {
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

func readThreadCount(forge forgeport.Forge, ref forgeport.PullRequestRef) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), listingTimeout)
	defer cancel()
	count := 0
	err := walkPages(ctx, callTimeout, func(callCtx context.Context, cursor forgeport.PageCursor) (forgeport.Page[forgeport.ReviewThread], error) {
		return forge.ReviewThreads(callCtx, ref, forgeport.PageRequest{Cursor: cursor})
	}, func(threads []forgeport.ReviewThread) {
		count += len(threads)
	})
	if err != nil {
		return 0, fmt.Errorf("ReviewThreads: %w", err)
	}
	return count, nil
}

func readPullRequest(forge forgeport.Forge, ref forgeport.PullRequestRef) (forgeport.PullRequest, error) {
	return withDeadline(context.Background(), callTimeout, func(ctx context.Context) (forgeport.PullRequest, error) {
		return forge.PullRequest(ctx, ref, "")
	})
}

func staleHead(current forgeport.CommitSHA) (forgeport.CommitSHA, error) {
	candidate, err := forgeport.ParseCommitSHA(staleCommitText)
	if err != nil {
		return forgeport.CommitSHA{}, err
	}
	if candidate != current {
		return candidate, nil
	}
	return forgeport.ParseCommitSHA(otherCommitText)
}
