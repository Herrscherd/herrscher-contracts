package plugin

import (
	"encoding/json"
	"errors"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func settingsPlugin(t *testing.T, config ...contracts.Setting) *Plugin {
	t.Helper()
	messages := []map[string]string{{"id": "mode.label", "other": "mode"}, {"id": "mode.copy", "other": "copy"}, {"id": "mode.sync", "other": "sync"}}
	data, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("encode catalog: %v", err)
	}
	return &Plugin{Manifest: contracts.Manifest{Kind: "drive", Config: config}, Catalog: fstest.MapFS{"en.json": {Data: data}, "fr.json": {Data: data}}}
}

func modeSetting() contracts.Setting {
	return contracts.Setting{
		Key: "mode", Label: "mode.label", Kind: contracts.SettingChoose, Default: "copy",
		Choices: []contracts.SettingChoice{{Value: "copy", Label: "mode.copy"}, {Value: "sync", Label: "mode.sync"}},
	}
}

func TestValidateSettingsAcceptsDescribedAndBareSettings(t *testing.T) {
	plugin := settingsPlugin(t, modeSetting(), contracts.Setting{Key: "token", Kind: contracts.SettingSecret}, contracts.Setting{Key: "plain", Env: "DRIVE_PLAIN"})
	if err := ValidateSettings(plugin); err != nil {
		t.Fatalf("ValidateSettings = %v, want nil", err)
	}
	if err := ValidateSettings(&Plugin{}); err != nil {
		t.Fatalf("ValidateSettings without settings = %v, want nil", err)
	}
}

func TestValidateSettingsRefusesEachBrokenPart(t *testing.T) {
	cases := map[string]struct {
		breaks func(*contracts.Setting)
		want   error
	}{
		"unknown kind":           {func(s *contracts.Setting) { s.Kind = "color" }, ErrSettingKind},
		"label of no catalog":    {func(s *contracts.Setting) { s.Label = "mode.nope" }, ErrSettingText},
		"group of no catalog":    {func(s *contracts.Setting) { s.Group = "mode.nope" }, ErrSettingText},
		"choice without choices": {func(s *contracts.Setting) { s.Choices = nil }, ErrSettingChoices},
		"multi without choices":  {func(s *contracts.Setting) { s.Kind, s.Choices, s.Default = contracts.SettingMulti, nil, "" }, ErrSettingChoices},
		"choices on a text":      {func(s *contracts.Setting) { s.Kind = contracts.SettingText }, ErrSettingChoices},
		"choice repeated":        {func(s *contracts.Setting) { s.Choices[1].Value = "copy" }, ErrSettingChoices},
		"choice without a value": {func(s *contracts.Setting) { s.Choices[0].Value = "" }, ErrSettingChoices},
		"choice label unknown":   {func(s *contracts.Setting) { s.Choices[0].Label = "mode.nope" }, ErrSettingText},
		"default not a choice":   {func(s *contracts.Setting) { s.Default = "move" }, ErrSettingDefault},
		"secret with a default":  {func(s *contracts.Setting) { s.Kind, s.Choices, s.Default = contracts.SettingSecret, nil, "hunter2" }, ErrSettingDefault},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			setting := modeSetting()
			tc.breaks(&setting)
			if err := ValidateSettings(settingsPlugin(t, setting)); !errors.Is(err, tc.want) {
				t.Fatalf("ValidateSettings = %v, want %v", err, tc.want)
			}
		})
	}
	if err := ValidateSettings(settingsPlugin(t, modeSetting(), modeSetting())); !errors.Is(err, ErrSettingRepeated) {
		t.Fatalf("ValidateSettings with a key twice = %v, want ErrSettingRepeated", err)
	}
}
