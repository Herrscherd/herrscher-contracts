package forgetest

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type reviewBook struct {
	head    contracts.CommitSHA
	state   contracts.PullRequestState
	latest  contracts.ReviewID
	reviews int
	threads int
}

type verbFault struct {
	acceptsStale  bool
	writesOnStale bool
	otherError    bool
}

type reviewFaults struct {
	review        verbFault
	comment       verbFault
	merge         verbFault
	skipsValidate bool
	mergesNothing bool
}

type reviewingForge struct {
	fakeForge

	book   *reviewBook
	faults reviewFaults
}

const reviewThreadPageSize = 2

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

func (f reviewingForge) ReviewThreads(_ context.Context, _ contracts.PullRequestRef, page contracts.PageRequest) (contracts.Page[contracts.ReviewThread], error) {
	start := 0
	if page.Cursor != "" {
		parsed, err := strconv.Atoi(string(page.Cursor))
		if err != nil {
			return contracts.Page[contracts.ReviewThread]{}, err
		}
		start = parsed
	}
	size := page.Limit
	if size < 1 {
		size = reviewThreadPageSize
	}
	end := min(start+size, f.book.threads)
	var next contracts.PageCursor
	if end < f.book.threads {
		next = contracts.PageCursor(strconv.Itoa(end))
	}
	return contracts.Page[contracts.ReviewThread]{Items: make([]contracts.ReviewThread, end-start), Next: next}, nil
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
	return f.admit(f.faults.review, review.Head(), func() {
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
	return f.admit(f.faults.comment, comment.Head(), func() { f.book.threads++ })
}

func (f reviewingForge) ResolveThread(context.Context, contracts.ThreadRef) error {
	return f.refusal()
}

func (f reviewingForge) UnresolveThread(context.Context, contracts.ThreadRef) error {
	return f.refusal()
}

func (f reviewingForge) MergeAtHead(_ context.Context, merge contracts.PullRequestMerge) error {
	if !f.faults.skipsValidate {
		if err := merge.Validate(); err != nil {
			return err
		}
	}
	return f.admit(f.faults.merge, merge.Head(), func() {
		if !f.faults.mergesNothing {
			f.book.state = contracts.PullRequestMerged
		}
	})
}

func (f reviewingForge) admit(fault verbFault, head contracts.CommitSHA, write func()) error {
	if head == f.book.head || fault.acceptsStale {
		write()
		return nil
	}
	if fault.writesOnStale {
		write()
	}
	if fault.otherError {
		return contracts.ErrForgeWrongHost
	}
	return contracts.ErrHeadMoved
}

func anchorFailures(t *testing.T, book *reviewBook, faults reviewFaults) []string {
	t.Helper()
	forge := reviewingForge{book: book, faults: faults}
	rec := &recorder{}
	checkReviewerAnchorsOnHead(rec, forge, forge, reviewTarget(t))
	return rec.failures
}

const currentHeadText = "0123456789abcdef0123456789abcdef01234567"

func TestCheckReviewerAnchorsOnHeadPassesAReviewerThatAnchors(t *testing.T) {
	if failures := anchorFailures(t, newReviewBook(t, currentHeadText), reviewFaults{}); len(failures) != 0 {
		t.Fatalf("anchoring reviewer reported failures: %q", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadPassesWhenTheCurrentHeadIsTheFirstStaleCandidate(t *testing.T) {
	if failures := anchorFailures(t, newReviewBook(t, staleCommitText), reviewFaults{}); len(failures) != 0 {
		t.Fatalf("reviewer whose head is the first stale candidate reported failures: %q", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadPassesAReviewerWhoseThreadsSpanSeveralPages(t *testing.T) {
	book := newReviewBook(t, currentHeadText)
	book.threads = 5
	if failures := anchorFailures(t, book, reviewFaults{}); len(failures) != 0 {
		t.Fatalf("reviewer whose threads span several pages reported failures: %q", failures)
	}
}

func TestCheckReviewerAnchorsOnHeadCatchesEachVerbThatDoesNotAnchor(t *testing.T) {
	cases := []struct {
		name   string
		faults reviewFaults
		want   string
	}{
		{"review accepts a moved head", reviewFaults{review: verbFault{acceptsStale: true}}, "SubmitReview on a head that moved: error"},
		{"comment accepts a moved head", reviewFaults{comment: verbFault{acceptsStale: true}}, "CommentOnLine on a head that moved: error"},
		{"merge accepts a moved head", reviewFaults{merge: verbFault{acceptsStale: true}}, "MergeAtHead on a head that moved: error"},
		{"review writes before refusing", reviewFaults{review: verbFault{writesOnStale: true}}, "SubmitReview on a head that moved wrote"},
		{"comment writes before refusing", reviewFaults{comment: verbFault{writesOnStale: true}}, "CommentOnLine on a head that moved wrote"},
		{"merge writes before refusing", reviewFaults{merge: verbFault{writesOnStale: true}}, "MergeAtHead on a head that moved wrote"},
		{"review answers another error", reviewFaults{review: verbFault{otherError: true}}, "SubmitReview on a head that moved: error"},
		{"comment answers another error", reviewFaults{comment: verbFault{otherError: true}}, "CommentOnLine on a head that moved: error"},
		{"merge answers another error", reviewFaults{merge: verbFault{otherError: true}}, "MergeAtHead on a head that moved: error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failures := anchorFailures(t, newReviewBook(t, currentHeadText), tc.faults)
			if !containsFailure(failures, tc.want) {
				t.Fatalf("reviewer reported %q, want a failure containing %q", failures, tc.want)
			}
		})
	}
}

func TestCheckReviewerAnchorsOnHeadCatchesACommentWrittenOnAMovedHeadBeyondTheFirstPage(t *testing.T) {
	book := newReviewBook(t, currentHeadText)
	book.threads = reviewThreadPageSize
	failures := anchorFailures(t, book, reviewFaults{comment: verbFault{writesOnStale: true}})
	if !containsFailure(failures, "CommentOnLine on a head that moved wrote") {
		t.Fatalf("reviewer that writes a thread past the first page reported %q, want the write on a moved head", failures)
	}
}

type endlessThreadsForge struct {
	reviewingForge
}

func (endlessThreadsForge) ReviewThreads(context.Context, contracts.PullRequestRef, contracts.PageRequest) (contracts.Page[contracts.ReviewThread], error) {
	return contracts.Page[contracts.ReviewThread]{Next: "more"}, nil
}

func TestCheckReviewerAnchorsOnHeadReportsAThreadListingThatNeverEnds(t *testing.T) {
	rec := &recorder{}
	forge := endlessThreadsForge{reviewingForge{book: newReviewBook(t, currentHeadText)}}
	checkReviewerAnchorsOnHead(rec, forge, forge, reviewTarget(t))
	if !containsFailure(rec.failures, "page budget") {
		t.Fatalf("thread listing that never ends reported %q, want the page budget", rec.failures)
	}
}

type slowThreadsForge struct {
	reviewingForge

	pace  time.Duration
	pages int
}

func (f slowThreadsForge) ReviewThreads(ctx context.Context, _ contracts.PullRequestRef, page contracts.PageRequest) (contracts.Page[contracts.ReviewThread], error) {
	timer := time.NewTimer(f.pace)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return contracts.Page[contracts.ReviewThread]{}, ctx.Err()
	case <-timer.C:
	}
	index := 0
	if page.Cursor != "" {
		parsed, err := strconv.Atoi(string(page.Cursor))
		if err != nil {
			return contracts.Page[contracts.ReviewThread]{}, err
		}
		index = parsed
	}
	var next contracts.PageCursor
	if index+1 < f.pages {
		next = contracts.PageCursor(strconv.Itoa(index + 1))
	}
	return contracts.Page[contracts.ReviewThread]{Next: next}, nil
}

func TestCheckReviewerAnchorsOnHeadReportsAThreadListingPastTheSharedBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &recorder{}
		forge := slowThreadsForge{
			reviewingForge: reviewingForge{book: newReviewBook(t, currentHeadText)},
			pace:           9 * time.Second,
			pages:          15,
		}
		checkReviewerAnchorsOnHead(rec, forge, forge, reviewTarget(t))
		if !containsFailure(rec.failures, "walk budget") {
			t.Fatalf("slow thread listing past the budget reported %q, want the walk budget", rec.failures)
		}
	})
}

func TestCheckReviewerAnchorsOnHeadCatchesAMergeThatDoesNotMerge(t *testing.T) {
	failures := anchorFailures(t, newReviewBook(t, currentHeadText), reviewFaults{mergesNothing: true})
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
