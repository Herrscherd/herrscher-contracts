// Package catalogkeys checks that the texts a plugin declares are keys of its own catalog.
package catalogkeys

import (
	"fmt"
	"io/fs"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Keys is the set of keys a plugin's catalog holds, with the error that reports a text outside it.
type Keys struct {
	catalog *i18n.Catalog
	missing error
}

// Load reads the catalog of source, a nil source holding no key, and keeps missing to report a text that is not one of its keys.
func Load(source fs.FS, missing error) (Keys, error) {
	if source == nil {
		return Keys{missing: missing}, nil
	}
	catalog, err := i18n.NewCatalog(nil, source)
	if err != nil {
		return Keys{}, fmt.Errorf("plugin catalog: %w", err)
	}
	return Keys{catalog: catalog, missing: missing}, nil
}

// Need refuses a text that is empty or not a key of the catalog, naming where it was declared.
func (k Keys) Need(where, key string) error {
	if key == "" || k.catalog == nil || !k.catalog.Has(key) {
		return fmt.Errorf("%s %q: %w", where, key, k.missing)
	}
	return nil
}

// Allow refuses the texts [Keys.Need] refuses, but accepts an empty one.
func (k Keys) Allow(where string, keys ...string) error {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := k.Need(where, key); err != nil {
			return err
		}
	}
	return nil
}
