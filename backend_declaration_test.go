package contracts

import (
	"context"
	"errors"
	"testing"
)

type fakePreparer struct{}

func (fakePreparer) PrepareWorkspace(context.Context, Workspace) error { return nil }

func validDeclaration() BackendDeclaration {
	return BackendDeclaration{
		Login:     LoginDeclaration{Command: []string{"tool", "login"}, Form: LoginBrowser, SecretFields: []string{"token"}},
		Status:    []string{"tool", "status"},
		Home:      HomeDeclaration{Env: "TOOL_HOME", Dir: ".tool", Extra: map[string]string{"TOOL_LOG": "1"}},
		Quota:     QuotaDeclaration{Markers: []string{"usage limit reached"}},
		Workspace: fakePreparer{},
		Approval:  map[string]string{"alpha": "beta"},
	}
}

type fakeConversations struct{}

func (fakeConversations) File(string, string) string { return "" }

func (fakeConversations) MessageID([]byte) string { return "" }

func (fakeConversations) Rename(line []byte, _ string) ([]byte, error) { return line, nil }

type fakeTranscripts struct{}

func (fakeTranscripts) Dir(string) (string, bool) { return "", false }

func (fakeTranscripts) NewReader(string) TranscriptReader { return nil }

func TestDeclaredSessionFactsPass(t *testing.T) {
	declaration := validDeclaration()
	declaration.SkillsDir = ".tool/skills"
	declaration.Install = []string{"npm", "install", "-g", "@example/tool"}
	declaration.Transcripts = fakeTranscripts{}
	declaration.Conversations = fakeConversations{}
	declaration.Gateway = GatewayEnv{Provider: "tool"}
	declaration.Upstream = UpstreamDeclaration{BaseURL: "https://api.example.test/v1", Auth: GatewayAuthBearer, Telemetry: "tool_ai"}
	declaration.Login.Issuer = "tool.example.test"
	declaration.Token = TokenDeclaration{Env: "TOOL_KEY", Issuer: "Console"}
	declaration.Usage.Unpriced = []string{"preview"}
	declaration.Keybindings = KeybindingsDeclaration{Path: ".tool/keys.json", Actions: []string{"chat:submit"}, Contexts: []string{"Chat"}, SchemaURL: "https://example.test/keys.json", DocsURL: "https://example.test/docs"}
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

func withUpstream(baseURL string) func(*BackendDeclaration) {
	return func(d *BackendDeclaration) {
		d.Gateway.Provider = "tool"
		d.Upstream = UpstreamDeclaration{BaseURL: baseURL}
	}
}

func TestValidBackendDeclarationPasses(t *testing.T) {
	if err := validDeclaration().Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

func TestDeclaredTokenUsageAndAuthPass(t *testing.T) {
	declaration := validDeclaration()
	declaration.Token = TokenDeclaration{Env: "TOOL_TOKEN", VaultPrefix: "tool-token.", SetupCommand: []string{"tool", "token"}}
	declaration.Usage = UsageDeclaration{Name: "Tool", Glyph: "T", Tone: 0x8fb4ff}
	declaration.Gateway = GatewayEnv{BaseURLEnv: "TOOL_BASE", TokenEnv: "TOOL_KEY", ModelEnv: "TOOL_MODEL", Provider: "tool", BaseURLSuffix: "/v1", Auth: GatewayAuthBearer}
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

func TestEmptyStatusIsAccepted(t *testing.T) {
	declaration := validDeclaration()
	declaration.Status = nil
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate without status = %v, want nil", err)
	}
}

func TestBackendDeclarationRefusesEachBadFact(t *testing.T) {
	tests := []struct {
		name   string
		edit   func(*BackendDeclaration)
		wantIs error
	}{
		{"empty login command", func(d *BackendDeclaration) { d.Login.Command = nil }, ErrDeclarationEmptyCommand},
		{"blank login argument", func(d *BackendDeclaration) { d.Login.Command = []string{"tool", ""} }, ErrDeclarationEmptyCommand},
		{"control character in login argument", func(d *BackendDeclaration) { d.Login.Command = []string{"tool\n"} }, ErrDeclarationControlChar},
		{"unknown login form", func(d *BackendDeclaration) { d.Login.Form = "" }, ErrDeclarationLoginForm},
		{"blank secret field", func(d *BackendDeclaration) { d.Login.SecretFields = []string{""} }, ErrDeclarationEmptySecret},
		{"repeated secret field", func(d *BackendDeclaration) { d.Login.SecretFields = []string{"a", "a"} }, ErrDeclarationDuplicate},
		{"status with control character", func(d *BackendDeclaration) { d.Status = []string{"tool", "\x00"} }, ErrDeclarationControlChar},
		{"blank install argument", func(d *BackendDeclaration) { d.Install = []string{"npm", ""} }, ErrDeclarationEmptyCommand},
		{"install with control character", func(d *BackendDeclaration) { d.Install = []string{"npm\n"} }, ErrDeclarationControlChar},
		{"home variable with a dash", func(d *BackendDeclaration) { d.Home.Env = "TOOL-HOME" }, ErrDeclarationEnvName},
		{"home variable starting with a digit", func(d *BackendDeclaration) { d.Home.Env = "1TOOL" }, ErrDeclarationEnvName},
		{"absolute config directory", func(d *BackendDeclaration) { d.Home.Dir = "/etc/tool" }, ErrDeclarationHomeDir},
		{"config directory escaping the home", func(d *BackendDeclaration) { d.Home.Dir = "../tool" }, ErrDeclarationHomeDir},
		{"config directory with a parent reference inside it", func(d *BackendDeclaration) { d.Home.Dir = ".tool/../x" }, ErrDeclarationHomeDir},
		{"owned worktree path absolute", func(d *BackendDeclaration) { d.Owned.Worktree = []string{"/etc/x"} }, ErrDeclarationOwnedPath},
		{"owned worktree path escaping the worktree", func(d *BackendDeclaration) { d.Owned.Worktree = []string{"../x"} }, ErrDeclarationOwnedPath},
		{"owned worktree path with an inner parent reference", func(d *BackendDeclaration) { d.Owned.Worktree = []string{".tool/../../x"} }, ErrDeclarationOwnedPath},
		{"owned worktree path empty", func(d *BackendDeclaration) { d.Owned.Worktree = []string{""} }, ErrDeclarationOwnedPath},
		{"owned worktree path naming the worktree itself", func(d *BackendDeclaration) { d.Owned.Worktree = []string{"."} }, ErrDeclarationOwnedPath},
		{"owned profile path with a backslash", func(d *BackendDeclaration) { d.Owned.Profile = []string{"settings\\x.json"} }, ErrDeclarationOwnedPath},
		{"owned worktree path repeated", func(d *BackendDeclaration) { d.Owned.Worktree = []string{".mcp.json", ".mcp.json"} }, ErrDeclarationDuplicate},
		{"owned worktree path repeated after cleaning", func(d *BackendDeclaration) { d.Owned.Worktree = []string{".tool", ".tool/"} }, ErrDeclarationDuplicate},
		{"merged file the backend does not own", func(d *BackendDeclaration) { d.Owned.Merged = []MergedFile{{Path: "settings.json"}} }, ErrDeclarationNotOwned},
		{"overwritten file the backend does not own", func(d *BackendDeclaration) { d.Owned.Overwritten = []string{"notes.md"} }, ErrDeclarationNotOwned},
		{"file both merged and overwritten", func(d *BackendDeclaration) {
			d.Owned = OwnedPaths{Worktree: []string{"a.json"}, Merged: []MergedFile{{Path: "a.json"}}, Overwritten: []string{"a.json"}}
		}, ErrDeclarationDuplicate},
		{"ignored directory escaping the worktree", func(d *BackendDeclaration) { d.Owned.IgnoredDirs = []string{"../x"} }, ErrDeclarationOwnedPath},
		{"owned profile path repeated after cleaning", func(d *BackendDeclaration) { d.Owned.Profile = []string{"a/b", "a//b"} }, ErrDeclarationDuplicate},
		{"extra variable that clashes with the home variable", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_HOME": "x"} }, ErrDeclarationDuplicate},
		{"extra value with a newline", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_LOG": "1\n2"} }, ErrDeclarationControlChar},
		{"extra value with a NUL byte", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_LOG": "1\x00x"} }, ErrDeclarationControlChar},
		{"gateway base URL variable with a dash", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW-URL"} }, ErrDeclarationEnvName},
		{"gateway base URL and token sharing a variable", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", TokenEnv: "GW"} }, ErrDeclarationDuplicate},
		{"session mcp config variable with a dash", func(d *BackendDeclaration) { d.SessionMCPEnv = "MCP-CONFIG" }, ErrDeclarationEnvName},
		{"blank quota marker", func(d *BackendDeclaration) { d.Quota.Markers = []string{""} }, ErrDeclarationEmptyMarker},
		{"gateway model variable with a dash", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{ModelEnv: "GW-MODEL"} }, ErrDeclarationEnvName},
		{"gateway model variable clashing with the base URL", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", ModelEnv: "GW"} }, ErrDeclarationDuplicate},
		{"gateway suffix without a slash", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", BaseURLSuffix: "v1"} }, ErrDeclarationSuffix},
		{"gateway suffix with a newline", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", BaseURLSuffix: "/v1\n"} }, ErrDeclarationSuffix},
		{"gateway auth style unknown", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", Auth: "basic"} }, ErrDeclarationAuthStyle},
		{"gateway provider with a control character", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{Provider: "a\x00"} }, ErrDeclarationControlChar},
		{"token variable with a dash", func(d *BackendDeclaration) { d.Token = TokenDeclaration{Env: "TOK-EN", VaultPrefix: "p."} }, ErrDeclarationEnvName},
		{"token declared without a variable", func(d *BackendDeclaration) { d.Token = TokenDeclaration{VaultPrefix: "p."} }, ErrDeclarationEnvName},
		{"token vault prefix with a newline", func(d *BackendDeclaration) { d.Token = TokenDeclaration{Env: "TOK", VaultPrefix: "p\n"} }, ErrDeclarationControlChar},
		{"token setup command with a blank argument", func(d *BackendDeclaration) {
			d.Token = TokenDeclaration{Env: "TOK", VaultPrefix: "p.", SetupCommand: []string{"tool", ""}}
		}, ErrDeclarationEmptyCommand},
		{"login issuer with a control character", func(d *BackendDeclaration) { d.Login.Issuer = "a\tb" }, ErrDeclarationControlChar},
		{"token issuer with a control character", func(d *BackendDeclaration) { d.Token = TokenDeclaration{Env: "TOOL_KEY", Issuer: "a\tb"} }, ErrDeclarationControlChar},
		{"token issuer without a token", func(d *BackendDeclaration) { d.Token = TokenDeclaration{Issuer: "console.example"} }, ErrDeclarationEnvName},
		{"usage name with a control character", func(d *BackendDeclaration) { d.Usage = UsageDeclaration{Name: "a\tb"} }, ErrDeclarationControlChar},
		{"skills directory escaping the project", func(d *BackendDeclaration) { d.SkillsDir = "../skills" }, ErrDeclarationSkillsDir},
		{"key bindings outside the home", func(d *BackendDeclaration) { d.Keybindings.Path = "../keys.json" }, ErrDeclarationKeybindings},
		{"key binding actions without a file", func(d *BackendDeclaration) { d.Keybindings.Actions = []string{"chat:submit"} }, ErrDeclarationKeybindings},
		{"key binding documentation in clear text", func(d *BackendDeclaration) {
			d.Keybindings = KeybindingsDeclaration{Path: "keys.json", DocsURL: "http://example.test"}
		}, ErrDeclarationKeybindings},
		{"unnamed key binding context", func(d *BackendDeclaration) {
			d.Keybindings = KeybindingsDeclaration{Path: "keys.json", Contexts: []string{""}}
		}, ErrDeclarationKeybindings},
		{"key binding action listed twice", func(d *BackendDeclaration) {
			d.Keybindings = KeybindingsDeclaration{Path: "keys.json", Actions: []string{"a:b", "a:b"}}
		}, ErrDeclarationDuplicate},
		{"conversations without transcripts", func(d *BackendDeclaration) { d.Conversations = fakeConversations{} }, ErrDeclarationConversations},
		{"conversations without a config directory", func(d *BackendDeclaration) {
			d.Conversations, d.Transcripts, d.Home.Dir = fakeConversations{}, fakeTranscripts{}, ""
		}, ErrDeclarationConversations},
		{"upstream without a key pool", func(d *BackendDeclaration) { d.Upstream.BaseURL = "https://api.example.test" }, ErrDeclarationUpstream},
		{"upstream in clear text", withUpstream("http://api.example.test"), ErrDeclarationUpstream},
		{"upstream with credentials", withUpstream("https://user@api.example.test"), ErrDeclarationUpstream},
		{"upstream with a query", withUpstream("https://api.example.test?x=1"), ErrDeclarationUpstream},
		{"upstream with a fragment", withUpstream("https://api.example.test#x"), ErrDeclarationUpstream},
		{"upstream without a host", withUpstream("https://:443"), ErrDeclarationUpstream},
		{"upstream auth without a base URL", func(d *BackendDeclaration) {
			d.Gateway.Provider, d.Upstream.Auth = "tool", GatewayAuthBearer
		}, ErrDeclarationUpstream},
		{"upstream auth style unknown", func(d *BackendDeclaration) {
			withUpstream("https://api.example.test")(d)
			d.Upstream.Auth = "basic"
		}, ErrDeclarationAuthStyle},
		{"blank unpriced model", func(d *BackendDeclaration) { d.Usage.Unpriced = []string{""} }, ErrDeclarationUnpriced},
		{"alias with a blank tool", func(d *BackendDeclaration) { d.Approval = map[string]string{"": "beta"} }, ErrDeclarationEmptyAlias},
		{"alias naming the same tool", func(d *BackendDeclaration) { d.Approval = map[string]string{"alpha": "alpha"} }, ErrDeclarationAliasIdentical},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			declaration := validDeclaration()
			tt.edit(&declaration)
			if err := declaration.Validate(); !errors.Is(err, tt.wantIs) {
				t.Fatalf("Validate = %v, want %v", err, tt.wantIs)
			}
		})
	}
}

func TestOwnedPathsOfOneRootMayShareANameWithTheOther(t *testing.T) {
	declaration := validDeclaration()
	declaration.Owned = OwnedPaths{Worktree: []string{".tool/settings.json"}, Profile: []string{".tool/settings.json"}}
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

func TestOwnedPathsDeclaredInEachRootPass(t *testing.T) {
	declaration := validDeclaration()
	declaration.Owned = OwnedPaths{
		Worktree: []string{".mcp.json", ".tool/settings.json", ".other/config.toml"},
		Profile:  []string{"settings.json", "NOTES.md"},
	}
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate = %v, want nil", err)
	}
}

func TestProfileEnvSetsHomeAndExtras(t *testing.T) {
	env, err := validDeclaration().ProfileEnv("/srv/profiles/work")
	if err != nil {
		t.Fatalf("ProfileEnv: %v", err)
	}
	if env["TOOL_HOME"] != "/srv/profiles/work" || env["TOOL_LOG"] != "1" || len(env) != 2 {
		t.Fatalf("ProfileEnv = %v, want TOOL_HOME and TOOL_LOG only", env)
	}
}

func TestProfileEnvRefusesBlankDirectoryAndNoHomeVariable(t *testing.T) {
	if _, err := validDeclaration().ProfileEnv(""); !errors.Is(err, ErrProfileHomeEmpty) {
		t.Fatalf("blank directory error = %v, want ErrProfileHomeEmpty", err)
	}
	declaration := validDeclaration()
	declaration.Home.Env = ""
	if _, err := declaration.ProfileEnv("/srv/x"); !errors.Is(err, ErrNoProfileHome) {
		t.Fatalf("no home variable error = %v, want ErrNoProfileHome", err)
	}
}

func TestProfileEnvDoesNotMutateTheDeclaration(t *testing.T) {
	declaration := validDeclaration()
	env, err := declaration.ProfileEnv("/srv/x")
	if err != nil {
		t.Fatalf("ProfileEnv: %v", err)
	}
	env["TOOL_LOG"] = "changed"
	if declaration.Home.Extra["TOOL_LOG"] != "1" {
		t.Fatalf("declaration extras changed to %q", declaration.Home.Extra["TOOL_LOG"])
	}
}

func TestValidRelativePath(t *testing.T) {
	tests := map[string]bool{
		".alpha": true,
		"a/b":    true,
		"":       false,
		"/abs":   false,
		".":      false,
		"..":     false,
		"../x":   false,
		"a/../b": false,
		"a/..":   false,
		"a\\b":   false,
		"a\nb":   false,
	}
	for input, want := range tests {
		if got := validRelativePath(input); got != want {
			t.Errorf("validRelativePath(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestValidEnvName(t *testing.T) {
	tests := map[string]bool{
		"TOOL_HOME": true,
		"tool2":     true,
		"":          false,
		"2TOOL":     false,
		"TOOL-HOME": false,
		"TOOLé":     false,
	}
	for input, want := range tests {
		if got := validEnvName(input); got != want {
			t.Errorf("validEnvName(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestSignedInFromTextReadsTheCommonForms(t *testing.T) {
	tests := map[string]struct {
		output     string
		wantSigned bool
		wantErr    error
	}{
		"logged in":         {output: "Logged in as someone", wantSigned: true},
		"not logged in":     {output: "Not logged in", wantSigned: false},
		"unrecognised text": {output: "something else", wantErr: ErrLoginStatusUnrecognised},
		"empty output":      {output: "", wantErr: ErrLoginStatusUnrecognised},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			signed, err := SignedInFromText([]byte(tt.output))
			if !errors.Is(err, tt.wantErr) || signed != tt.wantSigned {
				t.Fatalf("SignedInFromText(%q) = %v, %v; want %v, %v", tt.output, signed, err, tt.wantSigned, tt.wantErr)
			}
		})
	}
}

func TestDeclarationRefusesABadStatusEnvName(t *testing.T) {
	declaration := validDeclaration()
	declaration.StatusEnvDrop = []string{"BAD-NAME"}
	if err := declaration.Validate(); !errors.Is(err, ErrDeclarationEnvName) {
		t.Fatalf("Validate = %v, want ErrDeclarationEnvName", err)
	}
}

func TestOwnedFilesMayBeMergedOrOverwritten(t *testing.T) {
	declaration := validDeclaration()
	declaration.Owned = OwnedPaths{
		Worktree:    []string{".x/settings.json", "NOTES.md"},
		Merged:      []MergedFile{{Path: ".x/settings.json", Lists: []string{"hooks"}}},
		Overwritten: []string{"NOTES.md"},
		IgnoredDirs: []string{".x"},
	}
	if err := declaration.Validate(); err != nil {
		t.Fatalf("Validate = %v", err)
	}
}
