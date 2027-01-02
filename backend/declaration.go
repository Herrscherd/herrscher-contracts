package backend

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/internal/controlchar"
	"github.com/Herrscherd/herrscher-contracts/internal/envname"
)

// LoginForm is how a backend's CLI signs its user in.
type LoginForm string

// The three forms a login can take.
const (
	LoginBrowser LoginForm = "browser"
	LoginDevice  LoginForm = "device"
	LoginKey     LoginForm = "key"
)

// Errors returned by Declaration.Validate and Declaration.ProfileEnv, matched with errors.Is.
var (
	ErrDeclarationEmptyCommand   = errors.New("empty command")
	ErrDeclarationControlChar    = errors.New("control character")
	ErrDeclarationLoginForm      = errors.New("unknown login form")
	ErrDeclarationEmptySecret    = errors.New("empty secret field name")
	ErrDeclarationDuplicate      = errors.New("duplicate entry")
	ErrDeclarationEnvName        = errors.New("environment variable name must be letters, digits and underscores, not starting with a digit")
	ErrDeclarationHomeDir        = errors.New("config directory must be a relative path without parent references")
	ErrDeclarationEmptyMarker    = errors.New("empty quota marker")
	ErrDeclarationEmptyAlias     = errors.New("empty approval tool name")
	ErrDeclarationAliasIdentical = errors.New("approval alias names the same tool")
	ErrNoProfileHome             = errors.New("backend declares no home variable, so it has no account profiles")
	ErrProfileHomeEmpty          = errors.New("account profile directory is empty")
	ErrDeclarationAuthStyle      = errors.New("unknown gateway auth style")
	ErrDeclarationSuffix         = errors.New("gateway base URL suffix must start with a slash")
	ErrDeclarationOwnedPath      = errors.New("owned path must be relative, without parent references")
	ErrDeclarationNotOwned       = errors.New("merged or overwritten file is not among the owned worktree files")
	ErrDeclarationUpstream       = errors.New("upstream base URL must be an absolute https URL without credentials, query or fragment, for a declared key pool")
	ErrDeclarationSkillsDir      = errors.New("skills directory must be a relative path without parent references")
	ErrDeclarationConversations  = errors.New("a conversation format needs the transcripts and the config directory of the backend")
	ErrDeclarationUnpriced       = errors.New("empty unpriced model name")
	ErrDeclarationMCPFiles       = errors.New("MCP files need the key that holds the servers, a path relative to the home directory and an owned worktree file")
	ErrDeclarationKeybindings    = errors.New("key bindings need a file path relative to the home directory, named actions and contexts, and absolute https URLs")
)

// Declaration is what a backend plugin declares about the CLI it runs. The host builds the account registry, the vault, the choice per agent, the quota failover, the usage, the health and the launch environment from it, and names no backend. SkillsDir is the directory the CLI loads skills from, relative to a project or to the user's home. Install is the command that installs the CLI, which the host shows and never runs on its own; empty when the plugin declares none.
type Declaration struct {
	Login         LoginDeclaration
	Install       []string
	Status        []string
	Home          HomeDeclaration
	Gateway       GatewayEnv
	Quota         QuotaDeclaration
	Token         TokenDeclaration
	Usage         UsageDeclaration
	Resumable     bool
	LoginStatus   LoginStatusReader
	StatusEnvDrop []string
	Workspace     WorkspacePreparer
	Route         GatewayPreparer
	Transcripts   TranscriptFormat
	Approval      map[string]string
	Owned         OwnedPaths
	SessionMCPEnv string
	Upstream      UpstreamDeclaration
	Conversations ConversationFormat
	MCPConfig     MCPConfigFormat
	ShellSettings ShellSettings
	SkillsDir     string
	Keybindings   KeybindingsDeclaration
	MCPFiles      MCPFilesDeclaration
}

