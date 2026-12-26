// Package forgetest holds the checks a forge plugin's tests run against its implementation of [contracts.Forge].
package forgetest

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type reporter interface {
	Helper()
	Errorf(format string, args ...any)
}

type foreignRefs struct {
	commit contracts.CommitSHA
	pull   contracts.PullRequestRef
	issue  contracts.IssueRef
	job    contracts.JobRef
	thread contracts.ThreadRef
	branch contracts.BranchName
}

type namedCall struct {
	name string
	run  func(ctx context.Context) error
}

// CheckRefusesForeignHost calls every method of forge that takes a repository, a pull request, a job, a thread or an issue, and the listing of a ConditionalIssues when forge implements it, each with a reference on the foreign host, and fails the test for each call that does not return an error matching [contracts.ErrForgeWrongHost].
func CheckRefusesForeignHost(tb testing.TB, forge contracts.Forge, foreign contracts.ForgeRepoRef) {
	tb.Helper()
	checkRefusesForeignHost(tb, forge, foreign, callTimeout)
}

func checkRefusesForeignHost(report reporter, forge contracts.Forge, foreign contracts.ForgeRepoRef, timeout time.Duration) {
	report.Helper()
	refs, err := newForeignRefs(foreign)
	if err != nil {
		report.Errorf("forgetest: foreign repository %v: %v", foreign, err)
		return
	}
	for _, call := range foreignCalls(forge, foreign, refs) {
		callErr := runWithDeadline(call, timeout)
		if !errors.Is(callErr, contracts.ErrForgeWrongHost) {
			report.Errorf("%s with a repository on another host: error = %v, want ErrForgeWrongHost", call.name, callErr)
		}
	}
}

func runWithDeadline(call namedCall, timeout time.Duration) error {
	_, err := withDeadline(context.Background(), timeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, call.run(ctx)
	})
	return err
}

type outcome[Value any] struct {
	value Value
	err   error
}

func withDeadline[Value any](parent context.Context, timeout time.Duration, run func(ctx context.Context) (Value, error)) (Value, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	result := make(chan outcome[Value], 1)
	go func() {
		value, err := run(ctx)
		result <- outcome[Value]{value: value, err: err}
	}()
	select {
	case done := <-result:
		return done.value, done.err
	case <-ctx.Done():
		var none Value
		return none, fmt.Errorf("no answer within %v: %w", timeout, ctx.Err())
	}
}

// CheckListsRepositories lists the repositories of forge one at a time, and fails the test unless the listing refuses a limit below 0 or above [contracts.MaxPageLimit] with [contracts.ErrInvalidPageLimit], returns the error of a valid page as a failure, ends with an empty Next, and holds only repositories on host, the forge host the plugin serves.
func CheckListsRepositories(tb testing.TB, forge contracts.Forge, host contracts.ForgeHost) {
	tb.Helper()
	checkListsRepositories(tb, forge, host, callTimeout, listingTimeout)
}

const (
	maxPages       = 100
	listingTimeout = 2 * time.Minute
)

var (
	errWalkBudget  = errors.New("did not finish within the walk budget")
	errWalkEndless = errors.New("did not end within the page budget")
)

type pageLister[Item any] func(ctx context.Context, cursor contracts.PageCursor) (contracts.Page[Item], error)

func walkPages[Item any](ctx context.Context, pageTimeout time.Duration, list pageLister[Item], visit func([]Item)) error {
	var cursor contracts.PageCursor
	for range maxPages {
		position := cursor
		page, err := withDeadline(ctx, pageTimeout, func(callCtx context.Context) (contracts.Page[Item], error) {
			return list(callCtx, position)
		})
		if ctx.Err() != nil {
			return errWalkBudget
		}
		if err != nil {
			return err
		}
		visit(page.Items)
		if page.Next == "" {
			return nil
		}
		cursor = page.Next
	}
	return errWalkEndless
}

type listingCheck struct {
	report      reporter
	forge       contracts.Forge
	host        contracts.ForgeHost
	pageTimeout time.Duration
	budget      time.Duration
}

func checkListsRepositories(report reporter, forge contracts.Forge, host contracts.ForgeHost, pageTimeout, budget time.Duration) {
	report.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	check := listingCheck{report: report, forge: forge, host: host, pageTimeout: pageTimeout, budget: budget}
	if check.refusesLimits(ctx) {
		check.walk(ctx)
	}
}

