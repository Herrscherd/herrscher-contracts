package contracts

import (
	"strings"
)

// Setting is one config value a plugin declares it reads.
type Setting struct {
	Key      string
	Env      string
	Help     string
	Required bool
	Default  string
}

// Resolve builds a PluginConfig from declared settings: each Setting's value is read from getenv(Setting.Env), falling back to Default.
func Resolve(settings []Setting, getenv func(string) string) (PluginConfig, error) {
	cfg := PluginConfig{Settings: make(map[string]string, len(settings))}
	var missing []string
	for _, setting := range settings {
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