// MCPFilesDeclaration is where the CLI reads its MCP servers: the User file relative to the user's home, which a person fills by hand, the Worktree file, one of the owned files, which the workspace preparer writes, and the Section, the key that holds the servers in both. AlwaysLoads means the preparer honors MCPServer.AlwaysLoad. An empty Section means the backend declares no such file.
type MCPFilesDeclaration struct {
	User        string
	Worktree    string
	Section     string
	AlwaysLoads bool
}

func (m MCPFilesDeclaration) validate(owned []string) error {
	if m == (MCPFilesDeclaration{}) {
		return nil
	}
	if m.Section == "" || controlchar.In(m.Section) {
		return ErrDeclarationMCPFiles
	}
	if m.User == "" && m.Worktree == "" {
		return ErrDeclarationMCPFiles
	}
	if m.User != "" && !validRelativePath(m.User) {
		return ErrDeclarationMCPFiles
	}
	if m.Worktree != "" && !slices.Contains(owned, m.Worktree) {
		return ErrDeclarationMCPFiles
	}
	return nil
}

// KeybindingsDeclaration is the key bindings file the CLI reads, which an interface of the host can import: its path relative to the user's home, the actions and contexts it may name, and the URLs of its JSON schema and documentation. An empty Path means the CLI has no such file.
type KeybindingsDeclaration struct {
	Path      string
	Actions   []string
	Contexts  []string
	SchemaURL string
	DocsURL   string
}

func (k KeybindingsDeclaration) validate() error {
	if k.Path == "" {
		if len(k.Actions) > 0 || len(k.Contexts) > 0 || k.SchemaURL != "" || k.DocsURL != "" {
			return ErrDeclarationKeybindings
		}
		return nil
	}
	if !validRelativePath(k.Path) {
		return ErrDeclarationKeybindings
	}
	for _, link := range []string{k.SchemaURL, k.DocsURL} {
		if link != "" && !validUpstreamURL(link) {
			return ErrDeclarationKeybindings
		}
	}
	for _, names := range [][]string{k.Actions, k.Contexts} {
		if err := validateNames(names, ErrDeclarationKeybindings); err != nil {
			return err
		}
	}
	return nil
}

// UpstreamDeclaration is the service the key pool named by Gateway.Provider reaches: the base URL requests go to, how it takes the key, empty meaning x-api-key, and the name telemetry gives it, empty meaning the name of the pool. An empty BaseURL means the backend opens no key pool.
type UpstreamDeclaration struct {
	BaseURL   string
	Auth      GatewayAuth
	Telemetry string
}

func (u UpstreamDeclaration) validate(provider string) error {
	if u == (UpstreamDeclaration{}) {
		return nil
	}
	if provider == "" {
		return ErrDeclarationUpstream
	}
	if !validUpstreamURL(u.BaseURL) {
		return ErrDeclarationUpstream
	}
	if !u.Auth.known() {
		return ErrDeclarationAuthStyle
	}
	if controlchar.In(u.Telemetry) {
		return ErrDeclarationControlChar
	}
	return nil
}

func validUpstreamURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return false
	}
	return parsed.User == nil && parsed.RawQuery == "" && !parsed.ForceQuery && !strings.Contains(raw, "#")
}

// OwnedPaths lists the files a backend writes and the host must therefore leave alone: Worktree entries are relative to the session's working directory, Profile entries to the account profile directory. Merged and Overwritten say how the host applies a Worktree file that already exists: a Merged file is merged with its content, an Overwritten one is replaced, and any other is replaced only when the host wrote it or the operator accepts. IgnoredDirs are directories of the worktree git ignores whole.
type OwnedPaths struct {
	Worktree    []string
	Profile     []string
	Merged      []MergedFile
	Overwritten []string
	IgnoredDirs []string
}

// MergedFile is a JSON settings file the backend shares with the user and the repository. Lists are the dotted keys under which the lists of both sides are united; any other key both sides set differently is refused.
type MergedFile struct {
	Path  string
	Lists []string
}

