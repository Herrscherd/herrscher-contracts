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

func (f pullLister) OpenPullRequests(context.Context, contracts.ForgeRepoRef, contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	return contracts.Page[contracts.PullRequestSummary]{}, f.refusal()
}

func TestCheckRefusesForeignHostChecksOpenPullRequests(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, pullLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads+1 {
		t.Fatalf("forge serving a foreign host reported %d failures, want every read and OpenPullRequests: %q", len(rec.failures), rec.failures)
	}
	if !strings.Contains(rec.failures[forgeReads], "OpenPullRequests") {
		t.Fatalf("last failure %q does not name OpenPullRequests", rec.failures[forgeReads])
	}
	CheckRefusesForeignHost(t, pullLister{fakeForge: fakeForge{refuses: true}}, foreignRepo(t))
}

type unvalidatedPullLister struct{}

func (unvalidatedPullLister) OpenPullRequests(context.Context, contracts.ForgeRepoRef, contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	return contracts.Page[contracts.PullRequestSummary]{}, nil
}

type validatingPullLister struct{}

func (validatingPullLister) OpenPullRequests(_ context.Context, _ contracts.ForgeRepoRef, page contracts.PageRequest) (contracts.Page[contracts.PullRequestSummary], error) {
	if err := page.Validate(); err != nil {
		return contracts.Page[contracts.PullRequestSummary]{}, err
	}
	return contracts.Page[contracts.PullRequestSummary]{}, nil
}

func TestCheckPullRequestListerRefusesInvalidInputFailsAForgeThatAcceptsIt(t *testing.T) {
	rec := &recorder{}
	checkPullRequestListerRefusesInvalidInput(rec, unvalidatedPullLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 2 {
		t.Fatalf("lister accepting every limit reported %d failures, want 2: %q", len(rec.failures), rec.failures)
	}
	CheckPullRequestListerRefusesInvalidInput(t, validatingPullLister{}, foreignRepo(t))
}
