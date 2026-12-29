// Command importerlag names the modules that import an older version of this module although a package they import has changed since.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const modulePath = "github.com/Herrscherd/herrscher-contracts"

const (
	exitCurrent = 0
	exitBehind  = 1
	exitUsage   = 2
	exitIOError = 74
)

const (
	rootPackage    = "."
	catalogsFolder = "locales"
	minArguments   = 2
)

var (
	errUsage      = errors.New("give the contracts checkout, then at least one importer checkout")
	errNoVersion  = errors.New("the contracts checkout has no version tag")
	errNotRequire = errors.New("the module does not require " + modulePath)
)

var pseudoVersion = regexp.MustCompile(`[-.]\d{14}-([0-9a-f]{12})$`)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) < minArguments {
		return fail(stderr, errUsage, exitUsage)
	}
	late, err := lateImporters(ctx, args[0], args[1:])
	if err != nil {
		return fail(stderr, err, exitIOError)
	}
	if len(late) == 0 {
		return exitCurrent
	}
	if _, err := fmt.Fprintln(stdout, strings.Join(late, "\n")); err != nil {
		return fail(stderr, err, exitIOError)
	}
	return exitBehind
}

func fail(stderr io.Writer, err error, code int) int {
	if _, writeErr := fmt.Fprintf(stderr, "importerlag: %v\n", err); writeErr != nil {
		return exitIOError
	}
	return code
}

func lateImporters(ctx context.Context, contracts string, importers []string) ([]string, error) {
	latest, err := latestVersion(ctx, contracts)
	if err != nil {
		return nil, err
	}
	var late []string
	for _, importer := range importers {
		required, err := requiredVersion(ctx, importer)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", importer, err)
		}
		current, err := reached(ctx, contracts, required, latest)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", importer, err)
		}
		if current {
			continue
		}
		changed, err := changedPackages(ctx, contracts, required, latest)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", importer, err)
		}
		imported, err := importedPackages(importer)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", importer, err)
		}
		maps.DeleteFunc(imported, func(name string, _ bool) bool { return !changed[name] })
		if len(imported) > 0 {
			packages := strings.Join(slices.Sorted(maps.Keys(imported)), ", ")
			late = append(late, fmt.Sprintf("%s requires %s, the latest is %s, and these packages it imports have changed: %s", filepath.Base(importer), required, latest, packages))
		}
	}
	return late, nil
}

func output(ctx context.Context, dir, name string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	out, err := command.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", fmt.Errorf("%s %s: %w: %s", name, args[0], err, strings.TrimSpace(string(failed.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func latestVersion(ctx context.Context, contracts string) (string, error) {
	tags, err := output(ctx, contracts, "git", "tag", "--list", "v*", "--sort=-v:refname")
	if err != nil {
		return "", err
	}
	for tag := range strings.Lines(tags) {
		if tag = strings.TrimSpace(tag); !strings.Contains(tag, "-") {
			return tag, nil
		}
	}
	return "", errNoVersion
}

func reached(ctx context.Context, contracts, required, latest string) (bool, error) {
	missing, err := output(ctx, contracts, "git", "rev-list", "--count", revision(required)+".."+latest, "--")
	return missing == "0", err
}

func requiredVersion(ctx context.Context, importer string) (string, error) {
	text, err := output(ctx, importer, "go", "mod", "edit", "-json")
	if err != nil {
		return "", err
	}
	var module struct {
		Require []struct {
			Path    string `json:"Path"`
			Version string `json:"Version"`
		} `json:"Require"`
	}
	if err := json.Unmarshal([]byte(text), &module); err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	for _, required := range module.Require {
		if required.Path == modulePath {
			return required.Version, nil
		}
	}
	return "", errNotRequire
}

func changedPackages(ctx context.Context, contracts, from, to string) (map[string]bool, error) {
	files, err := output(ctx, contracts, "git", "diff", "--name-only", "--no-renames", revision(from), to)
	if err != nil {
		return nil, err
	}
	changed := make(map[string]bool)
	for file := range strings.Lines(files) {
		file = strings.TrimSpace(file)
		if folder, counts := changedPackage(file); counts {
			changed[folder] = true
		}
	}
	return changed, nil
}

func changedPackage(file string) (string, bool) {
	folder := path.Dir(file)
	switch extension := path.Ext(file); {
	case strings.HasSuffix(file, "_test.go"), extension == ".md":
		return "", false
	case folder == catalogsFolder:
		return rootPackage, true
	default:
		return folder, folder != rootPackage || extension == ".go"
	}
}

func revision(version string) string {
	if commit := pseudoVersion.FindStringSubmatch(version); commit != nil {
		return commit[1]
	}
	return version
}

func importedPackages(importer string) (map[string]bool, error) {
	imported := make(map[string]bool)
	files := token.NewFileSet()
	err := filepath.WalkDir(importer, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return skipOtherModule(importer, name)
		}
		if filepath.Ext(name) != ".go" {
			return nil
		}
		return addImports(imported, files, name)
	})
	return imported, err
}

func addImports(imported map[string]bool, files *token.FileSet, name string) error {
	file, err := parser.ParseFile(files, name, nil, parser.ImportsOnly)
	if err != nil {
		return fmt.Errorf("read the imports of %s: %w", name, err)
	}
	for _, spec := range file.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return fmt.Errorf("read the imports of %s: %w", name, err)
		}
		if target == modulePath {
			imported[rootPackage] = true
		} else if inside, ok := strings.CutPrefix(target, modulePath+"/"); ok {
			imported[inside] = true
		}
	}
	return nil
}

func skipOtherModule(importer, folder string) error {
	if folder == importer {
		return nil
	}
	if base := filepath.Base(folder); base == "testdata" || base == "vendor" || base == "node_modules" || strings.HasPrefix(base, ".") {
		return filepath.SkipDir
	}
	switch _, err := os.Stat(filepath.Join(folder, "go.mod")); {
	case err == nil:
		return filepath.SkipDir
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return fmt.Errorf("look for a nested module: %w", err)
	}
}
