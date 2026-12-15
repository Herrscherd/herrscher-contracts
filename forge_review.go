package contracts

import (
	"context"
	"fmt"
	"strings"
)

// ForgeReviewer is the optional port of a forge that moves a pull request through review, beside [Forge], whose SubmitReview, CommentOnLine and MergeAtHead act only on a [ReviewSubmission], a [LineComment] or a [PullRequestMerge] whose Validate passes.
type ForgeReviewer interface {
	// MarkReadyForReview turns the draft pull request ref ready for review.
	MarkReadyForReview(ctx context.Context, ref PullRequestRef) error
	// SubmitReview submits the review on the head it names, refusing with ErrHeadMoved when the head it reads just before writing is no longer that commit, a head that moves after that read leaving the review on the commit it names, and with ErrForgeWriteRefused a review the forge refused as invalid.
	SubmitReview(ctx context.Context, review ReviewSubmission) error
	// CommentOnLine comments on a line of the diff on the head the comment names, refusing with ErrHeadMoved when the head it reads just before writing is no longer that commit, a head that moves after that read leaving the comment on the commit it names, and with ErrForgeWriteRefused a comment the forge refused as invalid.
	CommentOnLine(ctx context.Context, comment LineComment) error
	// ResolveThread resolves the review thread.
	ResolveThread(ctx context.Context, thread ThreadRef) error
	// UnresolveThread reopens the review thread.
	UnresolveThread(ctx context.Context, thread ThreadRef) error
	// MergeAtHead merges with a merge commit at the head merge names, refusing with ErrHeadMoved a head that changed, with ForgeMergeRefusedError a merge the forge refused with a state and with ErrForgeWriteRefused one it refused as invalid.
	MergeAtHead(ctx context.Context, merge PullRequestMerge) error
}

// ReviewSubmission is a review of a pull request: the verdict it gives, the text that goes with it and the head commit it was read at.
type ReviewSubmission struct {
	ref     PullRequestRef
	head    CommitSHA
	verdict ReviewVerdict
	body    string
}

// NewReviewSubmission returns the review of ref read at head, with verdict and body, refusing a zero head with [ErrInvalidCommitSHA], a verdict outside its closed set with [ErrInvalidReviewVerdict] and, for a verdict that asks for changes or leaves a comment, a body with no text with [ErrReviewBodyRequired].
func NewReviewSubmission(ref PullRequestRef, head CommitSHA, verdict ReviewVerdict, body string) (ReviewSubmission, error) {
	review := ReviewSubmission{ref: ref, head: head, verdict: verdict, body: body}
	if err := review.Validate(); err != nil {
		return ReviewSubmission{}, err
	}
	return review, nil
}

// Validate refuses the zero pull request with [ErrInvalidRef], a zero head with [ErrInvalidCommitSHA], a verdict outside its closed set with [ErrInvalidReviewVerdict] and a body with no text for a verdict that asks for changes or leaves a comment with [ErrReviewBodyRequired].
func (r ReviewSubmission) Validate() error {
	if err := validAnchor(r.ref, r.head); err != nil {
		return err
	}
	switch {
	case !r.verdict.known():
		return fmt.Errorf("%s: %w", r.verdict, ErrInvalidReviewVerdict)
	case r.verdict.needsBody() && strings.TrimSpace(r.body) == "":
		return ErrReviewBodyRequired
	}
	return nil
}

// Ref is the pull request the review is of.
func (r ReviewSubmission) Ref() PullRequestRef { return r.ref }

// Head is the commit of the pull request the review was read at, which the head must still be for the review to be submitted.
func (r ReviewSubmission) Head() CommitSHA { return r.head }

// Verdict is the verdict the review gives.
func (r ReviewSubmission) Verdict() ReviewVerdict { return r.verdict }

// Body is the text of the review, empty for an approval that carries none.
func (r ReviewSubmission) Body() string { return r.body }

// LineComment is a comment anchored to one line of the diff of a pull request, on the side of the diff the line is read from, at the head the line was read at.
type LineComment struct {
	ref  PullRequestRef
	head CommitSHA
	path string
	line int
	side DiffSide
	body string
}

