package contracts

import (
	"encoding/json"
	"errors"
	"testing"
	"testing/fstest"
)

func settingsPlugin(t *testing.T, config ...Setting) *Plugin {
	t.Helper()
	messages := []map[string]string{{"id": "mode.label", "other": "mode"}, {"id": "mode.copy", "other": "copy"}, {"id": "mode.sync", "other": "sync"}}
	data, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("encode catalog: %v", err)
	}
	return &Plugin{Manifest: Manifest{Kind: "drive", Config: config}, Catalog: fstest.MapFS{"en.json": {Data: data}, "fr.json": {Data: data}}}
}

func modeSetting() Setting {
	return Setting{
		Key: "mode", Label: "mode.label", Kind: SettingChoose, Default: "copy",
		Choices: []SettingChoice{{Value: "copy", Label: "mode.copy"}, {Value: "sync", Label: "mode.sync"}},
	}
}

func TestValidateSettingsAcceptsDescribedAndBareSettings(t *testing.T) {
	plugin := settingsPlugin(t, modeSetting(), Setting{Key: "token", Kind: SettingSecret}, Setting{Key: "plain", Env: "DRIVE_PLAIN"})
	if err := ValidateSettings(plugin); err != nil {
		t.Fatalf("ValidateSettings = %v, want nil", err)
	}
	if err := ValidateSettings(&Plugin{}); err != nil {
		t.Fatalf("ValidateSettings without settings = %v, want nil", err)
	}
}

func TestValidateSettingsRefusesEachBrokenPart(t *testing.T) {
	cases := map[string]struct {
		breaks func(*Setting)
		want   error
	}{
		"unknown kind":           {func(s *Setting) { s.Kind = "color" }, ErrSettingKind},
		"label of no catalog":    {func(s *Setting) { s.Label = "mode.nope" }, ErrSettingText},
		"group of no catalog":    {func(s *Setting) { s.Group = "mode.nope" }, ErrSettingText},
		"choice without choices": {func(s *Setting) { s.Choices = nil }, ErrSettingChoices},
		"multi without choices":  {func(s *Setting) { s.Kind, s.Choices, s.Default = SettingMulti, nil, "" }, ErrSettingChoices},
		"choices on a text":      {func(s *Setting) { s.Kind = SettingText }, ErrSettingChoices},
		"choice repeated":        {func(s *Setting) { s.Choices[1].Value = "copy" }, ErrSettingChoices},
		"choice without a value": {func(s *Setting) { s.Choices[0].Value = "" }, ErrSettingChoices},
		"choice label unknown":   {func(s *Setting) { s.Choices[0].Label = "mode.nope" }, ErrSettingText},
		"default not a choice":   {func(s *Setting) { s.Default = "move" }, ErrSettingDefault},
		"secret with a default":  {func(s *Setting) { s.Kind, s.Choices, s.Default = SettingSecret, nil, "hunter2" }, ErrSettingDefault},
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
