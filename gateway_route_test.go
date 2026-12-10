package contracts

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGatewayPreparationEnvTakesPrecedenceOverTheProfile(t *testing.T) {
	profile := map[string]string{"ALPHA_HOME": "/profile", "KEEP": "yes"}
	applied, err := ApplyGatewayPreparation(t.TempDir(), GatewayPreparation{Env: map[string]string{"ALPHA_HOME": "/session/alpha"}}, profile)
	if err != nil {
		t.Fatalf("ApplyGatewayPreparation: %v", err)
	}
	if applied["ALPHA_HOME"] != "/session/alpha" || applied["KEEP"] != "yes" {
		t.Fatalf("applied = %v, want the route's home over the profile's and the other variables kept", applied)
	}
	if profile["ALPHA_HOME"] != "/profile" {
		t.Fatalf("profile env changed to %q", profile["ALPHA_HOME"])
	}
}

func TestGatewayPreparationWritesItsFilesUnderTheSession(t *testing.T) {
	session := t.TempDir()
	_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{"alpha/config.toml": "model = 1"}}, nil)
	if err != nil {
		t.Fatalf("ApplyGatewayPreparation: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(session, "alpha", "config.toml"))
	if err != nil || string(raw) != "model = 1" {
		t.Fatalf("config = %q, %v, want the prepared content under the session", raw, err)
	}
}

func TestGatewayPreparationRefusesAPathOutsideTheSessionAndWritesNothing(t *testing.T) {
	parent := t.TempDir()
	session := filepath.Join(parent, "session")
	files := map[string]string{"ok.toml": "a", "../escape.toml": "b"}
	_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: files}, nil)
	if !errors.Is(err, ErrGatewayPreparationPath) {
		t.Fatalf("err = %v, want ErrGatewayPreparationPath", err)
	}
	if _, statErr := os.Stat(filepath.Join(session, "ok.toml")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a valid file was written although another path was refused: %v", statErr)
	}
}

func TestGatewayPreparationRefusesAnAbsoluteOrBackslashPath(t *testing.T) {
	for _, relative := range []string{"/etc/config.toml", `alpha\config.toml`} {
		_, err := ApplyGatewayPreparation(t.TempDir(), GatewayPreparation{Files: map[string]string{relative: "x"}}, nil)
		if !errors.Is(err, ErrGatewayPreparationPath) {
			t.Fatalf("path %q: err = %v, want ErrGatewayPreparationPath", relative, err)
		}
	}
}

func TestGatewayPreparationRefusesAnEmptySessionDirectory(t *testing.T) {
	_, err := ApplyGatewayPreparation("", GatewayPreparation{}, nil)
	if !errors.Is(err, ErrGatewayPreparationDir) {
		t.Fatalf("err = %v, want ErrGatewayPreparationDir", err)
	}
}