func (c listingCheck) refusesLimits(ctx context.Context) bool {
	for _, limit := range []int{-1, contracts.MaxPageLimit + 1} {
		_, err := listRepositoryPage(ctx, c.forge, contracts.PageRequest{Limit: limit}, c.pageTimeout)
		if ctx.Err() != nil {
			c.reportOverBudget()
			return false
		}
		if !errors.Is(err, contracts.ErrInvalidPageLimit) {
			c.report.Errorf("Repositories with limit %d: error = %v, want ErrInvalidPageLimit", limit, err)
		}
	}
	return true
}

func (c listingCheck) walk(ctx context.Context) {
	err := walkPages(ctx, c.pageTimeout, c.listPage, c.checkHosts)
	switch {
	case errors.Is(err, errWalkBudget):
		c.reportOverBudget()
	case errors.Is(err, errWalkEndless):
		c.report.Errorf("Repositories: the listing did not end within %d pages", maxPages)
	case err != nil:
		c.report.Errorf("Repositories: error = %v, want a page", err)
	}
}

func (c listingCheck) listPage(ctx context.Context, cursor contracts.PageCursor) (contracts.Page[contracts.ForgeRepo], error) {
	return c.forge.Repositories(ctx, contracts.PageRequest{Cursor: cursor, Limit: 1})
}

func (c listingCheck) checkHosts(repos []contracts.ForgeRepo) {
	for _, repo := range repos {
		if repo.Repo().Host() != c.host {
			c.report.Errorf("Repositories listed %q, want only repositories on %v", repo.Repo(), c.host)
		}
	}
}

func (c listingCheck) reportOverBudget() {
	c.report.Errorf("Repositories did not finish within %v", c.budget)
}

func listRepositoryPage(ctx context.Context, forge contracts.Forge, page contracts.PageRequest, timeout time.Duration) (contracts.Page[contracts.ForgeRepo], error) {
	return withDeadline(ctx, timeout, func(callCtx context.Context) (contracts.Page[contracts.ForgeRepo], error) {
		return forge.Repositories(callCtx, page)
	})
}

func newForeignRefs(foreign contracts.ForgeRepoRef) (foreignRefs, error) {
	commit, err := contracts.ParseCommitSHA(foreignCommit)
	if err != nil {
		return foreignRefs{}, err
	}
	pull, err := contracts.NewPullRequestRef(foreign, 1)
	if err != nil {
		return foreignRefs{}, err
	}
	issue, err := contracts.NewIssueRef(foreign, 1)
	if err != nil {
		return foreignRefs{}, err
	}
	job, err := contracts.NewJobRef(foreign, 1)
	if err != nil {
		return foreignRefs{}, err
	}
	thread, err := contracts.NewThreadRef(pull, "foreign-thread")
	if err != nil {
		return foreignRefs{}, err
	}
	branch, err := contracts.ParseBranchName("main")
	if err != nil {
		return foreignRefs{}, err
	}
	return foreignRefs{commit: commit, pull: pull, issue: issue, job: job, thread: thread, branch: branch}, nil
}

const callTimeout = 10 * time.Second

const foreignCommit = "0000000000000000000000000000000000000000"

