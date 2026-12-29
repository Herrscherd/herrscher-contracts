package plugin

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func setupCatalogFS() fstest.MapFS {
	messages := []byte(`[{"id":"tree.about","other":"a tree"},{"id":"tree.label","other":"label"}]`)
	return fstest.MapFS{"en.json": {Data: messages}, "fr.json": {Data: messages}}
}

func passingCheck(context.Context, SetupProbe) SetupResult { return SetupResult{State: SetupSignedIn} }

func setupPlugin() *Plugin {
	return &Plugin{
		Catalog:     setupCatalogFS(),
		Declaration: &contracts.BackendDeclaration{Login: contracts.LoginDeclaration{Command: []string{"tree", "login"}, Form: contracts.LoginBrowser}},
		Setup: &SetupDeclaration{
			Module: "example.com/tree",
			About:  "tree.about",
			Trial:  func(prompt string) []string { return []string{"tree", "--ask=" + prompt} },
			Screen: &SetupScreen{Modes: []SetupMode{
				{Form: contracts.LoginBrowser, Label: "tree.label", Check: SetupCheck{Run: passingCheck}},
				{
					Form:   contracts.LoginKey,
					Fields: []SetupField{{Key: "key", Env: "TREE_KEY", Secret: true}, {Key: "lent"}},
					Check:  SetupCheck{Reads: []string{"key", "lent"}, Run: passingCheck},
				},
			}},
		},
	}
}

func TestValidateSetupAcceptsACompleteDeclarationAndNone(t *testing.T) {
	if err := ValidateSetup(setupPlugin()); err != nil {
		t.Fatalf("ValidateSetup = %v, want nil", err)
	}
	if err := ValidateSetup(&Plugin{}); err != nil {
		t.Fatalf("ValidateSetup without a setup = %v, want nil", err)
	}
}

func TestValidateSetupRefusesEachBrokenPart(t *testing.T) {
	screen := func(plugin *Plugin) *SetupScreen { return plugin.Setup.Screen }
	field := func(plugin *Plugin) *SetupField { return &screen(plugin).Modes[1].Fields[0] }
	cases := map[string]struct {
		breaks func(*Plugin)
		want   error
	}{
		"no module":                  {func(p *Plugin) { p.Setup.Module = "" }, ErrSetupModule},
		"module read as a flag":      {func(p *Plugin) { p.Setup.Module = "-x" }, ErrSetupModule},
		"module closing its import":  {func(p *Plugin) { p.Setup.Module = `a"b` }, ErrSetupModule},
		"module on two lines":        {func(p *Plugin) { p.Setup.Module = "a\nb" }, ErrSetupModule},
		"no description":             {func(p *Plugin) { p.Setup.About = "" }, ErrSetupText},
		"text of no catalog":         {func(p *Plugin) { p.Catalog = nil }, ErrSetupText},
		"text of another catalog":    {func(p *Plugin) { screen(p).Intro = "cli.setup.title" }, ErrSetupText},
		"trial without the prompt":   {func(p *Plugin) { p.Setup.Trial = func(string) []string { return []string{"tree"} } }, ErrSetupTrial},
		"trial running the prompt":   {func(p *Plugin) { p.Setup.Trial = func(prompt string) []string { return []string{prompt} } }, ErrSetupTrial},
		"no mode":                    {func(p *Plugin) { screen(p).Modes = nil }, ErrSetupScreen},
		"unknown form":               {func(p *Plugin) { screen(p).Modes[0].Form = "smoke" }, ErrSetupForm},
		"mode to pick, unnamed":      {func(p *Plugin) { screen(p).Modes[0].Label = "" }, ErrSetupText},
		"check without a button":     {func(p *Plugin) { screen(p).Modes[0].Form = "" }, ErrSetupText},
		"sign in without a command":  {func(p *Plugin) { p.Declaration = nil }, ErrSetupLogin},
		"sign in without a check":    {func(p *Plugin) { screen(p).Modes[0].Check.Run = nil }, ErrSetupLogin},
		"field without a key":        {func(p *Plugin) { field(p).Key = "" }, ErrSetupField},
		"field without a label":      {func(p *Plugin) { screen(p).Modes[1].Form = "" }, ErrSetupText},
		"field hint of no catalog":   {func(p *Plugin) { field(p).Hint = "nope" }, ErrSetupText},
		"field with a bad variable":  {func(p *Plugin) { field(p).Env = "TREE KEY" }, ErrSetupEnv},
		"two fields of one key":      {func(p *Plugin) { field(p).Key = "lent" }, ErrSetupRepeated},
		"two fields of one variable": {func(p *Plugin) { screen(p).Modes[1].Fields[1].Env = "TREE_KEY" }, ErrSetupRepeated},
		"secret shown as a state":    {func(p *Plugin) { field(p).Summary = true }, ErrSetupSummary},
		"check of an unknown field":  {func(p *Plugin) { screen(p).Modes[1].Check.Reads = []string{"other"} }, ErrSetupReads},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			plugin := setupPlugin()
			tc.breaks(plugin)
			if err := ValidateSetup(plugin); !errors.Is(err, tc.want) {
				t.Fatalf("ValidateSetup = %v, want %v", err, tc.want)
			}
		})
	}
}
