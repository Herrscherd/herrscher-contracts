package contracts_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/Herrscherd/herrscher-contracts"

const (
	layerLanguage = iota
	layerCheck
	layerCatalog
	layerVocabulary
	layerFamily
	layerPlugin
	layerWire
	layerSupport
	layerProgram
)

var (
	errUndeclaredPackage = errors.New("package has no layer: declare it in packageLayers")
	errUpwardImport      = errors.New("import does not go to a lower layer")
)

func packageLayers() map[string]int {
	return map[string]int{
		"i18n/internal/catalogfile": layerLanguage,
		"i18n":                      layerCheck,
		"echotest":                  layerCheck,
		"schema":                    layerCheck,
		"internal/ascii":            layerCheck,
		"internal/connectorword":    layerCheck,
		"internal/controlchar":      layerCheck,
		"internal/envname":          layerCheck,
		"internal/pathtext":         layerCheck,
		"internal/textschema":       layerCheck,
		"internal/weburl":           layerCheck,
		"internal/catalogkeys":      layerCatalog,
		"internal/netport":          layerCatalog,
		"i18n/i18ntest":             layerCatalog,
		".":                         layerVocabulary,
		"backend":                   layerFamily,
		"command":                   layerFamily,
		"connector":                 layerFamily,
		"forge":                     layerFamily,
		"gateway":                   layerFamily,
		"memory":                    layerFamily,
		"ui":                        layerFamily,
		"plugin":                    layerPlugin,
		"protocol":                  layerWire,
		"approvalsock":              layerSupport,
		"connectortest":             layerSupport,
		"forgetest":                 layerSupport,
		"internal/schemagen":        layerSupport,
		"cmd/schemagen":             layerProgram,
		"tools/commentcheck":        layerProgram,
		"tools/importerlag":         layerProgram,
	}
}

func checkImport(layers map[string]int, importer, imported string) error {
	from, declared := layers[importer]
	if !declared {
		return fmt.Errorf("%s: %w", importer, errUndeclaredPackage)
	}
	target, declared := layers[imported]
	if !declared {
		return fmt.Errorf("%s: %w", imported, errUndeclaredPackage)
	}
	if target >= from {
		return fmt.Errorf("%s imports %s: %w", importer, imported, errUpwardImport)
	}
	return nil
}

func ownImports(t *testing.T, specs []*ast.ImportSpec) []string {
	t.Helper()
	var own []string
	for _, spec := range specs {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("read import %s: %v", spec.Path.Value, err)
		}
		if target == modulePath {
			own = append(own, ".")
		} else if inner, inside := strings.CutPrefix(target, modulePath+"/"); inside {
			own = append(own, inner)
		}
	}
	return own
}

func moduleImports(t *testing.T) map[string][]string {
	t.Helper()
	imports := make(map[string][]string)
	err := filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "testdata" || (file != "." && strings.HasPrefix(entry.Name(), "."))) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		importer := path.Dir(filepath.ToSlash(file))
		imports[importer] = append(imports[importer], ownImports(t, parsed.Imports)...)
		return nil
	})
	if err != nil {
		t.Fatalf("read the packages of the module: %v", err)
	}
	return imports
}

func TestPackagesImportOnlyLowerLayers(t *testing.T) {
	layers := packageLayers()
	imports := moduleImports(t)
	for importer, targets := range imports {
		if _, declared := layers[importer]; !declared {
			t.Errorf("%s: %v", importer, errUndeclaredPackage)
			continue
		}
		slices.Sort(targets)
		for _, target := range slices.Compact(targets) {
			if err := checkImport(layers, importer, target); err != nil {
				t.Error(err)
			}
		}
	}
	for declared := range layers {
		if _, exists := imports[declared]; !exists {
			t.Errorf("%s has a layer and no Go file", declared)
		}
	}
}

func TestALayerRefusesItsNeighboursAndUndeclaredPackages(t *testing.T) {
	cases := map[string]struct {
		importer, imported string
		want               error
	}{
		"a family uses the vocabulary":  {"forge", ".", nil},
		"plugin uses a family":          {"plugin", "forge", nil},
		"a family uses its neighbour":   {"connector", "forge", errUpwardImport},
		"the vocabulary uses a family":  {".", "gateway", errUpwardImport},
		"a family uses plugin":          {"ui", "plugin", errUpwardImport},
		"an undeclared package imports": {"extra", ".", errUndeclaredPackage},
		"an undeclared package is used": {"plugin", "extra", errUndeclaredPackage},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if err := checkImport(packageLayers(), tc.importer, tc.imported); !errors.Is(err, tc.want) {
				t.Fatalf("checkImport(%s, %s) = %v, want %v", tc.importer, tc.imported, err, tc.want)
			}
		})
	}
}
