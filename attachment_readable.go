package contracts

import (
	"path/filepath"
	"slices"
	"strings"
)

// ModelReadable reports whether the host hands att to a model: an image, a text file, a PDF, JSON, XML, TOML or YAML.
func ModelReadable(att Attachment) bool {
	if att.ContentType == "" {
		return slices.Contains(readableExtensions(), strings.ToLower(filepath.Ext(att.Filename)))
	}
	kind, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(att.ContentType)), ";")
	kind = strings.TrimSpace(kind)
	return strings.HasPrefix(kind, "image/") || strings.HasPrefix(kind, "text/") || slices.Contains(readableTypes(), kind)
}

func readableTypes() []string {
	return []string{
		"application/pdf", "application/json", "application/xml", "application/toml",
		"application/x-yaml", "application/yaml",
	}
}

func readableExtensions() []string {
	return []string{
		".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".pdf", ".txt", ".md", ".markdown",
		".csv", ".tsv", ".log", ".json", ".yaml", ".yml", ".toml", ".xml",
	}
}
