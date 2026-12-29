package forgetest

import (
	"context"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/forge"
)

type pullLister struct {
	fakeForge
}

func (f pullLister) PullRequests(context.Context, forge.RepoRef, forge.PullRequestQuery, forge.PageRequest) (forge.Page[forge.PullRequestSummary], error) {
	return forge.Page[forge.PullRequestSummary]{}, f.refusal()
}

func TestCheckRefusesForeignHostChecksPullRequests(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, pullLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads+1 {
		t.Fatalf("forge serving a foreign host reported %d failures, want every read and PullRequests: %q", len(rec.failures), rec.failures)
	}
	if !strings.Contains(rec.failures[forgeReads], "PullRequests") {
		t.Fatalf("last failure %q does not name PullRequests", rec.failures[forgeReads])
	}
	CheckRefusesForeignHost(t, pullLister{fakeForge: fakeForge{refuses: true}}, foreignRepo(t))
}

type unvalidatedPullLister struct{}

func (unvalidatedPullLister) PullRequests(context.Context, forge.RepoRef, forge.PullRequestQuery, forge.PageRequest) (forge.Page[forge.PullRequestSummary], error) {
	return forge.Page[forge.PullRequestSummary]{}, nil
}

type validatingPullLister struct{}

func (validatingPullLister) PullRequests(_ context.Context, _ forge.RepoRef, query forge.PullRequestQuery, page forge.PageRequest) (forge.Page[forge.PullRequestSummary], error) {
	if err := query.Validate(); err != nil {
		return forge.Page[forge.PullRequestSummary]{}, err
	}
	if err := page.Validate(); err != nil {
		return forge.Page[forge.PullRequestSummary]{}, err
	}
	return forge.Page[forge.PullRequestSummary]{}, nil
}

func TestCheckPullRequestListerRefusesInvalidInputFailsAForgeThatAcceptsIt(t *testing.T) {
	rec := &recorder{}
	checkPullRequestListerRefusesInvalidInput(rec, unvalidatedPullLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 3 {
		t.Fatalf("lister accepting every input reported %d failures, want 3: %q", len(rec.failures), rec.failures)
	}
	CheckPullRequestListerRefusesInvalidInput(t, validatingPullLister{}, foreignRepo(t))
}
