package forgetest

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/forge"
)

const listedHost = "github.example.com"

const forgeReads = 9

type repositoryListing struct {
	fakeForge

	repos    []forge.Repo
	lax      bool
	endless  bool
	blocks   bool
	stall    <-chan struct{}
	pace     time.Duration
	limitErr error
	pageErr  error
}

func (l repositoryListing) Repositories(ctx context.Context, page forge.PageRequest) (forge.Page[forge.Repo], error) {
	if !l.lax {
		if err := page.Validate(); err != nil {
			return forge.Page[forge.Repo]{}, l.refusedLimit(err)
		}
	}
	if l.stall != nil {
		<-l.stall
	}
	if l.blocks {
		<-ctx.Done()
		return forge.Page[forge.Repo]{}, ctx.Err()
	}
	if l.pageErr != nil {
		return forge.Page[forge.Repo]{}, l.pageErr
	}
	time.Sleep(l.pace)
	if l.endless {
		return forge.Page[forge.Repo]{Next: "more"}, nil
	}
	start := 0
	if page.Cursor != "" {
		parsed, err := strconv.Atoi(string(page.Cursor))
		if err != nil {
			return forge.Page[forge.Repo]{}, err
		}
		start = parsed
	}
	size := page.Limit
	if size < 1 {
		size = 2
	}
	end := min(start+size, len(l.repos))
	var next forge.PageCursor
	if end < len(l.repos) {
		next = forge.PageCursor(strconv.Itoa(end))
	}
	return forge.Page[forge.Repo]{Items: l.repos[start:end], Next: next}, nil
}

func (l repositoryListing) refusedLimit(validation error) error {
	if l.limitErr != nil {
		return l.limitErr
	}
	return validation
}

func listedHostRef(t *testing.T) contracts.ForgeHost {
	t.Helper()
	host, err := contracts.ParseForgeHost(listedHost)
	if err != nil {
		t.Fatalf("ParseForgeHost() error = %v", err)
	}
	return host
}

func listedRepo(t *testing.T, repoText string) forge.Repo {
	t.Helper()
	return listedRepoOn(t, listedHost, repoText)
}

func listedRepoOn(t *testing.T, hostText, repoText string) forge.Repo {
	t.Helper()
	host, err := contracts.ParseForgeHost(hostText)
	if err != nil {
		t.Fatalf("ParseForgeHost(%q) error = %v", hostText, err)
	}
	repo, err := forge.ParseRepoRef(repoText)
	if err != nil {
		t.Fatalf("ParseRepoRef(%q) error = %v", repoText, err)
	}
	listed, err := forge.NewRepo(host, forge.RepoFields{Repo: repo, CloneURL: "https://" + repoText})
	if err != nil {
		t.Fatalf("NewRepo(%q) error = %v", repoText, err)
	}
	return listed
}

