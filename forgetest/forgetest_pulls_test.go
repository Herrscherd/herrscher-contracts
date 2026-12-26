package forgetest

import (
	"context"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type pullLister struct {
	fakeForge
}

func (f pullLister) PullRequests(context.Context, contracts.ForgeRepoRef, contracts.PullRequestQuery, contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	return contracts.Page[contracts.PullRequestSummary]{}, f.refusal()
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

func (unvalidatedPullLister) PullRequests(context.Context, contracts.ForgeRepoRef, contracts.PullRequestQuery, contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	return contracts.Page[contracts.PullRequestSummary]{}, nil
}

type validatingPullLister struct{}

func (validatingPullLister) PullRequests(_ context.Context, _ contracts.ForgeRepoRef, query contracts.PullRequestQuery, page contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	if err := query.Validate(); err != nil {
		return contracts.Page[contracts.PullRequestSummary]{}, err
	}
	if err := page.Validate(); err != nil {
		return contracts.Page[contracts.PullRequestSummary]{}, err
	}
	return contracts.Page[contracts.PullRequestSummary]{}, nil
}

func TestCheckPullRequestListerRefusesInvalidInputFailsAForgeThatAcceptsIt(t *testing.T) {
	rec := &recorder{}
	checkPullRequestListerRefusesInvalidInput(rec, unvalidatedPullLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 3 {
		t.Fatalf("lister accepting every input reported %d failures, want 3: %q", len(rec.failures), rec.failures)
	}
	CheckPullRequestListerRefusesInvalidInput(t, validatingPullLister{}, foreignRepo(t))
}
