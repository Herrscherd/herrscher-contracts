package plugin

import (
	"errors"
	"io/fs"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/internal/catalogkeys"
)

// ErrModelText reports a model description or role that is not a key of the plugin's catalog, matched with errors.Is.
var ErrModelText = errors.New("model text is not a key of the plugin's catalog")

// ValidateModelTexts checks that the description and role of each model are keys of the plugin's catalog, wrapping ErrModelText when one is not.
func ValidateModelTexts(catalog fs.FS, models []contracts.ModelSpec) error {
	texts, err := catalogkeys.Load(catalog, ErrModelText)
	if err != nil {
		return err
	}
	for index := range models {
		spec := &models[index]
		if err := texts.Allow("model "+spec.ID, spec.Description, spec.Role); err != nil {
			return err
		}
	}
	return nil
}
