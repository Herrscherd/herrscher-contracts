package plugin

import (
	"errors"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/ui"
)

func TestValidateUIAcceptsAPluginWithoutUI(t *testing.T) {
	if err := ValidateUI(&Plugin{}); err != nil {
		t.Fatalf("ValidateUI without a ui folder = %v, want nil", err)
	}
	if _, err := LoadUI(&Plugin{}); !errors.Is(err, ui.ErrAbsent) {
		t.Fatalf("LoadUI without a ui folder = %v, want ErrAbsent", err)
	}
}

func TestLoadUIChecksTheFolderAgainstThePluginThatDeclaresIt(t *testing.T) {
	declaration := `{"settings":[{"id":"drive.page","title":"drive.title","settings":["remote"]}]}`
	declaring := func(kind, setting string) *Plugin {
		return &Plugin{
			Manifest: contracts.Manifest{Kind: kind, Config: []contracts.Setting{{Key: setting}}},
			Catalog:  fstest.MapFS{"en.json": {Data: []byte(`[{"id":"drive.title","other":"Drive"}]`)}},
			UI:       fstest.MapFS{ui.DeclarationFile: {Data: []byte(declaration)}},
		}
	}
	bundle, err := LoadUI(declaring("drive", "remote"))
	if err != nil || bundle.Kind != "drive" || len(bundle.Declaration.Settings) != 1 {
		t.Fatalf("LoadUI = %+v, %v, want the drive bundle with its page", bundle, err)
	}
	if err := ValidateUI(declaring("mail", "remote")); !errors.Is(err, ui.ErrID) {
		t.Fatalf("ValidateUI under another kind = %v, want ErrID", err)
	}
	if err := ValidateUI(declaring("drive", "local")); !errors.Is(err, ui.ErrSetting) {
		t.Fatalf("ValidateUI without the setting = %v, want ErrSetting", err)
	}
}
