package contracts

// PluginConfig is the neutral settings bag a factory receives at startup.
type PluginConfig struct{ Settings map[string]string }

// Get returns a setting (empty if absent), nil-map safe.
func (c PluginConfig) Get(key string) string {
	if c.Settings == nil {
		return ""
	}
	return c.Settings[key]
}
