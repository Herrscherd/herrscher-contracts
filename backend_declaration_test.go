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

func TestValidBackendDeclarationPasses(t *testing.T) {
	if err := validDeclaration().Validate(); err != nil {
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
		{"home variable with a dash", func(d *BackendDeclaration) { d.Home.Env = "TOOL-HOME" }, ErrDeclarationEnvName},
		{"home variable starting with a digit", func(d *BackendDeclaration) { d.Home.Env = "1TOOL" }, ErrDeclarationEnvName},
		{"absolute config directory", func(d *BackendDeclaration) { d.Home.Dir = "/etc/tool" }, ErrDeclarationHomeDir},
		{"config directory escaping the home", func(d *BackendDeclaration) { d.Home.Dir = "../tool" }, ErrDeclarationHomeDir},
		{"extra variable that clashes with the home variable", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_HOME": "x"} }, ErrDeclarationDuplicate},
		{"extra value with a newline", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_LOG": "1\n2"} }, ErrDeclarationControlChar},
		{"extra value with a NUL byte", func(d *BackendDeclaration) { d.Home.Extra = map[string]string{"TOOL_LOG": "1\x00x"} }, ErrDeclarationControlChar},
		{"gateway base URL variable with a dash", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW-URL"} }, ErrDeclarationEnvName},
		{"gateway base URL and token sharing a variable", func(d *BackendDeclaration) { d.Gateway = GatewayEnv{BaseURLEnv: "GW", TokenEnv: "GW"} }, ErrDeclarationDuplicate},
		{"blank quota marker", func(d *BackendDeclaration) { d.Quota.Markers = []string{""} }, ErrDeclarationEmptyMarker},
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
