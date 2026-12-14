package contracts

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Errors returned by ValidateSetup, matched with errors.Is.
var (
	ErrSetupModule   = errors.New("setup module must be a Go import path")
	ErrSetupText     = errors.New("setup text is not a key of the plugin's catalog")
	ErrSetupScreen   = errors.New("setup screen declares no mode")
	ErrSetupForm     = errors.New("unknown setup form")
	ErrSetupLogin    = errors.New("setup signs in, but the plugin declares no login command or no check")
	ErrSetupField    = errors.New("setup field has no key")
	ErrSetupEnv      = errors.New("setup field variable must be letters, digits and underscores, not starting with a digit")
	ErrSetupRepeated = errors.New("setup field key or variable declared twice")
	ErrSetupSummary  = errors.New("setup summary field must be a setting that is not secret")
	ErrSetupReads    = errors.New("setup check reads a field its mode does not declare")
	ErrSetupTrial    = errors.New("setup trial must be a command that carries the prompt")
)

// ErrSetupStatus reports an answer a setup check does not expect from the service it asks.
var ErrSetupStatus = errors.New("unexpected status from the check")

// SetupDeclaration is how a plugin shows in the host's setup. Module is the import path that installs it, About the catalog key of its one line description, Order its place in its category, lower first. A Recommended plugin is preselected. Screen is the screen that configures it, nil for none. Trial is the command that asks the plugin's CLI one prompt, nil for none. Every text of a declaration is a key of the plugin's own catalog.
type SetupDeclaration struct {
	Module      string
	About       string
	Order       int
	Recommended bool
	Screen      *SetupScreen
	Trial       func(prompt string) []string
}

// SetupScreen is the screen that configures a plugin: an optional Title and Intro, then its modes, of which the operator picks one when there are several. Validate, when set, returns what keeps the plugin from starting with these settings, or nil.
type SetupScreen struct {
	Title    string
	Intro    string
	Modes    []SetupMode
	Validate func(config PluginConfig) *SetupMessage
}

// SetupMode is one way to configure a plugin. Form is how it signs in, empty for a mode that only takes fields: the host runs the login command of the backend declaration for [LoginBrowser] and [LoginDevice], and words [LoginKey] itself where Label, Hint, Action or the label of a field is empty. Action is the label of the button that runs Check.
type SetupMode struct {
	Form   LoginForm
	Label  string
	Hint   string
	Fields []SetupField
	Action string
	Check  SetupCheck
}

// SignsIn reports whether the host runs the plugin's login command in this mode.
func (m *SetupMode) SignsIn() bool { return m.Form == LoginBrowser || m.Form == LoginDevice }

// SetupField is one value of a mode. Env is the variable the host saves it under, empty for a value that is only lent to the check and never saved. Secret masks it, Path expands a leading ~, Required reports the plugin unconfigured while it is empty, and Summary shows the value, or Placeholder, as the state of the plugin. Placeholder is literal text.
type SetupField struct {
	Key         string
	Env         string
	Label       string
	Hint        string
	Placeholder string
	Secret      bool
	Path        bool
	Required    bool
	Summary     bool
}

// SetupCheck is the check of a mode. Run receives the fields named by Reads and nothing else, within the time the host allows. A Background check is cheap and writes nothing, so the host also runs it unattended.
type SetupCheck struct {
	Reads      []string
	Background bool
	Run        func(ctx context.Context, probe SetupProbe) SetupResult
}

// SetupProbe is what the host lends a check: the values it reads by field key, a GET that decodes a JSON answer of status 200 into a value and returns the status, and a command run with the host's filtered environment.
type SetupProbe struct {
	Values  map[string]string
	GetJSON func(ctx context.Context, url string, header http.Header, into any) (int, error)
	Command func(ctx context.Context, stdin string, argv ...string) ([]byte, error)
}

// SetupState is the outcome of a check.
type SetupState int

// The outcomes of a check. The host words all of them but SetupPassed and SetupFailed, which carry a message of the plugin.
const (
	SetupFailed SetupState = iota
	SetupPassed
	SetupSignedIn
	SetupSignedOut
	SetupKeyEmpty
	SetupKeyAccepted
	SetupKeyRefused
	SetupCommandMissing
)

// SetupResult is what a check found. Name is the account of SetupSignedIn and the command of SetupCommandMissing. Err is a check that could not conclude, whatever State is; a plugin keeps secrets out of it.
type SetupResult struct {
	State   SetupState
	Name    string
	Message SetupMessage
	Err     error
}

// SetupMessage is a key of the plugin's catalog and its params.
type SetupMessage struct {
	Key    string
	Params map[string]any
}

