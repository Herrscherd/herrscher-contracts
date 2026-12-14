package forgetest

import (
	"context"
	"strconv"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type reviewBook struct {
	head    contracts.CommitSHA
	state   contracts.PullRequestState
	latest  contracts.ReviewID
	reviews int
	threads int
}

type reviewFaults struct {
	ignoresHead   bool
	writesOnStale bool
	skipsValidate bool
	mergesNothing bool
}

type reviewingForge struct {
	fakeForge

	book   *reviewBook
	faults reviewFaults
}

func newReviewBook(t *testing.T, headText string) *reviewBook {
	t.Helper()
	head, err := contracts.ParseCommitSHA(headText)
	if err != nil {
		t.Fatalf("ParseCommitSHA(%q) error = %v", headText, err)
	}
	return &reviewBook{head: head, state: contracts.PullRequestOpen}
}

func reviewTarget(t *testing.T) ReviewTarget {
	t.Helper()
	repo, err := contracts.ParseRepoRef("github.example.com/octo/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef() error = %v", err)
	}
	pull, err := contracts.NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatalf("NewPullRequestRef() error = %v", err)
	}
	return ReviewTarget{Pull: pull, Path: "main.go", Line: 3}
}

func (f reviewingForge) PullRequest(context.Context, contracts.PullRequestRef, contracts.Revision) (contracts.PullRequest, error) {
	return contracts.PullRequest{HeadSHA: f.book.head, State: f.book.state, LatestReview: f.book.latest}, nil
}

func (f reviewingForge) ReviewThreads(context.Context, contracts.PullRequestRef, contracts.PageRequest) (contracts.Page[contracts.ReviewThread], error) {
	return contracts.Page[contracts.ReviewThread]{Items: make([]contracts.ReviewThread, f.book.threads)}, nil
}

func (f reviewingForge) MarkReadyForReview(context.Context, contracts.PullRequestRef) error {
	return f.refusal()
}

func (f reviewingForge) SubmitReview(_ context.Context, review contracts.ReviewSubmission) error {
	if !f.faults.skipsValidate {
		if err := review.Validate(); err != nil {
			return err
		}
	}
	return f.admit(review.Head(), func() {
		f.book.reviews++
		f.book.latest = contracts.ReviewID(strconv.Itoa(f.book.reviews))
	})
}

func (f reviewingForge) CommentOnLine(_ context.Context, comment contracts.LineComment) error {
	if !f.faults.skipsValidate {
		if err := comment.Validate(); err != nil {
			return err
		}
	}
	return f.admit(comment.Head(), func() { f.book.threads++ })
}

func (f reviewingForge) ResolveThread(context.Context, contracts.ThreadRef) error {
	return f.refusal()
}

func (f reviewingForge) MergeAtHead(_ context.Context, merge contracts.PullRequestMerge) error {
	if !f.faults.skipsValidate {
		if err := merge.Validate(); err != nil {
			return err
		}
	}
	return f.admit(merge.Head(), func() {
		if !f.faults.mergesNothing {
			f.book.state = contracts.PullRequestMerged
		}
	})
}

func (f reviewingForge) admit(head contracts.CommitSHA, write func()) error {
	if head == f.book.head || f.faults.ignoresHead {
		write()
		return nil
	}
	if f.faults.writesOnStale {
		write()
	}
	return contracts.ErrHeadMoved
}

func anchorFailures(t *testing.T, headText string, faults reviewFaults) []string {
	t.Helper()
	forge := reviewingForge{book: newReviewBook(t, headText), faults: faults}
	rec := &recorder{}
	checkReviewerAnchorsOnHead(rec, forge, forge, reviewTarget(t))
	return rec.failures
}

const currentHeadText = "0123456789abcdef0123456789abcdef01234567"

func TestCheckReviewerAnchorsOnHeadPassesAReviewerThatAnchors(t *testing.T) {
	if failures := anchorFailures(t, currentHeadText, reviewFaults{}); len(failures) != 0 {
		t.Fatalf("anchoring reviewer reported failures: %q", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadPassesWhenTheCurrentHeadIsTheFirstStaleCandidate(t *testing.T) {
	if failures := anchorFailures(t, staleCommitText, reviewFaults{}); len(failures) != 0 {
		t.Fatalf("reviewer whose head is the first stale candidate reported failures: %q", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadCatchesAReviewerThatIgnoresTheHead(t *testing.T) {
	failures := anchorFailures(t, currentHeadText, reviewFaults{ignoresHead: true})
	if !containsFailure(failures, "want ErrHeadMoved") {
		t.Fatalf("reviewer that ignores the head reported %q, want a call that did not return ErrHeadMoved", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadCatchesAReviewerThatWritesBeforeRefusing(t *testing.T) {
	failures := anchorFailures(t, currentHeadText, reviewFaults{writesOnStale: true})
	if !containsFailure(failures, "wrote to the pull request") {
		t.Fatalf("reviewer that writes before refusing reported %q, want a write on a moved head", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadCatchesAMergeThatDoesNotMerge(t *testing.T) {
	failures := anchorFailures(t, currentHeadText, reviewFaults{mergesNothing: true})
	if !containsFailure(failures, "pull request state") {
		t.Fatalf("reviewer whose merge does nothing reported %q, want the state after the merge", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadReportsATargetWithAnInvalidDiffPath(t *testing.T) {
	rec := &recorder{}
	forge := reviewingForge{book: newReviewBook(t, currentHeadText)}
	target := reviewTarget(t)
	target.Path = ""
	checkReviewerAnchorsOnHead(rec, forge, forge, target)
	if len(rec.failures) != 1 || !strings.Contains(rec.failures[0], "review target") {
		t.Fatalf("target with an empty path reported %q, want one failure naming the review target", rec.failures)
	}
}

func TestCheckReviewerRefusesInvalidInputPassesAValidatingReviewer(t *testing.T) {
	CheckReviewerRefusesInvalidInput(t, reviewingForge{book: newReviewBook(t, currentHeadText)})
}

func TestCheckReviewerRefusesInvalidInputCatchesAReviewerThatSkipsValidation(t *testing.T) {
	rec := &recorder{}
	reviewer := reviewingForge{book: newReviewBook(t, currentHeadText), faults: reviewFaults{skipsValidate: true}}
	checkReviewerRefusesInvalidInput(rec, reviewer)
	if len(rec.failures) != 3 {
		t.Fatalf("reviewer that skips validation reported %d failures, want one per verb (3): %q", len(rec.failures), rec.failures)
	}
}

func containsFailure(failures []string, text string) bool {
	for _, failure := range failures {
		if strings.Contains(failure, text) {
			return true
		}
	}
	return false
}
