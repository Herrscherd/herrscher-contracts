package contracts

import (
	"errors"
	"testing"
)

func reviewPullRequest(t *testing.T) PullRequestRef {
	t.Helper()
	ref, err := NewPullRequestRef(mustOctoHelloRepo(t), 7)
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

func reviewHead(t *testing.T) CommitSHA {
	t.Helper()
	head, err := ParseCommitSHA("0123456789abcdef0123456789abcdef01234567")
	if err != nil {
		t.Fatal(err)
	}
	return head
}

func TestNewReviewSubmissionRequiresTextForChangesAndComments(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	for _, verdict := range []ReviewVerdict{ReviewVerdictRequestChanges, ReviewVerdictComment} {
		for _, body := range []string{"", " \n\t"} {
			if _, err := NewReviewSubmission(ref, head, verdict, body); !errors.Is(err, ErrReviewBodyRequired) {
				t.Errorf("%s with body %q: error = %v, want ErrReviewBodyRequired", verdict, body, err)
			}
		}
	}
}

func TestNewReviewSubmissionAllowsAnApprovalWithoutText(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	review, err := NewReviewSubmission(ref, head, ReviewVerdictApprove, "")
	if err != nil {
		t.Fatalf("approval without text: %v", err)
	}
	if review.Ref() != ref || review.Head() != head || review.Verdict() != ReviewVerdictApprove || review.Body() != "" {
		t.Errorf("approval = %+v, want its reference, head, verdict and empty body", review)
	}
}

func TestNewReviewSubmissionRefusesAVerdictOutsideItsClosedSet(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	for _, verdict := range []ReviewVerdict{0, 4, 9} {
		if _, err := NewReviewSubmission(ref, head, verdict, "text"); !errors.Is(err, ErrInvalidReviewVerdict) {
			t.Errorf("verdict %d: error = %v, want ErrInvalidReviewVerdict", int(verdict), err)
		}
	}
}

func TestNewReviewSubmissionRefusesAZeroPullRequest(t *testing.T) {
	if _, err := NewReviewSubmission(PullRequestRef{}, reviewHead(t), ReviewVerdictApprove, ""); !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("zero pull request: error = %v, want ErrInvalidRef", err)
	}
}

func TestNewReviewSubmissionRefusesAZeroHead(t *testing.T) {
	ref := reviewPullRequest(t)
	if _, err := NewReviewSubmission(ref, CommitSHA{}, ReviewVerdictApprove, ""); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Fatalf("zero head: error = %v, want ErrInvalidCommitSHA", err)
	}
}

