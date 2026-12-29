package contracts

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/Herrscherd/herrscher-contracts/internal/controlchar"
	"github.com/Herrscherd/herrscher-contracts/internal/envname"
)

const (
	gatewayDirMode       = 0o700
	gatewayFileMode      = 0o600
	gatewayStagingSuffix = ".staging"
	envPath              = "PATH"
)

// ErrGatewayPreparationDir reports a gateway route applied with no session folder to write its files under.
var ErrGatewayPreparationDir = errors.New("gateway session directory is empty")

// ErrGatewayPreparationPath reports a file a gateway route asks to write outside the session folder, or under a path that is not clean.
var ErrGatewayPreparationPath = errors.New("gateway file path escapes the session directory")

// ErrGatewayPreparationEnv reports a variable a gateway route sets with a name the environment does not accept, a control character in its value, or the PATH name.
var ErrGatewayPreparationEnv = errors.New("gateway variable name or value is not allowed")

// GatewayPreparer is implemented by a backend whose CLI needs files as well as variables to reach a gateway, such as a configuration file that names the gateway. It runs only for a session routed through the gateway.
type GatewayPreparer interface {
	PrepareGateway(ctx context.Context, route GatewayRoute) (GatewayPreparation, error)
}

// GatewayRoute is what the host gives a backend to prepare a gateway route: the gateway's base URL and token, and the session folder the route may write under.
type GatewayRoute struct {
	BaseURL    string
	Token      string
	SessionDir string
}

// GatewayPreparation is what a gateway route needs from the host: variables that take precedence over the profile's, and files to write under the session folder, keyed by their relative path.
type GatewayPreparation struct {
	Env   map[string]string
	Files map[string]string
}

// ApplyGatewayPreparation checks the preparation, writes its files under sessionDir through an os.Root that refuses any link leading out of it, and returns env with the preparation's variables set over it. Nothing is left behind when a file cannot be written.
func ApplyGatewayPreparation(sessionDir string, preparation GatewayPreparation, env map[string]string) (map[string]string, error) {
	if sessionDir == "" {
		return nil, ErrGatewayPreparationDir
	}
	if err := checkGatewayPreparation(preparation); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(sessionDir)
	if err != nil {
		return nil, err
	}
	if err := writeGatewayFiles(root, preparation.Files); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	if err := root.Close(); err != nil {
		return nil, err
	}
	return overlayGatewayEnv(env, preparation.Env), nil
}

func checkGatewayPreparation(preparation GatewayPreparation) error {
	for relative := range preparation.Files {
		if !validRelativePath(relative) || path.Clean(relative) != relative {
			return fmt.Errorf("%w: %q", ErrGatewayPreparationPath, relative)
		}
	}
	for name, value := range preparation.Env {
		if !envname.Valid(name) || name == envPath || controlchar.In(value) {
			return fmt.Errorf("%w: %q", ErrGatewayPreparationEnv, name)
		}
	}
	return nil
}

func writeGatewayFiles(root *os.Root, files map[string]string) error {
	var created []string
	for _, relative := range slices.Sorted(maps.Keys(files)) {
		created = append(created, relative)
		if err := writeGatewayFile(root, relative, files[relative]); err != nil {
			return errors.Join(err, removeGatewayFiles(root, created))
		}
	}
	return nil
}

func writeGatewayFile(root *os.Root, relative, content string) error {
	if err := root.MkdirAll(filepath.Dir(relative), gatewayDirMode); err != nil {
		return err
	}
	if err := refuseNonRegular(root, relative); err != nil {
		return err
	}
	staged := relative + gatewayStagingSuffix
	if err := root.Remove(staged); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := writeStagedFile(root, staged, content); err != nil {
		return errors.Join(err, root.Remove(staged))
	}
	return root.Rename(staged, relative)
}

func refuseNonRegular(root *os.Root, relative string) error {
	info, err := root.Lstat(relative)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w", relative, ErrGatewayPreparationPath)
	}
	return nil
}

func writeStagedFile(root *os.Root, staged, content string) error {
	file, err := root.OpenFile(staged, os.O_WRONLY|os.O_CREATE|os.O_EXCL, gatewayFileMode)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(content); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}

func removeGatewayFiles(root *os.Root, relatives []string) error {
	var errs []error
	for _, relative := range relatives {
		if err := root.Remove(relative); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func overlayGatewayEnv(env, overrides map[string]string) map[string]string {
	applied := make(map[string]string, len(env)+len(overrides))
	maps.Copy(applied, env)
	maps.Copy(applied, overrides)
	return applied
}