func foreignCalls(forge contracts.Forge, foreign contracts.ForgeRepoRef, refs foreignRefs) []namedCall {
	calls := []namedCall{
		{"RepoAccess", func(ctx context.Context) error {
			_, err := forge.RepoAccess(ctx, foreign)
			return err
		}},
		{"OpenPullRequest", func(ctx context.Context) error {
			_, err := forge.OpenPullRequest(ctx, contracts.PullRequestDraft{Repo: foreign, Head: "topic", Base: "main", Title: "t"})
			return err
		}},
		{"PullRequest", func(ctx context.Context) error {
			_, err := forge.PullRequest(ctx, refs.pull, "")
			return err
		}},
		{"Checks", func(ctx context.Context) error {
			_, err := forge.Checks(ctx, foreign, refs.commit, contracts.PageRequest{})
			return err
		}},
		{"JobLog", func(ctx context.Context) error {
			_, err := forge.JobLog(ctx, refs.job, 1)
			return err
		}},
		{"ReviewThreads", func(ctx context.Context) error {
			_, err := forge.ReviewThreads(ctx, refs.pull, contracts.PageRequest{})
			return err
		}},
		{"ReplyToThread", func(ctx context.Context) error {
			return forge.ReplyToThread(ctx, refs.thread, "reply")
		}},
		{"Issue", func(ctx context.Context) error {
			_, err := forge.Issue(ctx, refs.issue)
			return err
		}},
		{"Issues", func(ctx context.Context) error {
			_, err := forge.Issues(ctx, foreign, contracts.IssueQuery{}, contracts.PageRequest{})
			return err
		}},
	}
	if lister, lists := forge.(contracts.ConditionalIssues); lists {
		calls = append(calls, namedCall{"IssuesSince", func(ctx context.Context) error {
			_, err := lister.IssuesSince(ctx, foreign, contracts.IssueQuery{}, contracts.PageRequest{}, "")
			return err
		}})
	}
	if lister, lists := forge.(contracts.PullRequestLister); lists {
		calls = append(calls, namedCall{pullRequestsCall, func(ctx context.Context) error {
			_, err := lister.PullRequests(ctx, foreign, contracts.PullRequestQuery{}, contracts.PageRequest{})
			return err
		}})
	}
	if lister, lists := forge.(contracts.PullRequestCommitLister); lists {
		calls = append(calls, namedCall{"PullRequestCommits", func(ctx context.Context) error {
			_, err := lister.PullRequestCommits(ctx, refs.pull, contracts.PageRequest{})
			return err
		}})
	}
	if lister, lists := forge.(contracts.PullRequestReviewerLister); lists {
		calls = append(calls, namedCall{"PullRequestReviewers", func(ctx context.Context) error {
			_, err := lister.PullRequestReviewers(ctx, refs.pull)
			return err
		}})
	}
	if writer, writes := forge.(contracts.IssueWriter); writes {
		calls = append(calls,
			namedCall{"OpenIssue", func(ctx context.Context) error {
				_, err := writer.OpenIssue(ctx, contracts.IssueDraft{Repo: foreign, Title: "t"})
				return err
			}},
			namedCall{"CommentOnIssue", func(ctx context.Context) error {
				return writer.CommentOnIssue(ctx, refs.issue, "comment")
			}},
		)
	}
	if source, reads := forge.(contracts.RequiredChecksSource); reads {
		calls = append(calls, namedCall{"RequiredChecks", func(ctx context.Context) error {
			_, err := source.RequiredChecks(ctx, foreign, refs.branch)
			return err
		}})
	}
	return calls
}

// CheckIssueWriterRefusesEmptyText calls the writes of writer with an empty title and an empty comment on repo, a repository on the host it serves, and fails the test unless they return [contracts.ErrEmptyIssueTitle] and [contracts.ErrEmptyComment].
func CheckIssueWriterRefusesEmptyText(tb testing.TB, writer contracts.IssueWriter, repo contracts.ForgeRepoRef) {
	tb.Helper()
	checkIssueWriterRefusesEmptyText(tb, writer, repo, callTimeout)
}

func checkIssueWriterRefusesEmptyText(report reporter, writer contracts.IssueWriter, repo contracts.ForgeRepoRef, timeout time.Duration) {
	report.Helper()
	issue, err := contracts.NewIssueRef(repo, 1)
	if err != nil {
		report.Errorf("forgetest: repository %v: %v", repo, err)
		return
	}
	calls := []struct {
		name string
		want error
		run  func(ctx context.Context) error
	}{
		{"OpenIssue", contracts.ErrEmptyIssueTitle, func(ctx context.Context) error {
			_, openErr := writer.OpenIssue(ctx, contracts.IssueDraft{Repo: repo, Title: " "})
			return openErr
		}},
		{"CommentOnIssue", contracts.ErrEmptyComment, func(ctx context.Context) error {
			return writer.CommentOnIssue(ctx, issue, "")
		}},
	}
	for _, call := range calls {
		callErr := runWithDeadline(namedCall{name: call.name, run: call.run}, timeout)
		if !errors.Is(callErr, call.want) {
			report.Errorf("%s with an empty text: error = %v, want %v", call.name, callErr, call.want)
		}
	}
}
