package contracts

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestGatewayPreparationRefusesAFileLinkedOutOfTheSession(t *testing.T) {
	session, outside := t.TempDir(), t.TempDir()
	victim := filepath.Join(outside, "victim.toml")
	if err := os.WriteFile(victim, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, victim, filepath.Join(session, "config.toml"))

	_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{"config.toml": "token=SECRET"}}, nil)
	if err == nil {
		t.Fatal("a file that links out of the session was written")
	}
	got, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original" {
		t.Fatalf("the file outside the session was overwritten: %q", got)
	}
}

func TestGatewayPreparationRefusesADirectoryLinkedOutOfTheSession(t *testing.T) {
	session, outside := t.TempDir(), t.TempDir()
	symlinkOrSkip(t, outside, filepath.Join(session, "link"))

	_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{"link/config.toml": "token=SECRET"}}, nil)
	if err == nil {
		t.Fatal("a directory that links out of the session was written through")
	}
	if _, statErr := os.Stat(filepath.Join(outside, "config.toml")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a file was written outside the session: %v", statErr)
	}
}

func TestGatewayPreparationTightensTheModeOfAnExistingFile(t *testing.T) {
	session := t.TempDir()
	existing := filepath.Join(session, "config.toml")
	if err := os.WriteFile(existing, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{"config.toml": "token=SECRET"}}, nil); err != nil {
		t.Fatalf("ApplyGatewayPreparation: %v", err)
	}
	info, err := os.Stat(existing)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != gatewayFileMode {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(gatewayFileMode))
	}
}

func TestGatewayPreparationNeverWritesIntoAnExistingFileOfAnotherMode(t *testing.T) {
	session := t.TempDir()
	existing := filepath.Join(session, "config.toml")
	if err := os.WriteFile(existing, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(existing)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := reader.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if _, err = ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{"config.toml": "token=SECRET"}}, nil); err != nil {
		t.Fatalf("ApplyGatewayPreparation: %v", err)
	}
	stale, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(stale) != "old" {
		t.Fatalf("the 0644 file that existed before received %q", stale)
	}
	info, err := os.Stat(existing)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != gatewayFileMode {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(gatewayFileMode))
	}
}

func TestGatewayPreparationRemovesFilesWrittenBeforeAFailure(t *testing.T) {
	session := t.TempDir()
	if err := os.WriteFile(filepath.Join(session, "blocker"), []byte("a file, not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{
		"a.toml":         "token=SECRET",
		"blocker/b.toml": "x",
	}}, nil)
	if err == nil {
		t.Fatal("a file under a regular file was written")
	}
	if _, statErr := os.Stat(filepath.Join(session, "a.toml")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a.toml holding the token survived the failed preparation: %v", statErr)
	}
}

func TestGatewayPreparationRefusesPathsThatAreNotClean(t *testing.T) {
	session := t.TempDir()
	for _, relative := range []string{"x", "a/../x", "./x", "a//x"} {
		_, err := ApplyGatewayPreparation(session, GatewayPreparation{Files: map[string]string{
			relative: "content",
			"x":      "other",
		}}, nil)
		if relative == "x" {
			if err != nil {
				t.Fatalf("a clean path was refused: %v", err)
			}
			continue
		}
		if !errors.Is(err, ErrGatewayPreparationPath) {
			t.Fatalf("path %q: err = %v, want ErrGatewayPreparationPath", relative, err)
		}
	}
}

func TestGatewayPreparationRefusesUnsafeVariables(t *testing.T) {
	session := t.TempDir()
	cases := map[string]map[string]string{
		"empty name":       {"": "v"},
		"name with equal":  {"A=B": "v"},
		"PATH":             {"PATH": "/evil"},
		"control in value": {"ALPHA_GATEWAY_TOKEN": "tok\nINJECTED=1"},
	}
	for label, variables := range cases {
		_, err := ApplyGatewayPreparation(session, GatewayPreparation{Env: variables}, nil)
		if !errors.Is(err, ErrGatewayPreparationEnv) {
			t.Fatalf("%s: err = %v, want ErrGatewayPreparationEnv", label, err)
		}
	}
}