// ValidateSetup checks the setup a plugin declares, nil included, wrapping the matching sentinel error when one is refused.
func ValidateSetup(plugin *Plugin) error {
	setup := plugin.Setup
	if setup == nil {
		return nil
	}
	if setup.Module == "" || setup.Module[0] == '-' || strings.ContainsFunc(setup.Module, notModuleRune) {
		return ErrSetupModule
	}
	texts, err := newPluginTexts(plugin.Catalog, ErrSetupText)
	if err != nil {
		return err
	}
	if err := texts.need("about", setup.About); err != nil {
		return err
	}
	if err := validateTrial(setup.Trial); err != nil {
		return err
	}
	if setup.Screen == nil {
		return nil
	}
	loginDeclared := plugin.Declaration != nil && len(plugin.Declaration.Login.Command) > 0
	return setup.Screen.validate(texts, loginDeclared)
}

func notModuleRune(char rune) bool {
	return unicode.IsSpace(char) || unicode.IsControl(char) || char == '"'
}

func validateTrial(trial func(string) []string) error {
	if trial == nil {
		return nil
	}
	const prompt = "setup-prompt"
	argv := trial(prompt)
	carries := slices.ContainsFunc(argv, func(arg string) bool { return strings.Contains(arg, prompt) })
	if !carries || argv[0] == "" || strings.Contains(argv[0], prompt) {
		return ErrSetupTrial
	}
	return nil
}

type pluginTexts struct {
	catalog *i18n.Catalog
	missing error
}

func newPluginTexts(source fs.FS, missing error) (pluginTexts, error) {
	if source == nil {
		return pluginTexts{missing: missing}, nil
	}
	catalog, err := i18n.NewCatalog(nil, source)
	if err != nil {
		return pluginTexts{}, fmt.Errorf("plugin catalog: %w", err)
	}
	return pluginTexts{catalog: catalog, missing: missing}, nil
}

func (c pluginTexts) need(where, key string) error {
	if key == "" || c.catalog == nil || !c.catalog.Has(key) {
		return fmt.Errorf("%s %q: %w", where, key, c.missing)
	}
	return nil
}

func (c pluginTexts) allow(where string, keys ...string) error {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := c.need(where, key); err != nil {
			return err
		}
	}
	return nil
}

func (s *SetupScreen) validate(texts pluginTexts, loginDeclared bool) error {
	if len(s.Modes) == 0 {
		return ErrSetupScreen
	}
	if err := texts.allow("screen", s.Title, s.Intro); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for index := range s.Modes {
		mode := &s.Modes[index]
		if mode.SignsIn() && (!loginDeclared || mode.Check.Run == nil) {
			return ErrSetupLogin
		}
		if err := mode.validate(texts, len(s.Modes) > 1, seen); err != nil {
			return fmt.Errorf("mode %d: %w", index, err)
		}
	}
	return nil
}

func (m *SetupMode) validate(texts pluginTexts, several bool, seen map[string]bool) error {
	if m.Form != "" && !m.Form.known() {
		return ErrSetupForm
	}
	if err := texts.allow("mode", m.Label, m.Hint, m.Action); err != nil {
		return err
	}
	if several && m.Form != LoginKey {
		if err := texts.need("mode label", m.Label); err != nil {
			return err
		}
	}
	if m.Check.Run != nil && m.Form == "" {
		if err := texts.need("mode action", m.Action); err != nil {
			return err
		}
	}
	keys := make([]string, 0, len(m.Fields))
	for index := range m.Fields {
		if err := m.Fields[index].validate(texts, m.Form == LoginKey, seen); err != nil {
			return fmt.Errorf("field %q: %w", m.Fields[index].Key, err)
		}
		keys = append(keys, m.Fields[index].Key)
	}
	if slices.ContainsFunc(m.Check.Reads, func(key string) bool { return !slices.Contains(keys, key) }) {
		return ErrSetupReads
	}
	return nil
}

func (f *SetupField) validate(texts pluginTexts, worded bool, seen map[string]bool) error {
	if f.Key == "" || hasControlChar(f.Key) {
		return ErrSetupField
	}
	if f.Env != "" && !validEnvName(f.Env) {
		return ErrSetupEnv
	}
	if f.Summary && (f.Secret || f.Env == "") {
		return ErrSetupSummary
	}
	for _, name := range []string{"key " + f.Key, "env " + f.Env} {
		if seen[name] {
			return ErrSetupRepeated
		}
		seen[name] = name != "env "
	}
	if !worded || f.Label != "" {
		if err := texts.need("label", f.Label); err != nil {
			return err
		}
	}
	return texts.allow("hint", f.Hint)
}