func (o OwnedPaths) validate() error {
	for _, paths := range [][]string{o.Worktree, o.Profile, o.IgnoredDirs} {
		if err := validateOwnedPaths(paths); err != nil {
			return err
		}
	}
	applied := slices.Clone(o.Overwritten)
	for _, merged := range o.Merged {
		applied = append(applied, merged.Path)
	}
	if err := validateOwnedPaths(applied); err != nil {
		return err
	}
	for _, relative := range applied {
		if !slices.Contains(o.Worktree, relative) {
			return ErrDeclarationNotOwned
		}
	}
	return nil
}

func validateOwnedPaths(paths []string) error {
	seen := make(map[string]bool, len(paths))
	for _, relative := range paths {
		if !validRelativePath(relative) {
			return ErrDeclarationOwnedPath
		}
		clean := path.Clean(relative)
		if seen[clean] {
			return ErrDeclarationDuplicate
		}
		seen[clean] = true
	}
	return nil
}

// TokenDeclaration is a token a connection holds in the vault instead of a profile folder: the variable the CLI reads it from, the prefix its vault entries take, the command that issues a new token and the service that issues it, as a person knows it. An empty Env means the backend holds no such token.
type TokenDeclaration struct {
	Env          string
	VaultPrefix  string
	SetupCommand []string
	Issuer       string
}

// UsageDeclaration is how the backend's usage shows in the panels: its display name, the glyph that marks it, its tone as a 0xRRGGBB colour and its place in the list, lower first. An empty Name means the backend has no look of its own. Unpriced lists the model names of its transcripts that name no model with a price.
type UsageDeclaration struct {
	Name     string
	Glyph    string
	Tone     uint32
	Order    int
	Unpriced []string
}

// LoginStatusReader is implemented by a backend whose status command prints something other than the common text form. SignedIn reports whether the output says the CLI is signed in, or an error when it says neither.
type LoginStatusReader interface {
	SignedIn(output []byte) (bool, error)
}

// LoginIdentityReader is implemented by a backend whose status output also names the account it is signed in as: Login returns that name, and false when the output does not name one.
type LoginIdentityReader interface {
	Login(output []byte) (string, bool)
}

// ErrLoginStatusUnrecognised reports a status output that neither says the CLI is signed in nor that it is not.
var ErrLoginStatusUnrecognised = errors.New("login status output is not recognised")

// SignedInFromText reads the status output of a CLI that prints "Logged in" or "Not logged in" first, which is the common form.
func SignedInFromText(output []byte) (bool, error) {
	text := strings.TrimSpace(string(output))
	switch {
	case strings.HasPrefix(text, "Logged in"):
		return true, nil
	case strings.HasPrefix(text, "Not logged in"):
		return false, nil
	}
	return false, ErrLoginStatusUnrecognised
}

func (t TokenDeclaration) validate() error {
	if t.Env == "" && t.VaultPrefix == "" && len(t.SetupCommand) == 0 && t.Issuer == "" {
		return nil
	}
	if !envname.Valid(t.Env) {
		return ErrDeclarationEnvName
	}
	if controlchar.In(t.VaultPrefix) || controlchar.In(t.Issuer) {
		return ErrDeclarationControlChar
	}
	return validateCommand(t.SetupCommand, true)
}

func (u UsageDeclaration) validate() error {
	if controlchar.In(u.Name) || controlchar.In(u.Glyph) {
		return ErrDeclarationControlChar
	}
	return validateNames(u.Unpriced, ErrDeclarationUnpriced)
}

// LoginDeclaration is the command that signs the user in, the form it takes, the setting keys it stores as secrets and the service that issues the login, as a person knows it. An empty Issuer means the backend names none.
type LoginDeclaration struct {
	Command      []string
	Form         LoginForm
	SecretFields []string
	Issuer       string
}

// HomeDeclaration names the variable that points the CLI at a profile directory, the config directory it uses by default under the user's home, and the other variables it reads at launch.
type HomeDeclaration struct {
	Env   string
	Dir   string
	Extra map[string]string
}