// NewLineComment returns the comment on line of path, on side of the diff of ref read at head, refusing a zero pull request with [ErrInvalidRef], a zero head with [ErrInvalidCommitSHA], a path that is not a relative path inside the repository with [ErrInvalidDiffPath], a line below 1 with [ErrInvalidDiffLine], a side outside its closed set with [ErrInvalidDiffSide] and a body with no text with [ErrEmptyComment].
func NewLineComment(ref PullRequestRef, head CommitSHA, path string, line int, side DiffSide, body string) (LineComment, error) {
	comment := LineComment{ref: ref, head: head, path: path, line: line, side: side, body: body}
	if err := comment.Validate(); err != nil {
		return LineComment{}, err
	}
	return comment, nil
}

// Validate refuses the zero pull request with [ErrInvalidRef], a zero head with [ErrInvalidCommitSHA], a path that is not a relative path inside the repository with [ErrInvalidDiffPath], a line below 1 with [ErrInvalidDiffLine], a side outside its closed set with [ErrInvalidDiffSide] and a body with no text with [ErrEmptyComment].
func (c LineComment) Validate() error {
	if err := validAnchor(c.ref, c.head); err != nil {
		return err
	}
	switch {
	case !validDiffPath(c.path):
		return ErrInvalidDiffPath
	case c.line < 1:
		return ErrInvalidDiffLine
	case !c.side.known():
		return fmt.Errorf("%s: %w", c.side, ErrInvalidDiffSide)
	case strings.TrimSpace(c.body) == "":
		return ErrEmptyComment
	}
	return nil
}

// Ref is the pull request the comment belongs to.
func (c LineComment) Ref() PullRequestRef { return c.ref }

// Head is the commit of the pull request the line was read at, which the head must still be for the comment to be posted.
func (c LineComment) Head() CommitSHA { return c.head }

// Path is the path of the file the line is in, relative to the repository root.
func (c LineComment) Path() string { return c.path }

// Line is the line number of the comment, from 1.
func (c LineComment) Line() int { return c.line }

// Side is the side of the diff the line is read from.
func (c LineComment) Side() DiffSide { return c.side }

// Body is the text of the comment.
func (c LineComment) Body() string { return c.body }

func validAnchor(ref PullRequestRef, head CommitSHA) error {
	switch {
	case ref == (PullRequestRef{}):
		return ErrInvalidRef
	case head == (CommitSHA{}):
		return ErrInvalidCommitSHA
	}
	return nil
}

func validDiffPath(text string) bool {
	return strings.TrimSpace(text) != "" && pathFault(text) == ""
}

// PullRequestMerge is the merge of a pull request into its base branch, made only while the head of the branch is still the commit it names.
type PullRequestMerge struct {
	ref    PullRequestRef
	method MergeMethod
	head   CommitSHA
}

// NewPullRequestMerge returns the merge of ref by method, guarded by head, refusing a method other than [MergeMethodMerge] with [ErrMergeMethodRefused], since squash and rebase rewrite the commits a review read, and a zero head with [ErrInvalidCommitSHA].
func NewPullRequestMerge(ref PullRequestRef, method MergeMethod, head CommitSHA) (PullRequestMerge, error) {
	merge := PullRequestMerge{ref: ref, method: method, head: head}
	if err := merge.Validate(); err != nil {
		return PullRequestMerge{}, err
	}
	return merge, nil
}

// Validate refuses the zero pull request with [ErrInvalidRef], a zero head with [ErrInvalidCommitSHA] and a method other than [MergeMethodMerge] with [ErrMergeMethodRefused].
func (m PullRequestMerge) Validate() error {
	if err := validAnchor(m.ref, m.head); err != nil {
		return err
	}
	if m.method != MergeMethodMerge {
		return fmt.Errorf("%s: %w", m.method, ErrMergeMethodRefused)
	}
	return nil
}

// Ref is the pull request to merge.
func (m PullRequestMerge) Ref() PullRequestRef { return m.ref }

// Method is the merge method, always [MergeMethodMerge].
func (m PullRequestMerge) Method() MergeMethod { return m.method }

// Head is the commit the head of the branch must still be at for the merge to proceed.
func (m PullRequestMerge) Head() CommitSHA { return m.head }
