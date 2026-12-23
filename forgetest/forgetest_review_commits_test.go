package forgetest

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type commitLister struct {
	fakeForge
}

func (f commitLister) PullRequestCommits(context.Context, contracts.PullRequestRef, contracts.PageRequest) (contracts.Page[contracts.PullRequestCommit], error) {
	return contracts.Page[contracts.PullRequestCommit]{}, f.refusal()
}

type commitAndReviewerLister struct {
	fakeForge
}

func (f commitAndReviewerLister) PullRequestCommits(context.Context, contracts.PullRequestRef, contracts.PageRequest) (contracts.Page[contracts.PullRequestCommit], error) {
	return contracts.Page[contracts.PullRequestCommit]{}, f.refusal()
}

func (f commitAndReviewerLister) PullRequestReviewers(context.Context, contracts.PullRequestRef) ([]contracts.PullRequestReviewer, error) {
	return nil, f.refusal()
}

type reviewerLister struct {
	fakeForge

	accounts []string
}

func (f reviewerLister) PullRequestReviewers(context.Context, contracts.PullRequestRef) ([]contracts.PullRequestReviewer, error) {
	if err := f.refusal(); err != nil {
		return nil, err
	}
	reviewers := make([]contracts.PullRequestReviewer, 0, len(f.accounts))
	for _, account := range f.accounts {
		reviewer, err := contracts.NewPullRequestReviewer(account, contracts.ReviewerStanding{State: contracts.ReviewerPending})
		if err != nil {
			return nil, err
		}
		reviewers = append(reviewers, reviewer)
	}
	return reviewers, nil
}

func TestCheckRefusesForeignHostChecksPullRequestCommitsAndReviewers(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, commitAndReviewerLister{}, foreignRepo(t), callTimeout)
	for _, name := range []string{"PullRequestCommits", "PullRequestReviewers"} {
		if !containsFailure(rec.failures, name) {
			t.Errorf("foreign host check did not report %s: %q", name, rec.failures)
		}
	}
}

func TestCheckRefusesForeignHostAcceptsCommitAndReviewerRefusals(t *testing.T) {
	CheckRefusesForeignHost(t, commitLister{fakeForge: fakeForge{refuses: true}}, foreignRepo(t))
	CheckRefusesForeignHost(t, reviewerLister{fakeForge: fakeForge{refuses: true}}, foreignRepo(t))
}

type unvalidatedCommitLister struct{}

func (unvalidatedCommitLister) PullRequestCommits(context.Context, contracts.PullRequestRef, contracts.PageRequest) (contracts.Page[contracts.PullRequestCommit], error) {
	return contracts.Page[contracts.PullRequestCommit]{}, nil
}

type validatingCommitLister struct{}

func (validatingCommitLister) PullRequestCommits(_ context.Context, _ contracts.PullRequestRef, page contracts.PageRequest) (contracts.Page[contracts.PullRequestCommit], error) {
	if err := page.Validate(); err != nil {
		return contracts.Page[contracts.PullRequestCommit]{}, err
	}
	return contracts.Page[contracts.PullRequestCommit]{}, nil
}

func TestCheckPullRequestCommitListerRefusesInvalidInputFailsAForgeThatAcceptsIt(t *testing.T) {
	ref := reviewedPullRef(t)
	rec := &recorder{}
	checkPullRequestCommitListerRefusesInvalidInput(rec, unvalidatedCommitLister{}, ref, callTimeout)
	if len(rec.failures) != 2 {
		t.Fatalf("commit lister accepting every limit reported %d failures, want 2: %q", len(rec.failures), rec.failures)
	}
	CheckPullRequestCommitListerRefusesInvalidInput(t, validatingCommitLister{}, ref)
}

func TestCheckPullRequestReviewersSortedOnceAcceptsSortedUniqueAccounts(t *testing.T) {
	CheckPullRequestReviewersSortedOnce(t, reviewerLister{accounts: []string{"alice", "bob", "dependabot[bot]"}}, reviewedPullRef(t))
	CheckPullRequestReviewersSortedOnce(t, reviewerLister{}, reviewedPullRef(t))
}

func TestCheckPullRequestReviewersSortedOnceCatchesUnsortedOrDuplicateAccounts(t *testing.T) {
	for name, accounts := range map[string][]string{
		"unsorted":  {"bob", "alice"},
		"duplicate": {"alice", "alice"},
	} {
		rec := &recorder{}
		checkPullRequestReviewersSortedOnce(rec, reviewerLister{accounts: accounts}, reviewedPullRef(t), callTimeout)
		if len(rec.failures) == 0 {
			t.Errorf("%s accounts %q passed, want a failure", name, accounts)
		}
	}
}

func TestCheckPullRequestReviewersSortedOnceReportsARefusedListing(t *testing.T) {
	rec := &recorder{}
	checkPullRequestReviewersSortedOnce(rec, reviewerLister{fakeForge: fakeForge{refuses: true}}, reviewedPullRef(t), callTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("refused listing reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
}

func reviewedPullRef(t *testing.T) contracts.PullRequestRef {
	t.Helper()
	repo, err := contracts.ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef() error = %v", err)
	}
	ref, err := contracts.NewPullRequestRef(repo, 1)
	if err != nil {
		t.Fatalf("NewPullRequestRef() error = %v", err)
	}
	return ref
}