// GatewayEnv names the variables that carry a gateway route into the CLI: the base URL it sends its requests to, the token it authenticates with and, when the CLI takes it from the environment, the model. An empty name means the CLI takes no such variable. Provider names the upstream key pool the CLI's provider keys come from, BaseURLSuffix is appended to the base URL of a provider key route, and Auth is how the CLI presents the token, empty meaning x-api-key.
type GatewayEnv struct {
	BaseURLEnv    string
	TokenEnv      string
	ModelEnv      string
	Provider      string
	BaseURLSuffix string
	Auth          GatewayAuth
}

// GatewayAuth is how a CLI presents a gateway token on its requests.
type GatewayAuth string

// The two ways a token is presented.
const (
	GatewayAuthBearer  GatewayAuth = "bearer"
	GatewayAuthXAPIKey GatewayAuth = "x-api-key"
)

func (g GatewayEnv) validate() error {
	for _, name := range []string{g.BaseURLEnv, g.TokenEnv, g.ModelEnv} {
		if name != "" && !envname.Valid(name) {
			return ErrDeclarationEnvName
		}
	}
	if g.BaseURLEnv != "" && g.BaseURLEnv == g.TokenEnv {
		return ErrDeclarationDuplicate
	}
	if g.ModelEnv != "" && (g.ModelEnv == g.BaseURLEnv || g.ModelEnv == g.TokenEnv) {
		return ErrDeclarationDuplicate
	}
	if g.BaseURLSuffix != "" && (!strings.HasPrefix(g.BaseURLSuffix, "/") || controlchar.In(g.BaseURLSuffix)) {
		return ErrDeclarationSuffix
	}
	if controlchar.In(g.Provider) {
		return ErrDeclarationControlChar
	}
	if !g.Auth.known() {
		return ErrDeclarationAuthStyle
	}
	return nil
}

func (a GatewayAuth) known() bool {
	switch a {
	case "", GatewayAuthBearer, GatewayAuthXAPIKey:
		return true
	}
	return false
}

// QuotaDeclaration lists the phrases a CLI prints when its quota is spent.
type QuotaDeclaration struct {
	Markers []string
}

// Validate checks every declared fact, wrapping the matching sentinel error when one is refused.
func (d Declaration) Validate() error {
	if err := d.Login.validate(); err != nil {
		return fmt.Errorf("login: %w", err)
	}
	if err := d.validateCommands(); err != nil {
		return err
	}
	if err := d.Home.validate(); err != nil {
		return fmt.Errorf("home: %w", err)
	}
	if err := d.Quota.validate(); err != nil {
		return fmt.Errorf("quota: %w", err)
	}
	if err := d.Gateway.validate(); err != nil {
		return fmt.Errorf("gateway: %w", err)
	}
	if err := d.Token.validate(); err != nil {
		return fmt.Errorf("token: %w", err)
	}
	if err := d.Usage.validate(); err != nil {
		return fmt.Errorf("usage: %w", err)
	}
	if err := validateEnvNames(d.StatusEnvDrop); err != nil {
		return fmt.Errorf("status environment: %w", err)
	}
	if err := d.Owned.validate(); err != nil {
		return fmt.Errorf("owned: %w", err)
	}
	if d.SessionMCPEnv != "" && !envname.Valid(d.SessionMCPEnv) {
		return fmt.Errorf("session mcp config: %w", ErrDeclarationEnvName)
	}
	if err := d.Upstream.validate(d.Gateway.Provider); err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	if err := d.validateSession(); err != nil {
		return err
	}
	return validateApproval(d.Approval)
}

func (d Declaration) validateCommands() error {
	if err := validateCommand(d.Status, true); err != nil {
		return fmt.Errorf("status: %w", err)
	}
	if err := validateCommand(d.Install, true); err != nil {
		return fmt.Errorf("install: %w", err)
	}
	return nil
}

