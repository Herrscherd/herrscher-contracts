package contracts

import (
	"fmt"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
)

const maxBranchNameBytes = 255

// MaxJobLogBytes is the largest log tail [Forge.JobLog] returns, in bytes.
const MaxJobLogBytes = 1 << 20

// PullRequestRef names one pull request of a repository by its number.
type PullRequestRef struct {
	repo   ForgeRepoRef
	number int
}

// NewPullRequestRef names pull request number of repo.
func NewPullRequestRef(repo ForgeRepoRef, number int) (PullRequestRef, error) {
	if err := checkRepoNumber(repo, int64(number)); err != nil {
		return PullRequestRef{}, err
	}
	return PullRequestRef{repo: repo, number: number}, nil
}

// Repo is the repository the pull request belongs to.
func (r PullRequestRef) Repo() ForgeRepoRef { return r.repo }

// Number is the forge's number of the pull request.
func (r PullRequestRef) Number() int { return r.number }

// IssueRef names one issue of a repository by its number.
type IssueRef struct {
	repo   ForgeRepoRef
	number int
}

// NewIssueRef names issue number of repo.
func NewIssueRef(repo ForgeRepoRef, number int) (IssueRef, error) {
	if err := checkRepoNumber(repo, int64(number)); err != nil {
		return IssueRef{}, err
	}
	return IssueRef{repo: repo, number: number}, nil
}

// Repo is the repository the issue belongs to.
func (r IssueRef) Repo() ForgeRepoRef { return r.repo }

// Number is the forge's number of the issue.
func (r IssueRef) Number() int { return r.number }

// JobRef names one CI job of a repository by the forge's own identifier.
type JobRef struct {
	repo ForgeRepoRef
	id   int64
}

// NewJobRef names the CI job id of repo.
func NewJobRef(repo ForgeRepoRef, jobID int64) (JobRef, error) {
	if err := checkRepoNumber(repo, jobID); err != nil {
		return JobRef{}, err
	}
	return JobRef{repo: repo, id: jobID}, nil
}

// Repo is the repository the job belongs to.
func (j JobRef) Repo() ForgeRepoRef { return j.repo }

// ID is the forge's identifier of the job.
func (j JobRef) ID() int64 { return j.id }

// ThreadRef names one review thread of a pull request by the forge's identifier.
type ThreadRef struct {
	pullRequest PullRequestRef
	id          string
}

// NewThreadRef names the review thread id of pullRequest.
func NewThreadRef(pullRequest PullRequestRef, threadID string) (ThreadRef, error) {
	if pullRequest == (PullRequestRef{}) || threadID == "" {
		return ThreadRef{}, ErrInvalidRef
	}
	return ThreadRef{pullRequest: pullRequest, id: threadID}, nil
}

// PullRequest is the pull request the thread belongs to.
func (t ThreadRef) PullRequest() PullRequestRef { return t.pullRequest }

// ID is the forge's identifier of the thread.
func (t ThreadRef) ID() string { return t.id }

// ValidateLogLimit checks the size a caller asks [Forge.JobLog] for.
func ValidateLogLimit(maxBytes int) error {
	if maxBytes < 1 || maxBytes > MaxJobLogBytes {
		return fmt.Errorf("%d: %w", maxBytes, ErrInvalidLogLimit)
	}
	return nil
}

// BranchName is the name of a git branch, such as the one a repository builds from by default.
type BranchName struct {
	name string
}

// ParseBranchName checks text against the rules of git check-ref-format --branch, plus two rules of this package: text is not "@" alone, and it is at most 255 bytes long.
func ParseBranchName(text string) (BranchName, error) {
	if !validBranchName(text) {
		return BranchName{}, ErrInvalidBranchName
	}
	return BranchName{name: text}, nil
}

// String is the branch name, empty for the zero value.
func (b BranchName) String() string { return b.name }

// IsZero reports whether b names no branch, the state of a forge that gives none.
func (b BranchName) IsZero() bool { return b.name == "" }

func validBranchName(text string) bool {
	if text == "" || len(text) > maxBranchNameBytes || text == "@" || text == "HEAD" || strings.HasPrefix(text, "-") || strings.HasSuffix(text, ".") {
		return false
	}
	if strings.Contains(text, "..") || strings.Contains(text, "@{") || !ascii.All(text, isBranchNameByte) {
		return false
	}
	for _, component := range strings.Split(text, "/") {
		if !validBranchComponent(component) {
			return false
		}
	}
	return true
}

func validBranchComponent(component string) bool {
	return component != "" && component[0] != '.' && !strings.HasSuffix(component, ".lock")
}

func isBranchNameByte(character byte) bool {
	return character >= 0x20 && character != 0x7f && strings.IndexByte(" ~^:?*[\\", character) < 0
}

func checkRepoNumber(repo ForgeRepoRef, number int64) error {
	if repo == (ForgeRepoRef{}) || number <= 0 {
		return ErrInvalidRef
	}
	return nil
}
