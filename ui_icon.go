package contracts

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

// ErrUIIconFile reports an icon file of a plugin a client may not draw: a name that is not lowercase letters, digits and hyphens ending in .svg, a file too large, a folder of more than 128 icons, or an SVG that runs code, loads anything or holds an element outside the shapes of an icon.
var ErrUIIconFile = errors.New("ui icon file is not a plain SVG icon")

const (
	iconExtension     = ".svg"
	uiMaxIcons        = 128
	uiMaxIconBytes    = 32 << 10
	svgNamespace      = "http://www.w3.org/2000/svg"
	xlinkNamespace    = "http://www.w3.org/1999/xlink"
	xmlNamespace      = "http://www.w3.org/XML/1998/namespace"
	xmlnsAttribute    = "xmlns"
	localFragmentURL  = "url(#"
	anyURLFunction    = "url("
	localFragmentHref = "#"
)

func knownIconElement(name string) bool {
	switch name {
	case "svg", "g", "path", "circle", "ellipse", "line", "polyline", "polygon", "rect",
		"defs", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "symbol", "use", "title", "desc":
		return true
	}
	return false
}

func readUIIcons(folder fs.FS) (map[string]string, error) {
	entries, err := iconEntries(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return make(map[string]string), nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", UIIconDir, err)
	}
	if len(entries) > uiMaxIcons {
		return nil, fmt.Errorf("%s holds more than %d icons: %w", UIIconDir, uiMaxIcons, ErrUIIconFile)
	}
	icons := make(map[string]string, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		stem, isSVG := strings.CutSuffix(name, iconExtension)
		if !entry.Type().IsRegular() || !isSVG || len(name) > uiMaxIconNameLength || !validUIName(stem, "-") {
			return nil, fmt.Errorf("icon %q: %w", name, ErrUIIconFile)
		}
		data, err := readCapped(folder, path.Join(UIIconDir, name), uiMaxIconBytes)
		if errors.Is(err, ErrUITooLarge) {
			return nil, fmt.Errorf("icon %q: %w", name, ErrUIIconFile)
		}
		if err != nil {
			return nil, err
		}
		if err := checkIcon(data); err != nil {
			return nil, fmt.Errorf("icon %q: %w", name, err)
		}
		icons[name] = string(data)
	}
	return icons, nil
}

func iconEntries(folder fs.FS) ([]fs.DirEntry, error) {
	dir, err := folder.Open(UIIconDir)
	if err != nil {
		return nil, err
	}
	entries, readErr := readAtMostIcons(dir)
	if err := errors.Join(readErr, dir.Close()); err != nil {
		return nil, err
	}
	return entries, nil
}

func readAtMostIcons(dir fs.File) ([]fs.DirEntry, error) {
	reader, ok := dir.(fs.ReadDirFile)
	if !ok {
		return nil, fmt.Errorf("%s: %w", UIIconDir, ErrUIIconFile)
	}
	entries, err := reader.ReadDir(uiMaxIcons + 1)
	if errors.Is(err, io.EOF) {
		return entries, nil
	}
	return entries, err
}

func checkIcon(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	var walk iconWalk
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && walk.roots == 1 {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: %w", ErrUIIconFile, err)
		}
		if err := walk.step(token); err != nil {
			return errors.Join(ErrUIIconFile, err)
		}
	}
}

type iconWalk struct {
	depth int
	roots int
}

func (w *iconWalk) step(token xml.Token) error {
	switch element := token.(type) {
	case xml.StartElement:
		root := w.depth == 0
		if root {
			w.roots++
		}
		w.depth++
		if w.roots > 1 {
			return ErrUIIconFile
		}
		return checkIconElement(element, root)
	case xml.EndElement:
		w.depth--
	case xml.ProcInst:
		if element.Target != "xml" {
			return ErrUIIconFile
		}
	case xml.Directive:
		return ErrUIIconFile
	case xml.CharData, xml.Comment:
	}
	return nil
}

func checkIconElement(element xml.StartElement, root bool) error {
	if element.Name.Space != svgNamespace && element.Name.Space != "" {
		return ErrUIIconFile
	}
	if !knownIconElement(element.Name.Local) || root != (element.Name.Local == "svg") {
		return ErrUIIconFile
	}
	for _, attribute := range element.Attr {
		if !iconAttributeAllowed(attribute) {
			return fmt.Errorf("attribute %q: %w", attribute.Name.Local, ErrUIIconFile)
		}
	}
	return nil
}

func iconAttributeAllowed(attribute xml.Attr) bool {
	if strings.ContainsRune(attribute.Value, '\\') {
		return false
	}
	local := strings.ToLower(attribute.Name.Local)
	value := strings.ToLower(strings.Join(strings.Fields(attribute.Value), ""))
	switch {
	case attribute.Name.Space == xmlnsAttribute || (attribute.Name.Space == "" && local == xmlnsAttribute):
		return attribute.Value == svgNamespace || attribute.Value == xlinkNamespace
	case attribute.Name.Space == xmlNamespace:
		return local == "space" || local == "lang"
	case attribute.Name.Space != "" && attribute.Name.Space != xlinkNamespace:
		return false
	case strings.HasPrefix(local, "on"), local == "style":
		return false
	case local == "href":
		return strings.HasPrefix(attribute.Value, localFragmentHref)
	}
	return !strings.Contains(strings.ReplaceAll(value, localFragmentURL, ""), anyURLFunction) && !strings.Contains(value, "javascript:")
}
