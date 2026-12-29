package forgetest

import (
	"context"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/forge"
)

type listingForge struct {
	fakeForge
}

func (f listingForge) IssuesSince(context.Context, forge.RepoRef, forge.IssueQuery, forge.PageRequest, forge.Revision) (forge.IssueListing, error) {
	return forge.IssueListing{}, f.refusal()
}

func TestCheckRefusesForeignHostAlsoChecksTheConditionalListingOfAForgeThatHasIt(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, listingForge{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads+1 {
		t.Fatalf("forgetful listing forge reported %d failures, want every read and IssuesSince: %q", len(rec.failures), rec.failures)
	}
	if !strings.Contains(rec.failures[forgeReads], "IssuesSince") {
		t.Fatalf("last failure %q does not name IssuesSince", rec.failures[forgeReads])
	}
	CheckRefusesForeignHost(t, listingForge{fakeForge: fakeForge{refuses: true}}, foreignRepo(t))
}

type bindingLister struct {
	ignoresBinding bool
}

func (f bindingLister) IssuesSince(_ context.Context, repo forge.RepoRef, query forge.IssueQuery, page forge.PageRequest, since forge.Revision) (forge.IssueListing, error) {
	if err := query.Validate(); err != nil {
		return forge.IssueListing{}, err
	}
	if err := page.Validate(); err != nil {
		return forge.IssueListing{}, err
	}
	if since != "" && (f.ignoresBinding || validSince(since, repo, query, page)) {
		return forge.IssueListing{}, forge.ErrNotModified
	}
	return forge.IssueListing{Revision: forge.IssueListingRevision(repo, query, page, "etag")}, nil
}

func validSince(since forge.Revision, repo forge.RepoRef, query forge.IssueQuery, page forge.PageRequest) bool {
	_, ok := forge.IssueListingETag(since, repo, query, page)
	return ok
}

type unvalidatedLister struct{}

func (unvalidatedLister) IssuesSince(context.Context, forge.RepoRef, forge.IssueQuery, forge.PageRequest, forge.Revision) (forge.IssueListing, error) {
	return forge.IssueListing{}, nil
}

func TestCheckConditionalIssuesBindsRevisionsPassesAForgeThatBindsThem(t *testing.T) {
	CheckConditionalIssuesBindsRevisions(t, bindingLister{}, foreignRepo(t))
}

func TestCheckConditionalIssuesBindsRevisionsCatchesAForgeThatIgnoresTheBinding(t *testing.T) {
	rec := &recorder{}
	checkConditionalIssuesBindsRevisions(rec, bindingLister{ignoresBinding: true}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 2 {
		t.Fatalf("binding-blind forge reported %d failures, want the other query and the other page: %q", len(rec.failures), rec.failures)
	}
}

func TestCheckConditionalIssuesRefusesInvalidInputPassesAValidatingForge(t *testing.T) {
	CheckConditionalIssuesRefusesInvalidInput(t, bindingLister{}, foreignRepo(t))
}

func TestCheckConditionalIssuesRefusesInvalidInputCatchesAForgeThatAcceptsIt(t *testing.T) {
	rec := &recorder{}
	checkConditionalIssuesRefusesInvalidInput(rec, unvalidatedLister{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 4 {
		t.Fatalf("unvalidated forge reported %d failures, want each of the four invalid calls: %q", len(rec.failures), rec.failures)
	}
}
