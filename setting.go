package contracts

// Setting is one config value a plugin declares it reads. Label and Group are keys of the plugin's catalog a client shows it under, Kind how a client edits it, Choices the values a choice or multi setting takes, Restart that the plugin reads it only when it starts, and Advanced that a client hides it until asked. A [SettingSecret] value is kept by the host's vault and never shown back.
type Setting struct {
	Key      string
	Env      string
	Help     string
	Required bool
	Default  string
	Label    string
	Group    string
	Kind     SettingKind
	Choices  []SettingChoice
	Restart  bool
	Advanced bool
}

// SettingChoice is one value a choice or multi setting takes, and the key of the plugin's catalog that names it.
type SettingChoice struct {
	Value string
	Label string
}

// SettingKind is how a client edits a setting, SettingText being the zero value.
type SettingKind string

// The kinds of settings a client edits.
const (
	SettingText     SettingKind = ""
	SettingURL      SettingKind = "url"
	SettingPath     SettingKind = "path"
	SettingNumber   SettingKind = "number"
	SettingDuration SettingKind = "duration"
	SettingBool     SettingKind = "bool"
	SettingChoose   SettingKind = "choice"
	SettingMulti    SettingKind = "multi"
	SettingSecret   SettingKind = "secret"
)

// SettingKinds lists every kind of setting, in declaration order.
func SettingKinds() []SettingKind {
	return []SettingKind{SettingText, SettingURL, SettingPath, SettingNumber, SettingDuration, SettingBool, SettingChoose, SettingMulti, SettingSecret}
}
