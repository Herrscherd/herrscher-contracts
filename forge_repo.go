package contracts

import (
	"strings"
	"unicode/utf8"

	"github.com/Herrscherd/herrscher-contracts/internal/ascii"
	"github.com/Herrscherd/herrscher-contracts/internal/netport"
)

const (
	maxRepoRefBytes     = 512
	maxRepoNameBytes    = 100
	minRepoSegments     = 2
	gitSuffix           = ".git"
	maxDescriptionBytes = 1024
)

// ForgeRepoRef names one repository of a forge: its host, its namespace and its name.
type ForgeRepoRef struct {
	host      ForgeHost
	namespace string
	name      string
}

// ParseRepoRef reads a repository from "host/namespace/name", an https URL, an ssh:// URL, or a git@ address in scp form ("git@host:namespace/name").
func ParseRepoRef(text string) (ForgeRepoRef, error) {
	if len(text) > maxRepoRefBytes || strings.ContainsAny(text, "?#") {
		return ForgeRepoRef{}, ErrInvalidRepoRef
	}
	location, found := splitRepoLocation(text)
	if !found {
		return ForgeRepoRef{}, ErrInvalidRepoRef
	}
	host, err := ParseForgeHost(location.host)
	if err != nil {
		return ForgeRepoRef{}, ErrInvalidRepoRef
	}
	path, found := splitRepoPath(location.path)
	if !found {
		return ForgeRepoRef{}, ErrInvalidRepoRef
	}
	return ForgeRepoRef{host: host, namespace: path.namespace, name: path.name}, nil
}

// RequireRepoHost returns an error matching [ErrInvalidForgeHost] when host is the zero value, and one matching [ErrInvalidRepoRef] when repo is.
func RequireRepoHost(host ForgeHost, repo ForgeRepoRef) error {
	if host == (ForgeHost{}) {
		return ErrInvalidForgeHost
	}
	if repo == (ForgeRepoRef{}) {
		return ErrInvalidRepoRef
	}
	if repo.host != host {
		return ErrForgeWrongHost
	}
	return nil
}

// Host is the forge host the repository lives on.
func (r ForgeRepoRef) Host() ForgeHost { return r.host }

// Namespace is the path of groups or the user that holds the repository, such as "octo" or "team/platform" for a nested group.
func (r ForgeRepoRef) Namespace() string { return r.namespace }

// Name is the repository name, without the namespace and without ".git".
func (r ForgeRepoRef) Name() string { return r.name }

// SameRepo reports whether r and o name the same repository.
func (r ForgeRepoRef) SameRepo(o ForgeRepoRef) bool {
	return r.host == o.host && strings.EqualFold(r.namespace, o.namespace) && strings.EqualFold(r.name, o.name)
}

// String renders the reference as "host/namespace/name", the form [ParseRepoRef] reads back.
func (r ForgeRepoRef) String() string {
	if r == (ForgeRepoRef{}) {
		return ""
	}
	return r.host.String() + "/" + r.namespace + "/" + r.name
}

// ForgeRepo is a repository a forge lists for the connected account: its reference, the https URL that clones it, its description, whether it is private, whether it is archived and the branch it builds from by default.
type ForgeRepo struct {
	repo          ForgeRepoRef
	cloneURL      string
	description   string
	private       bool
	archived      bool
	defaultBranch BranchName
}

// ForgeRepoFields is what a forge says about one listed repository, the input [NewForgeRepo] checks.
type ForgeRepoFields struct {
	Repo          ForgeRepoRef
	CloneURL      string
	Description   string
	Private       bool
	Archived      bool
	DefaultBranch BranchName
}

// NewForgeRepo describes the repository fields.Repo as listed on host.
func NewForgeRepo(host ForgeHost, fields ForgeRepoFields) (ForgeRepo, error) {
	if err := RequireRepoHost(host, fields.Repo); err != nil {
		return ForgeRepo{}, err
	}
	if !clonesRepo(fields.Repo, fields.CloneURL) {
		return ForgeRepo{}, ErrInvalidCloneURL
	}
	return ForgeRepo{
		repo:          fields.Repo,
		cloneURL:      fields.CloneURL,
		description:   truncateDescription(fields.Description),
		private:       fields.Private,
		archived:      fields.Archived,
		defaultBranch: fields.DefaultBranch,
	}, nil
}

