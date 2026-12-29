package plugin

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/internal/catalogkeys"
)

// Errors returned by ValidateSettings, matched with errors.Is.
var (
	ErrSettingKind     = errors.New("setting kind is not one of the kinds a client edits")
	ErrSettingChoices  = errors.New("setting choices are missing, repeated or set on a setting that is not a choice")
	ErrSettingText     = errors.New("setting text is not a key of the plugin's catalog")
	ErrSettingDefault  = errors.New("setting default is not one of its choices, or is set on a secret")
	ErrSettingRepeated = errors.New("setting key declared twice")
)

// ValidateSettings checks how a plugin describes its settings to a client, wrapping the matching sentinel error when one is refused.
func ValidateSettings(plugin *Plugin) error {
	texts, err := catalogkeys.Load(plugin.Catalog, ErrSettingText)
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(plugin.Manifest.Config))
	for index := range plugin.Manifest.Config {
		setting := &plugin.Manifest.Config[index]
		if seen[setting.Key] {
			return fmt.Errorf("setting %q: %w", setting.Key, ErrSettingRepeated)
		}
		seen[setting.Key] = true
		if err := validateSetting(setting, texts); err != nil {
			return fmt.Errorf("setting %q: %w", setting.Key, err)
		}
	}
	return nil
}

func validateSetting(setting *contracts.Setting, texts catalogkeys.Keys) error {
	if !slices.Contains(contracts.SettingKinds(), setting.Kind) {
		return ErrSettingKind
	}
	if err := texts.Allow("setting", setting.Label, setting.Group); err != nil {
		return err
	}
	chooses := setting.Kind == contracts.SettingChoose || setting.Kind == contracts.SettingMulti
	if chooses != (len(setting.Choices) > 0) {
		return ErrSettingChoices
	}
	values := make([]string, 0, len(setting.Choices))
	for _, choice := range setting.Choices {
		if choice.Value == "" || slices.Contains(values, choice.Value) {
			return ErrSettingChoices
		}
		if err := texts.Need("choice "+choice.Value, choice.Label); err != nil {
			return err
		}
		values = append(values, choice.Value)
	}
	if setting.Kind == contracts.SettingSecret && setting.Default != "" {
		return ErrSettingDefault
	}
	if setting.Kind == contracts.SettingChoose && setting.Default != "" && !slices.Contains(values, setting.Default) {
		return ErrSettingDefault
	}
	return nil
}

// Resolve builds a PluginConfig from declared settings: each Setting's value is read from getenv(Setting.Env), falling back to Default.
func Resolve(settings []contracts.Setting, getenv func(string) string) (contracts.PluginConfig, error) {
	cfg := contracts.PluginConfig{Settings: make(map[string]string, len(settings))}
	var missing []string
	for index := range settings {
		setting := &settings[index]
		value := ""
		if setting.Env != "" {
			value = getenv(setting.Env)
		}
		if value == "" {
			value = setting.Default
		}
		if value == "" && setting.Required {
			if setting.Env != "" {
				missing = append(missing, setting.Key+" (set "+setting.Env+")")
			} else {
				missing = append(missing, setting.Key)
			}
			continue
		}
		cfg.Settings[setting.Key] = value
	}
	if len(missing) > 0 {
		return cfg, &MissingSettingsError{Missing: missing}
	}
	return cfg, nil
}

// MissingSettingsError reports the required settings that [Resolve] found empty.
type MissingSettingsError struct {
	Missing []string
}

// Error lists the missing settings in one line.
func (e *MissingSettingsError) Error() string {
	return "missing required config: " + strings.Join(e.Missing, ", ")
}
