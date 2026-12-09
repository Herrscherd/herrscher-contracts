package contracts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	gatewayDirMode  = 0o700
	gatewayFileMode = 0o600
)

// ErrGatewayPreparationDir reports a gateway route applied with no session folder to write its files under.
var ErrGatewayPreparationDir = errors.New("gateway session directory is empty")

// ErrGatewayPreparationPath reports a file a gateway route asks to write outside the session folder.
var ErrGatewayPreparationPath = errors.New("gateway file path escapes the session directory")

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

// ApplyGatewayPreparation checks every file path of the preparation, writes the files under sessionDir and returns env with the preparation's variables set over it. Nothing is written when a path refuses the session folder.
func ApplyGatewayPreparation(sessionDir string, preparation GatewayPreparation, env map[string]string) (map[string]string, error) {
	if sessionDir == "" {
		return nil, ErrGatewayPreparationDir
	}
	for relative := range preparation.Files {
		if !validRelativePath(relative) {
			return nil, fmt.Errorf("%w: %q", ErrGatewayPreparationPath, relative)
		}
	}
	for relative, content := range preparation.Files {
		target := filepath.Join(sessionDir, relative)
		if err := os.MkdirAll(filepath.Dir(target), gatewayDirMode); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, []byte(content), gatewayFileMode); err != nil {
			return nil, err
		}
	}
	applied := make(map[string]string, len(env)+len(preparation.Env))
	for name, value := range env {
		applied[name] = value
	}
	for name, value := range preparation.Env {
		applied[name] = value
	}
	return applied, nil
}