func TestCheckListsRepositoriesPassesAPagedListing(t *testing.T) {
	rec := &recorder{}
	listing := repositoryListing{repos: []forge.Repo{
		listedRepo(t, listedHost+"/octo/one"),
		listedRepo(t, listedHost+"/octo/two"),
		listedRepo(t, listedHost+"/octo/three"),
	}}
	checkListsRepositories(rec, listing, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 0 {
		t.Fatalf("paged listing reported failures: %q", rec.failures)
	}
}

func TestCheckListsRepositoriesPassesAnEmptyListing(t *testing.T) {
	rec := &recorder{}
	checkListsRepositories(rec, repositoryListing{}, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 0 {
		t.Fatalf("empty listing reported failures: %q", rec.failures)
	}
}

func TestCheckListsRepositoriesCatchesAListingThatIgnoresTheLimit(t *testing.T) {
	rec := &recorder{}
	checkListsRepositories(rec, repositoryListing{lax: true}, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 2 {
		t.Fatalf("listing that ignores the limit reported %d failures, want one per refused limit (2): %q", len(rec.failures), rec.failures)
	}
}

func TestCheckListsRepositoriesRequiresInvalidPageLimitForARefusedLimit(t *testing.T) {
	rec := &recorder{}
	checkListsRepositories(rec, repositoryListing{limitErr: forge.ErrNotFound}, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 2 {
		t.Fatalf("listing that refuses a limit with another error reported %d failures, want one per refused limit (2): %q", len(rec.failures), rec.failures)
	}
}

func TestCheckListsRepositoriesReportsAPageErrorAsAFailure(t *testing.T) {
	rec := &recorder{}
	checkListsRepositories(rec, repositoryListing{pageErr: forge.ErrUnauthorized}, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("listing that fails a valid page reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
	if !strings.Contains(rec.failures[0], forge.ErrUnauthorized.Error()) {
		t.Fatalf("failure %q does not carry the page error %q", rec.failures[0], forge.ErrUnauthorized)
	}
}

func TestCheckListsRepositoriesCatchesAZeroRepository(t *testing.T) {
	rec := &recorder{}
	listing := repositoryListing{repos: []forge.Repo{listedRepo(t, listedHost+"/octo/one"), {}}}
	checkListsRepositories(rec, listing, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("listing with a zero repository reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
}

func TestCheckListsRepositoriesCatchesARepositoryOnAnotherHost(t *testing.T) {
	rec := &recorder{}
	listing := repositoryListing{repos: []forge.Repo{
		listedRepo(t, listedHost+"/octo/one"),
		listedRepoOn(t, "gitlab.example.com", "gitlab.example.com/octo/two"),
	}}
	checkListsRepositories(rec, listing, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("listing with a repository on another host reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
}

func TestCheckListsRepositoriesCatchesAListingThatNeverEnds(t *testing.T) {
	rec := &recorder{}
	checkListsRepositories(rec, repositoryListing{endless: true}, listedHostRef(t), callTimeout, listingTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("endless listing reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
	want := fmt.Sprintf("did not end within %d pages", maxPages)
	if !strings.Contains(rec.failures[0], want) {
		t.Fatalf("failure %q does not name the page budget %q", rec.failures[0], want)
	}
}

func TestCheckListsRepositoriesReportsAPageThatRespectsItsContextPastItsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &recorder{}
		checkListsRepositories(rec, repositoryListing{blocks: true}, listedHostRef(t), 20*time.Millisecond, time.Minute)
		if len(rec.failures) != 1 {
			t.Fatalf("listing that ignores its page deadline reported %d failures, want 1: %q", len(rec.failures), rec.failures)
		}
		if !strings.Contains(rec.failures[0], "within 20ms") {
			t.Fatalf("failure %q does not name the page deadline of 20ms", rec.failures[0])
		}
	})
}

func TestCheckListsRepositoriesReportsAWalkPastItsBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &recorder{}
		checkListsRepositories(rec, repositoryListing{blocks: true}, listedHostRef(t), time.Hour, 50*time.Millisecond)
		if len(rec.failures) != 1 {
			t.Fatalf("walk past its budget reported %d failures, want 1: %q", len(rec.failures), rec.failures)
		}
		if !strings.Contains(rec.failures[0], "did not finish within 50ms") {
			t.Fatalf("failure %q does not name the budget of 50ms", rec.failures[0])
		}
	})
}

type recordingTB struct {
	*testing.T

	failures []string
}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
}

func TestExportedListingCheckFailsAPageThatRespectsItsContextAtTenSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := &recordingTB{T: t}
		start := time.Now()
		CheckListsRepositories(tb, repositoryListing{blocks: true}, listedHostRef(t))
		if elapsed := time.Since(start); elapsed != 10*time.Second {
			t.Fatalf("blocking page failed after %v, want exactly the 10s page deadline", elapsed)
		}
		if len(tb.failures) != 1 {
			t.Fatalf("blocking page reported %d failures, want 1: %q", len(tb.failures), tb.failures)
		}
	})
}

func TestExportedListingCheckFailsAWalkPastTwoMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tb := &recordingTB{T: t}
		start := time.Now()
		listing := repositoryListing{endless: true, pace: 9500 * time.Millisecond}
		CheckListsRepositories(tb, listing, listedHostRef(t))
		if elapsed := time.Since(start); elapsed != 2*time.Minute {
			t.Fatalf("walk failed after %v, want exactly the two-minute budget", elapsed)
		}
		if len(tb.failures) != 1 || !strings.Contains(tb.failures[0], "did not finish within 2m0s") {
			t.Fatalf("walk past its budget reported %q, want one failure naming the 2m0s budget", tb.failures)
		}
		time.Sleep(listing.pace)
	})
}

