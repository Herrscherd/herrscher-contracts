package contracts

import (
	"context"
	"fmt"
	"strings"
)

// ForgeReviewer is the optional port of a forge that moves a pull request through review: it marks a draft ready, submits a review, comments on a line of the diff, resolves a thread and merges at a known head, which a plugin implements beside [Forge] when its forge grants them.
type ForgeReviewer interface {
	MarkReadyForReview(ctx context.Context, ref PullRequestRef) error
	SubmitReview(ctx context.Context, review ReviewSubmission) error
	CommentOnLine(ctx context.Context, comment LineComment) error
	ResolveThread(ctx context.Context, thread ThreadRef) error
	MergeAtHead(ctx context.Context, merge PullRequestMerge) error
}

// ReviewSubmission is a review of a pull request: the verdict it gives and the text that goes with it.
type ReviewSubmission struct {
	ref     PullRequestRef
	verdict ReviewVerdict
	body    string
}

// NewReviewSubmission returns the review of ref with verdict and body, refusing a verdict outside its closed set with [ErrInvalidReviewVerdict] and, for a verdict that asks for changes or leaves a comment, a body with no text with [ErrReviewBodyRequired].
func NewReviewSubmission(ref PullRequestRef, verdict ReviewVerdict, body string) (ReviewSubmission, error) {
	if ref == (PullRequestRef{}) {
		return ReviewSubmission{}, ErrInvalidRef
	}
	if !verdict.known() {
		return ReviewSubmission{}, fmt.Errorf("%s: %w", verdict, ErrInvalidReviewVerdict)
	}
	if verdict.needsBody() && strings.TrimSpace(body) == "" {
		return ReviewSubmission{}, ErrReviewBodyRequired
	}
	return ReviewSubmission{ref: ref, verdict: verdict, body: body}, nil
}

// Ref is the pull request the review is of.
func (r ReviewSubmission) Ref() PullRequestRef { return r.ref }

// Verdict is the verdict the review gives.
func (r ReviewSubmission) Verdict() ReviewVerdict { return r.verdict }

// Body is the text of the review, empty for an approval that carries none.
func (r ReviewSubmission) Body() string { return r.body }

// LineComment is a comment anchored to one line of the diff of a pull request, on the side of the diff the line is read from.
type LineComment struct {
	ref  PullRequestRef
	path string
	line int
	side DiffSide
	body string
}

// NewLineComment returns the comment on line of path, on side of the diff of ref, refusing a zero pull request with [ErrInvalidRef], a path that is not a relative path inside the repository with [ErrInvalidDiffPath], a line below 1 with [ErrInvalidDiffLine], a side outside its closed set with [ErrInvalidDiffSide] and a body with no text with [ErrEmptyComment].
func NewLineComment(ref PullRequestRef, path string, line int, side DiffSide, body string) (LineComment, error) {
	switch {
	case ref == (PullRequestRef{}):
		return LineComment{}, ErrInvalidRef
	case !validDiffPath(path):
		return LineComment{}, ErrInvalidDiffPath
	case line < 1:
		return LineComment{}, ErrInvalidDiffLine
	case !side.known():
		return LineComment{}, fmt.Errorf("%s: %w", side, ErrInvalidDiffSide)
	case strings.TrimSpace(body) == "":
		return LineComment{}, ErrEmptyComment
	}
	return LineComment{ref: ref, path: path, line: line, side: side, body: body}, nil
}

// Ref is the pull request the comment belongs to.
func (c LineComment) Ref() PullRequestRef { return c.ref }

// Path is the path of the file the line is in, relative to the repository root.
func (c LineComment) Path() string { return c.path }

// Line is the line number of the comment, from 1.
func (c LineComment) Line() int { return c.line }

// Side is the side of the diff the line is read from.
func (c LineComment) Side() DiffSide { return c.side }

// Body is the text of the comment.
func (c LineComment) Body() string { return c.body }

func validDiffPath(text string) bool {
	if text == "" || strings.HasPrefix(text, "/") || !allBytes(text, isDiffPathByte) {
		return false
	}
	for _, segment := range strings.Split(text, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func isDiffPathByte(character byte) bool {
	return character >= 0x20 && character != 0x7f
}

// PullRequestMerge is the merge of a pull request into its base branch, made only while the head of the branch is still the commit it names.
type PullRequestMerge struct {
	ref    PullRequestRef
	method MergeMethod
	head   CommitSHA
}

// NewPullRequestMerge returns the merge of ref by method, guarded by head, refusing a method other than [MergeMethodMerge] with [ErrMergeMethodRefused], since squash and rebase rewrite the commits a review read, and a zero head with [ErrInvalidCommitSHA].
func NewPullRequestMerge(ref PullRequestRef, method MergeMethod, head CommitSHA) (PullRequestMerge, error) {
	switch {
	case ref == (PullRequestRef{}):
		return PullRequestMerge{}, ErrInvalidRef
	case method != MergeMethodMerge:
		return PullRequestMerge{}, fmt.Errorf("%s: %w", method, ErrMergeMethodRefused)
	case head == (CommitSHA{}):
		return PullRequestMerge{}, ErrInvalidCommitSHA
	}
	return PullRequestMerge{ref: ref, method: method, head: head}, nil
}

// Ref is the pull request to merge.
func (m PullRequestMerge) Ref() PullRequestRef { return m.ref }

// Method is the merge method, always [MergeMethodMerge].
func (m PullRequestMerge) Method() MergeMethod { return m.method }

// Head is the commit the head of the branch must still be at for the merge to proceed.
func (m PullRequestMerge) Head() CommitSHA { return m.head }
