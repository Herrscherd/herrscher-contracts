package forgetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-contracts/forge"
)

const outsideClosedSet = 99

// CheckConditionalIssuesRefusesInvalidInput calls IssuesSince of lister on repo with a query outside its closed sets and with a page limit outside its range, and fails the test unless the first returns an error matching [forge.ErrInvalidIssueQuery] and the second one matching [forge.ErrInvalidPageLimit].
func CheckConditionalIssuesRefusesInvalidInput(tb testing.TB, lister forge.ConditionalIssues, repo forge.RepoRef) {
	tb.Helper()
	checkConditionalIssuesRefusesInvalidInput(tb, lister, repo, callTimeout)
}

func checkConditionalIssuesRefusesInvalidInput(report reporter, lister forge.ConditionalIssues, repo forge.RepoRef, timeout time.Duration) {
	report.Helper()
	calls := []struct {
		name  string
		query forge.IssueQuery
		page  forge.PageRequest
		want  error
	}{
		{"state outside its set", forge.IssueQuery{State: forge.IssueState(outsideClosedSet)}, forge.PageRequest{}, forge.ErrInvalidIssueQuery},
		{"sort outside its set", forge.IssueQuery{Sort: forge.IssueSort(outsideClosedSet)}, forge.PageRequest{}, forge.ErrInvalidIssueQuery},
		{"direction outside its set", forge.IssueQuery{Direction: forge.SortDirection(outsideClosedSet)}, forge.PageRequest{}, forge.ErrInvalidIssueQuery},
		{"limit above the range", forge.IssueQuery{}, forge.PageRequest{Limit: forge.MaxPageLimit + 1}, forge.ErrInvalidPageLimit},
	}
	for i := range calls {
		call := &calls[i]
		_, err := withDeadline(context.Background(), timeout, func(ctx context.Context) (forge.IssueListing, error) {
			return lister.IssuesSince(ctx, repo, call.query, call.page, "")
		})
		if !errors.Is(err, call.want) {
			report.Errorf("IssuesSince with %s: error = %v, want %v", call.name, err, call.want)
		}
	}
}

// CheckConditionalIssuesBindsRevisions reads the first page of one query of lister on repo, then passes its revision back as since on a different query and on a different page of the same query.
func CheckConditionalIssuesBindsRevisions(tb testing.TB, lister forge.ConditionalIssues, repo forge.RepoRef) {
	tb.Helper()
	checkConditionalIssuesBindsRevisions(tb, lister, repo, callTimeout)
}

func checkConditionalIssuesBindsRevisions(report reporter, lister forge.ConditionalIssues, repo forge.RepoRef, timeout time.Duration) {
	report.Helper()
	first := forge.IssueQuery{Labels: []string{"herrscher"}}
	firstPage := forge.PageRequest{}
	listing, err := readIssueListing(lister, repo, first, firstPage, "", timeout)
	if err != nil {
		report.Errorf("IssuesSince without a revision: error = %v, want a listing", err)
		return
	}
	if listing.Revision == "" {
		report.Errorf("IssuesSince without a revision returned an empty Revision, want one to bind")
		return
	}
	reads := []struct {
		name  string
		query forge.IssueQuery
		page  forge.PageRequest
	}{
		{"another query", forge.IssueQuery{Labels: []string{"other"}}, firstPage},
		{"another page", first, forge.PageRequest{Limit: 1}},
	}
	for i := range reads {
		read := &reads[i]
		_, err := readIssueListing(lister, repo, read.query, read.page, listing.Revision, timeout)
		if errors.Is(err, forge.ErrNotModified) {
			report.Errorf("IssuesSince with the revision of another read (%s): error = %v, want the listing read in full", read.name, err)
		}
	}
}

func readIssueListing(lister forge.ConditionalIssues, repo forge.RepoRef, query forge.IssueQuery, page forge.PageRequest, since forge.Revision, timeout time.Duration) (forge.IssueListing, error) {
	return withDeadline(context.Background(), timeout, func(ctx context.Context) (forge.IssueListing, error) {
		return lister.IssuesSince(ctx, repo, query, page, since)
	})
}