func TestCheckListsRepositoriesReportsAPageThatIgnoresItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stall := make(chan struct{})
		defer close(stall)
		rec := &recorder{}
		checkListsRepositories(rec, repositoryListing{stall: stall}, listedHostRef(t), 20*time.Millisecond, time.Minute)
		if len(rec.failures) != 1 {
			t.Fatalf("page that ignores its context reported %d failures, want 1: %q", len(rec.failures), rec.failures)
		}
		if !strings.Contains(rec.failures[0], "within 20ms") {
			t.Fatalf("failure %q does not name the page deadline of 20ms", rec.failures[0])
		}
	})
}

type fakeForge struct {
	refuses bool
	stall   <-chan struct{}
}

func (f fakeForge) refusal() error {
	if f.stall != nil {
		<-f.stall
	}
	if f.refuses {
		return forge.ErrWrongHost
	}
	return nil
}

func (fakeForge) Manifest() contracts.Manifest { return contracts.Manifest{} }

func (fakeForge) Connection(context.Context) (forge.Connection, error) {
	return forge.Connection{}, nil
}

func (f fakeForge) RepoAccess(context.Context, forge.RepoRef) (forge.RepoPermission, error) {
	return forge.PermissionNone, f.refusal()
}

func (fakeForge) Repositories(context.Context, forge.PageRequest) (forge.Page[forge.Repo], error) {
	return forge.Page[forge.Repo]{}, nil
}

func (f fakeForge) OpenPullRequest(context.Context, forge.PullRequestDraft) (forge.PullRequest, error) {
	return forge.PullRequest{}, f.refusal()
}

func (f fakeForge) PullRequest(context.Context, forge.PullRequestRef, forge.Revision) (forge.PullRequest, error) {
	return forge.PullRequest{}, f.refusal()
}

func (f fakeForge) Checks(context.Context, forge.RepoRef, forge.CommitSHA, forge.PageRequest) (forge.Page[forge.Check], error) {
	return forge.Page[forge.Check]{}, f.refusal()
}

func (f fakeForge) JobLog(context.Context, forge.JobRef, int) ([]byte, error) {
	return nil, f.refusal()
}

func (f fakeForge) ReviewThreads(context.Context, forge.PullRequestRef, forge.PageRequest) (forge.Page[forge.ReviewThread], error) {
	return forge.Page[forge.ReviewThread]{}, f.refusal()
}

func (f fakeForge) ReplyToThread(context.Context, forge.ThreadRef, string) error {
	return f.refusal()
}

func (f fakeForge) Issue(context.Context, forge.IssueRef) (forge.Issue, error) {
	return forge.Issue{}, f.refusal()
}

func (f fakeForge) Issues(context.Context, forge.RepoRef, forge.IssueQuery, forge.PageRequest) (forge.Page[forge.Issue], error) {
	return forge.Page[forge.Issue]{}, f.refusal()
}

type writingForge struct {
	fakeForge

	checksText bool
}

func (f writingForge) OpenIssue(_ context.Context, draft forge.IssueDraft) (forge.Issue, error) {
	if f.checksText && strings.TrimSpace(draft.Title) == "" {
		return forge.Issue{}, forge.ErrEmptyIssueTitle
	}
	return forge.Issue{}, f.refusal()
}

func (f writingForge) CommentOnIssue(_ context.Context, _ forge.IssueRef, body string) error {
	if f.checksText && strings.TrimSpace(body) == "" {
		return forge.ErrEmptyComment
	}
	return f.refusal()
}

func TestCheckIssueWriterRefusesEmptyTextTellsACheckingForgeFromACarelessOne(t *testing.T) {
	repo := foreignRepo(t)
	careless := &recorder{}
	checkIssueWriterRefusesEmptyText(careless, writingForge{}, repo, callTimeout)
	if len(careless.failures) != 2 {
		t.Fatalf("careless writer reported %d failures, want both writes: %q", len(careless.failures), careless.failures)
	}
	CheckIssueWriterRefusesEmptyText(t, writingForge{checksText: true}, repo)
}

