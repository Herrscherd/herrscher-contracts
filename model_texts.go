package contracts

import (
	"errors"
	"io/fs"
)

// ErrModelText reports a model description or role that is not a key of the plugin's catalog, matched with errors.Is.
var ErrModelText = errors.New("model text is not a key of the plugin's catalog")

// ValidateModelTexts checks that the description and role of each model are keys of the plugin's catalog, wrapping ErrModelText when one is not.
func ValidateModelTexts(catalog fs.FS, models []ModelSpec) error {
	texts, err := newPluginTexts(catalog, ErrModelText)
	if err != nil {
		return err
	}
	for index := range models {
		spec := &models[index]
		if err := texts.allow("model "+spec.ID, spec.Description, spec.Role); err != nil {
			return err
		}
	}
	return nil
}
