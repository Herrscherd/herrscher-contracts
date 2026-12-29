package contracts

// ValidateUI checks the ui folder a plugin declares, nil included, wrapping the matching sentinel error when it is refused.
func ValidateUI(plugin *Plugin) error {
	if plugin.UI == nil {
		return nil
	}
	_, err := LoadUI(plugin)
	return err
}

// LoadUI reads and checks the ui folder of a plugin, returning [ErrUIAbsent] when it has none.
func LoadUI(plugin *Plugin) (UIBundle, error) {
	return LoadUISource(&UISource{Kind: plugin.Manifest.Kind, Folder: plugin.UI, Catalog: plugin.Catalog, Settings: plugin.Manifest.Config})
}