func TestNewLineCommentRefusesAnInvalidAnchor(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	tests := []struct {
		name string
		ref  PullRequestRef
		path string
		line int
		side DiffSide
		body string
		want error
	}{
		{"zero pull request", PullRequestRef{}, "main.go", 1, DiffSideRight, "text", ErrInvalidRef},
		{"empty path", ref, "", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"absolute path", ref, "/etc/passwd", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"parent segment", ref, "a/../b.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"current segment", ref, "./a.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"empty segment", ref, "a//b.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"control byte", ref, "a\nb.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"backslash traversal", ref, `..\..\etc\hosts`, 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"backslash parent segment", ref, `docs\..\..\x`, 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"backslash separator", ref, `a\b.go`, 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"blank path", ref, " ", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"trailing slash", ref, "a/", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"zero width space", ref, "a\u200bb.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"bidi override", ref, "a/\u202egnp.go", 1, DiffSideRight, "text", ErrInvalidDiffPath},
		{"line zero", ref, "main.go", 0, DiffSideRight, "text", ErrInvalidDiffLine},
		{"line negative", ref, "main.go", -1, DiffSideRight, "text", ErrInvalidDiffLine},
		{"side zero", ref, "main.go", 1, 0, "text", ErrInvalidDiffSide},
		{"side outside", ref, "main.go", 1, 3, "text", ErrInvalidDiffSide},
		{"blank body", ref, "main.go", 1, DiffSideRight, " \t", ErrEmptyComment},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewLineComment(tt.ref, head, tt.path, tt.line, tt.side, tt.body); !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestNewLineCommentRefusesAZeroHead(t *testing.T) {
	ref := reviewPullRequest(t)
	if _, err := NewLineComment(ref, CommitSHA{}, "main.go", 1, DiffSideRight, "text"); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Fatalf("zero head: error = %v, want ErrInvalidCommitSHA", err)
	}
}

func TestNewLineCommentKeepsItsAnchorOnBothSides(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	for _, side := range []DiffSide{DiffSideLeft, DiffSideRight} {
		comment, err := NewLineComment(ref, head, "internal/app/main.go", 12, side, "nit")
		if err != nil {
			t.Fatalf("side %s: %v", side, err)
		}
		if comment.Ref() != ref || comment.Head() != head || comment.Path() != "internal/app/main.go" || comment.Line() != 12 || comment.Side() != side || comment.Body() != "nit" {
			t.Errorf("side %s: comment = %+v, want the anchor it was built with", side, comment)
		}
	}
}

func TestNewMergeRequestOffersOnlyTheMergeCommit(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	for _, method := range []MergeMethod{MergeMethodSquash, MergeMethodRebase, 0, 9} {
		if _, refusal := NewPullRequestMerge(ref, method, head); !errors.Is(refusal, ErrMergeMethodRefused) {
			t.Errorf("method %s: error = %v, want ErrMergeMethodRefused", method, refusal)
		}
	}
	merge, err := NewPullRequestMerge(ref, MergeMethodMerge, head)
	if err != nil {
		t.Fatalf("merge commit: %v", err)
	}
	if merge.Ref() != ref || merge.Method() != MergeMethodMerge || merge.Head() != head {
		t.Errorf("merge = %+v, want its reference, method and head", merge)
	}
}

func TestNewMergeRequestRefusesAZeroHeadAndAZeroPullRequest(t *testing.T) {
	ref := reviewPullRequest(t)
	if _, err := NewPullRequestMerge(ref, MergeMethodMerge, CommitSHA{}); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Errorf("zero head: error = %v, want ErrInvalidCommitSHA", err)
	}
	if _, err := NewPullRequestMerge(PullRequestRef{}, MergeMethodMerge, CommitSHA{}); !errors.Is(err, ErrInvalidRef) {
		t.Errorf("zero pull request: error = %v, want ErrInvalidRef", err)
	}
}

func TestZeroReviewValuesFailValidate(t *testing.T) {
	if err := (ReviewSubmission{}).Validate(); !errors.Is(err, ErrInvalidRef) {
		t.Errorf("zero ReviewSubmission: Validate error = %v, want ErrInvalidRef", err)
	}
	if err := (LineComment{}).Validate(); !errors.Is(err, ErrInvalidRef) {
		t.Errorf("zero LineComment: Validate error = %v, want ErrInvalidRef", err)
	}
	if err := (PullRequestMerge{}).Validate(); !errors.Is(err, ErrInvalidRef) {
		t.Errorf("zero PullRequestMerge: Validate error = %v, want ErrInvalidRef", err)
	}
}

func TestZeroHeadFailsValidateOnAPullRequestRef(t *testing.T) {
	ref := reviewPullRequest(t)
	review := ReviewSubmission{ref: ref, verdict: ReviewVerdictApprove}
	if err := review.Validate(); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Errorf("review with zero head: Validate error = %v, want ErrInvalidCommitSHA", err)
	}
	comment := LineComment{ref: ref, path: "main.go", line: 1, side: DiffSideRight, body: "nit"}
	if err := comment.Validate(); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Errorf("comment with zero head: Validate error = %v, want ErrInvalidCommitSHA", err)
	}
}

func TestValidateAcceptsWhatItsConstructorsBuild(t *testing.T) {
	ref := reviewPullRequest(t)
	head := reviewHead(t)
	review, err := NewReviewSubmission(ref, head, ReviewVerdictApprove, "")
	if err != nil {
		t.Fatal(err)
	}
	comment, err := NewLineComment(ref, head, "main.go", 1, DiffSideRight, "nit")
	if err != nil {
		t.Fatal(err)
	}
	merge, err := NewPullRequestMerge(ref, MergeMethodMerge, head)
	if err != nil {
		t.Fatal(err)
	}
	for name, validate := range map[string]func() error{
		"review":  review.Validate,
		"comment": comment.Validate,
		"merge":   merge.Validate,
	} {
		if err := validate(); err != nil {
			t.Errorf("%s built by its constructor: Validate error = %v, want nil", name, err)
		}
	}
}