func TestCheckRefusesForeignHostAlsoChecksTheIssueWritesOfAForgeThatHasThem(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, writingForge{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads+2 {
		t.Fatalf("forgetful writing forge reported %d failures, want every read and the two writes: %q", len(rec.failures), rec.failures)
	}
	guarded := &recorder{}
	checkRefusesForeignHost(guarded, writingForge{fakeForge: fakeForge{refuses: true}}, foreignRepo(t), callTimeout)
	if len(guarded.failures) != 0 {
		t.Fatalf("guarded writing forge reported failures: %q", guarded.failures)
	}
}

type recorder struct {
	failures []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func foreignRepo(t *testing.T) forge.RepoRef {
	t.Helper()
	repo, err := forge.ParseRepoRef("gitlab.example.com/octo/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef() error = %v", err)
	}
	return repo
}

func TestCheckRefusesForeignHostPassesAForgeThatRefuses(t *testing.T) {
	CheckRefusesForeignHost(t, fakeForge{refuses: true}, foreignRepo(t))
}

func TestCheckRefusesForeignHostCatchesAForgetfulForge(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, fakeForge{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads {
		t.Fatalf("forgetful forge reported %d failures, want one per repository method (%d): %q", len(rec.failures), forgeReads, rec.failures)
	}
}

func TestCheckRefusesForeignHostIsSilentForAGuardedForge(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, fakeForge{refuses: true}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 0 {
		t.Fatalf("guarded forge reported failures: %q", rec.failures)
	}
}

func TestCheckRefusesForeignHostRefusesAZeroForeignRepository(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, fakeForge{refuses: true}, forge.RepoRef{}, callTimeout)
	if len(rec.failures) != 1 {
		t.Fatalf("zero foreign repository reported %d failures, want 1: %q", len(rec.failures), rec.failures)
	}
}

func TestCheckRefusesForeignHostReportsACallThatIgnoresItsDeadline(t *testing.T) {
	stall := make(chan struct{})
	defer close(stall)
	rec := &recorder{}
	start := time.Now()
	checkRefusesForeignHost(rec, fakeForge{refuses: true, stall: stall}, foreignRepo(t), 20*time.Millisecond)
	if len(rec.failures) != forgeReads {
		t.Fatalf("stalled forge reported %d failures, want one per repository method (%d): %q", len(rec.failures), forgeReads, rec.failures)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("check took %v on a forge that ignores its context, want it bounded by the deadline", elapsed)
	}
}

func TestCheckRefusesForeignHostGivesEachCallTenSeconds(t *testing.T) {
	if callTimeout != 10*time.Second {
		t.Fatalf("callTimeout = %v, want the documented ten seconds", callTimeout)
	}
}

func TestCheckRefusesForeignHostLetsALateCallFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stall := make(chan struct{})
		rec := &recorder{}
		checkRefusesForeignHost(rec, fakeForge{refuses: true, stall: stall}, foreignRepo(t), time.Millisecond)
		close(stall)
		synctest.Wait()
		if len(rec.failures) != forgeReads {
			t.Fatalf("late forge reported %d failures, want one per repository method (%d): %q", len(rec.failures), forgeReads, rec.failures)
		}
	})
}

type requiredForge struct {
	fakeForge
}

func (f requiredForge) RequiredChecks(context.Context, forge.RepoRef, forge.BranchName) ([]forge.RequiredCheck, error) {
	return nil, f.refusal()
}

func TestCheckRefusesForeignHostAlsoChecksTheRequiredChecksOfAForgeThatHasThem(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, requiredForge{}, foreignRepo(t), callTimeout)
	if len(rec.failures) != forgeReads+1 {
		t.Fatalf("forgetful forge with required checks reported %d failures, want every read and RequiredChecks: %q", len(rec.failures), rec.failures)
	}
}

func TestCheckRefusesForeignHostAcceptsARequiredChecksMethodThatRefuses(t *testing.T) {
	rec := &recorder{}
	checkRefusesForeignHost(rec, requiredForge{fakeForge{refuses: true}}, foreignRepo(t), callTimeout)
	if len(rec.failures) != 0 {
		t.Fatalf("refusing forge with required checks reported %d failures: %q", len(rec.failures), rec.failures)
	}
}
