package contracts

import (
	"context"
	"fmt"
	"strings"
)

// ForgeReviewer is the optional port of a forge that moves a pull request through review: it marks a draft ready, submits a review, comments on a line of the diff, resolves a thread and merges at a known head, which a plugin implements beside [Forge] when its forge grants them.
// The plugin calls Validate on a [ReviewSubmission], a [LineComment] or a [PullRequestMerge] before it acts on it.
// MarkReadyForReview turns the draft pull request ref ready for review.
// SubmitReview submits review once the plugin has validated it.
// CommentOnLine comments on a line of the diff once the plugin has validated the comment.
// ResolveThread resolves the review thread.
// MergeAtHead merges the pull request at the head merge names, once the plugin has validated the merge.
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
	review := ReviewSubmission{ref: ref, verdict: verdict, body: body}
	if err := review.Validate(); err != nil {
		return ReviewSubmission{}, err
	}
	return review, nil
}

// Validate refuses the zero pull request with [ErrInvalidRef], a verdict outside its closed set with [ErrInvalidReviewVerdict] and a body with no text for a verdict that asks for changes or leaves a comment with [ErrReviewBodyRequired].
func (r ReviewSubmission) Validate() error {
	switch {
	case r.ref == (PullRequestRef{}):
		return ErrInvalidRef
	case !r.verdict.known():
		return fmt.Errorf("%s: %w", r.verdict, ErrInvalidReviewVerdict)
	case r.verdict.needsBody() && strings.TrimSpace(r.body) == "":
		return ErrReviewBodyRequired
	}
	return nil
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
	comment := LineComment{ref: ref, path: path, line: line, side: side, body: body}
	if err := comment.Validate(); err != nil {
		return LineComment{}, err
	}
	return comment, nil
}

// Validate refuses the zero pull request with [ErrInvalidRef], a path that is not a relative path inside the repository with [ErrInvalidDiffPath], a line below 1 with [ErrInvalidDiffLine], a side outside its closed set with [ErrInvalidDiffSide] and a body with no text with [ErrEmptyComment].
func (c LineComment) Validate() error {
	switch {
	case c.ref == (PullRequestRef{}):
		return ErrInvalidRef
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

// Path is the path of the file the line is in, relative to the repository root.
func (c LineComment) Path() string { return c.path }

// Line is the line number of the comment, from 1.
func (c LineComment) Line() int { return c.line }

// Side is the side of the diff the line is read from.
func (c LineComment) Side() DiffSide { return c.side }

// Body is the text of the comment.
func (c LineComment) Body() string { return c.body }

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

// Validate refuses the zero pull request with [ErrInvalidRef], a method other than [MergeMethodMerge] with [ErrMergeMethodRefused] and a zero head with [ErrInvalidCommitSHA].
func (m PullRequestMerge) Validate() error {
	switch {
	case m.ref == (PullRequestRef{}):
		return ErrInvalidRef
	case m.method != MergeMethodMerge:
		return fmt.Errorf("%s: %w", m.method, ErrMergeMethodRefused)
	case m.head == (CommitSHA{}):
		return ErrInvalidCommitSHA
	}
	return nil
}

// Ref is the pull request to merge.
func (m PullRequestMerge) Ref() PullRequestRef { return m.ref }

// Method is the merge method, always [MergeMethodMerge].
func (m PullRequestMerge) Method() MergeMethod { return m.method }

// Head is the commit the head of the branch must still be at for the merge to proceed.
func (m PullRequestMerge) Head() CommitSHA { return m.head }