// Repo is the reference of the repository.
func (r ForgeRepo) Repo() ForgeRepoRef { return r.repo }

// CloneURL is the https URL that clones the repository, as the forge gives it.
func (r ForgeRepo) CloneURL() string { return r.cloneURL }

// Description is the text the owner wrote for the repository, empty when there is none, cut to at most 1024 bytes.
func (r ForgeRepo) Description() string { return r.description }

// Private reports whether the forge holds the repository as private.
func (r ForgeRepo) Private() bool { return r.private }

// Archived reports whether the forge holds the repository as archived, read only.
func (r ForgeRepo) Archived() bool { return r.archived }

// DefaultBranch is the branch the repository builds from by default, the zero [BranchName] when the forge does not give one.
func (r ForgeRepo) DefaultBranch() BranchName { return r.defaultBranch }

func clonesRepo(repo ForgeRepoRef, cloneURL string) bool {
	if !strings.HasPrefix(cloneURL, "https://") {
		return false
	}
	cloned, err := ParseRepoRef(cloneURL)
	return err == nil && cloned.SameRepo(repo)
}

func truncateDescription(text string) string {
	text = strings.ToValidUTF8(text, "\uFFFD")
	if len(text) <= maxDescriptionBytes {
		return text
	}
	cut := maxDescriptionBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}

type repoLocation struct {
	host string
	path string
}

type repoPath struct {
	namespace string
	name      string
}

func splitRepoLocation(text string) (repoLocation, bool) {
	switch {
	case strings.HasPrefix(text, "https://"):
		return splitHTTPSLocation(strings.TrimPrefix(text, "https://"))
	case strings.HasPrefix(text, "ssh://"):
		return splitSSHLocation(strings.TrimPrefix(text, "ssh://"))
	case strings.HasPrefix(text, "git@"):
		host, path, found := strings.Cut(strings.TrimPrefix(text, "git@"), ":")
		return repoLocation{host: host, path: path}, found
	case strings.Contains(text, "://"):
		return repoLocation{}, false
	}
	host, path, found := strings.Cut(text, "/")
	return repoLocation{host: host, path: strings.TrimSuffix(path, "/")}, found
}

func splitHTTPSLocation(rest string) (repoLocation, bool) {
	authority, path, found := strings.Cut(rest, "/")
	if !found || strings.Contains(authority, "@") {
		return repoLocation{}, false
	}
	return repoLocation{host: authority, path: strings.TrimSuffix(path, "/")}, true
}

func splitSSHLocation(rest string) (repoLocation, bool) {
	authority, path, found := strings.Cut(rest, "/")
	account, isGitUser := strings.CutPrefix(authority, "git@")
	host, port, hasPort := strings.Cut(account, ":")
	if !found || !isGitUser || (hasPort && !netport.Valid(port)) {
		return repoLocation{}, false
	}
	return repoLocation{host: host, path: path}, true
}

func splitRepoPath(path string) (repoPath, bool) {
	segments := strings.Split(path, "/")
	last := len(segments) - 1
	if len(segments) < minRepoSegments {
		return repoPath{}, false
	}
	segments[last] = strings.TrimSuffix(segments[last], gitSuffix)
	name := segments[last]
	if len(name) > maxRepoNameBytes || !allValidRepoSegments(segments) {
		return repoPath{}, false
	}
	return repoPath{namespace: strings.Join(segments[:last], "/"), name: name}, true
}

func allValidRepoSegments(segments []string) bool {
	for _, segment := range segments {
		if !validRepoSegment(segment) {
			return false
		}
	}
	return true
}

func validRepoSegment(segment string) bool {
	return segment != "" && segment[0] != '-' && segment[0] != '.' && ascii.All(segment, isRepoSegmentByte)
}

func isRepoSegmentByte(character byte) bool {
	return ascii.IsLetterOrDigit(character) || character == '.' || character == '-' || character == '_'
}