func (d Declaration) validateSession() error {
	if d.SkillsDir != "" && !validRelativePath(d.SkillsDir) {
		return ErrDeclarationSkillsDir
	}
	if d.Conversations != nil && (d.Transcripts == nil || d.Home.Dir == "") {
		return ErrDeclarationConversations
	}
	if err := d.Keybindings.validate(); err != nil {
		return fmt.Errorf("keybindings: %w", err)
	}
	if err := d.MCPFiles.validate(d.Owned.Worktree); err != nil {
		return fmt.Errorf("mcp files: %w", err)
	}
	return nil
}

func (l LoginDeclaration) validate() error {
	if err := validateCommand(l.Command, false); err != nil {
		return err
	}
	if !l.Form.Known() {
		return ErrDeclarationLoginForm
	}
	if controlchar.In(l.Issuer) {
		return ErrDeclarationControlChar
	}
	return validateNames(l.SecretFields, ErrDeclarationEmptySecret)
}

// Known reports whether the form is one the host knows how to run.
func (f LoginForm) Known() bool {
	switch f {
	case LoginBrowser, LoginDevice, LoginKey:
		return true
	}
	return false
}

func (h HomeDeclaration) validate() error {
	if h.Env != "" && !envname.Valid(h.Env) {
		return ErrDeclarationEnvName
	}
	if h.Dir != "" && !validRelativePath(h.Dir) {
		return ErrDeclarationHomeDir
	}
	for name, value := range h.Extra {
		if !envname.Valid(name) {
			return ErrDeclarationEnvName
		}
		if name == h.Env {
			return ErrDeclarationDuplicate
		}
		if controlchar.In(value) {
			return ErrDeclarationControlChar
		}
	}
	return nil
}

func (q QuotaDeclaration) validate() error {
	for _, marker := range q.Markers {
		if marker == "" {
			return ErrDeclarationEmptyMarker
		}
		if controlchar.In(marker) {
			return ErrDeclarationControlChar
		}
	}
	return nil
}

// ProfileEnv returns the variables that point the CLI at the profile directory dir: the home variable and the declared extras.
func (d Declaration) ProfileEnv(dir string) (map[string]string, error) {
	if d.Home.Env == "" {
		return nil, ErrNoProfileHome
	}
	if dir == "" {
		return nil, ErrProfileHomeEmpty
	}
	env := make(map[string]string, len(d.Home.Extra)+1)
	for name, value := range d.Home.Extra {
		env[name] = value
	}
	env[d.Home.Env] = dir
	return env, nil
}

func validateCommand(argv []string, empty bool) error {
	if len(argv) == 0 {
		if empty {
			return nil
		}
		return ErrDeclarationEmptyCommand
	}
	for _, arg := range argv {
		if arg == "" {
			return ErrDeclarationEmptyCommand
		}
		if controlchar.In(arg) {
			return ErrDeclarationControlChar
		}
	}
	return nil
}

func validateNames(names []string, empty error) error {
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if name == "" {
			return empty
		}
		if controlchar.In(name) {
			return ErrDeclarationControlChar
		}
		if seen[name] {
			return ErrDeclarationDuplicate
		}
		seen[name] = true
	}
	return nil
}

func validateEnvNames(names []string) error {
	for _, name := range names {
		if !envname.Valid(name) {
			return ErrDeclarationEnvName
		}
	}
	return validateNames(names, ErrDeclarationEnvName)
}

func validateApproval(aliases map[string]string) error {
	for tool, alias := range aliases {
		if tool == "" || alias == "" {
			return ErrDeclarationEmptyAlias
		}
		if controlchar.In(tool) || controlchar.In(alias) {
			return ErrDeclarationControlChar
		}
		if tool == alias {
			return ErrDeclarationAliasIdentical
		}
	}
	return nil
}

func validRelativePath(relative string) bool {
	if relative == "" || path.IsAbs(relative) || strings.ContainsRune(relative, '\\') || controlchar.In(relative) {
		return false
	}
	for _, segment := range strings.Split(relative, "/") {
		if segment == ".." {
			return false
		}
	}
	return path.Clean(relative) != "."
}
