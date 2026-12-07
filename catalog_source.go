package contracts

import "io/fs"

// CatalogSource is the instance-side form of Plugin.Catalog.
type CatalogSource interface {
	Catalog() fs.FS
}
