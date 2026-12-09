package contracts

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// LoginForm is how a backend's CLI signs its user in.
type LoginForm string

// The three forms a login can take.
const (
	LoginBrowser LoginForm = "browser"
	LoginDevice  LoginForm = "device"
	LoginKey     LoginForm = "key"
)

// Errors returned by BackendDeclaration.Validate and BackendDeclaration.ProfileEnv, matched with errors.Is.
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
)

// BackendDeclaration is what a backend plugin declares about the CLI it runs. The host builds the account registry, the vault, the choice per agent, the quota failover, the usage, the health and the launch environment from it, and names no backend.
type BackendDeclaration struct {
	Login       LoginDeclaration
	Status      []string
	Home        HomeDeclaration
	Gateway     GatewayEnv
	Quota       QuotaDeclaration
	Workspace   WorkspacePreparer
	Route       GatewayPreparer
	Transcripts TranscriptFormat
	Approval    map[string]string
}

// LoginDeclaration is the command that signs the user in, the form it takes and the setting keys it stores as secrets.
type LoginDeclaration struct {
	Command      []string
	Form         LoginForm
	SecretFields []string
}

// HomeDeclaration names the variable that points the CLI at a profile directory, the config directory it uses by default under the user's home, and the other variables it reads at launch.
type HomeDeclaration struct {
	Env   string
	Dir   string
	Extra map[string]string
}

// GatewayEnv names the variables that carry a gateway route into the CLI: the base URL it sends its requests to and the token it authenticates with. An empty name means the CLI takes no such variable.
type GatewayEnv struct {
	BaseURLEnv string
	TokenEnv   string
}

func (g GatewayEnv) validate() error {
	if g.BaseURLEnv != "" && !validEnvName(g.BaseURLEnv) {
		return ErrDeclarationEnvName
	}
	if g.TokenEnv != "" && !validEnvName(g.TokenEnv) {
		return ErrDeclarationEnvName
	}
	if g.BaseURLEnv != "" && g.BaseURLEnv == g.TokenEnv {
		return ErrDeclarationDuplicate
	}
	return nil
}

// QuotaDeclaration lists the phrases a CLI prints when its quota is spent.
type QuotaDeclaration struct {
	Markers []string
}

// Validate checks every declared fact, wrapping the matching sentinel error when one is refused.
func (d BackendDeclaration) Validate() error {
	if err := d.Login.validate(); err != nil {
		return fmt.Errorf("login: %w", err)
	}
	if err := validateCommand(d.Status, true); err != nil {
		return fmt.Errorf("status: %w", err)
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
	return validateApproval(d.Approval)
}

func (l LoginDeclaration) validate() error {
	if err := validateCommand(l.Command, false); err != nil {
		return err
	}
	if !l.Form.known() {
		return ErrDeclarationLoginForm
	}
	return validateNames(l.SecretFields, ErrDeclarationEmptySecret)
}

func (f LoginForm) known() bool {
	switch f {
	case LoginBrowser, LoginDevice, LoginKey:
		return true
	}
	return false
}

func (h HomeDeclaration) validate() error {
	if h.Env != "" && !validEnvName(h.Env) {
		return ErrDeclarationEnvName
	}
	if h.Dir != "" && !validRelativePath(h.Dir) {
		return ErrDeclarationHomeDir
	}
	for name, value := range h.Extra {
		if !validEnvName(name) {
			return ErrDeclarationEnvName
		}
		if name == h.Env {
			return ErrDeclarationDuplicate
		}
		if hasControlChar(value) {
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
		if hasControlChar(marker) {
			return ErrDeclarationControlChar
		}
	}
	return nil
}

// ProfileEnv returns the variables that point the CLI at the profile directory dir: the home variable and the declared extras.
func (d BackendDeclaration) ProfileEnv(dir string) (map[string]string, error) {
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
		if hasControlChar(arg) {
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
		if hasControlChar(name) {
			return ErrDeclarationControlChar
		}
		if seen[name] {
			return ErrDeclarationDuplicate
		}
		seen[name] = true
	}
	return nil
}

func validateApproval(aliases map[string]string) error {
	for tool, alias := range aliases {
		if tool == "" || alias == "" {
			return ErrDeclarationEmptyAlias
		}
		if hasControlChar(tool) || hasControlChar(alias) {
			return ErrDeclarationControlChar
		}
		if tool == alias {
			return ErrDeclarationAliasIdentical
		}
	}
	return nil
}

func validRelativePath(relative string) bool {
	if relative == "" || path.IsAbs(relative) || strings.ContainsRune(relative, '\\') || hasControlChar(relative) {
		return false
	}
	clean := path.Clean(relative)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}

func validEnvName(name string) bool {
	if name == "" || name[0] >= '0' && name[0] <= '9' {
		return false
	}
	for index := range len(name) {
		if !envNameByte(name[index]) {
			return false
		}
	}
	return true
}

func envNameByte(character byte) bool {
	return character == '_' || character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z' || character >= '0' && character <= '9'
}
