package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		target := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	identity := []string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}
	command := exec.CommandContext(t.Context(), "git", append(identity, args...)...)
	command.Dir = dir
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", args[0], err, out)
	}
}

func release(t *testing.T, contracts, version string, files map[string]string) {
	t.Helper()
	write(t, contracts, files)
	git(t, contracts, "add", "-A")
	git(t, contracts, "commit", "-q", "-m", version)
	git(t, contracts, "tag", version)
}

func contractsCheckout(t *testing.T) string {
	t.Helper()
	contracts := t.TempDir()
	git(t, contracts, "init", "-q")
	release(t, contracts, "v0.9.0", map[string]string{"notice.go": "package contracts\n", "gateway/gateway.go": "package gateway\n", "forge/forge.go": "package forge\n"})
	release(t, contracts, "v0.10.0", map[string]string{"gateway/gateway.go": "package gateway\n\ntype Gateway struct{}\n", "forge/forge_test.go": "package forge\n"})
	return contracts
}

func importer(t *testing.T, version string, packages ...string) string {
	t.Helper()
	dir := t.TempDir()
	lines := []string{"package plugin", ""}
	for _, name := range packages {
		lines = append(lines, "import _ \""+strings.TrimSuffix(modulePath+"/"+name, "/")+"\"")
	}
	write(t, dir, map[string]string{
		"go.mod":    "module example.com/plugin\n\ngo 1.27\n\nrequire " + modulePath + " " + version + "\n",
		"plugin.go": strings.Join(lines, "\n") + "\n",
	})
	return dir
}

type outcome struct {
	code   int
	stdout string
	stderr string
}

func checked(t *testing.T, args ...string) outcome {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(t.Context(), args, &stdout, &stderr)
	return outcome{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func TestAnImporterIsBehindOnlyForAPackageItImports(t *testing.T) {
	contracts := contractsCheckout(t)
	cases := map[string]struct {
		version  string
		packages []string
		behind   bool
	}{
		"imports the changed package":               {"v0.9.0", []string{"", "gateway"}, true},
		"imports the root alone":                    {"v0.9.0", []string{""}, false},
		"imports a package whose tests alone moved": {"v0.9.0", []string{"forge"}, false},
		"is on the latest version":                  {"v0.10.0", []string{"gateway"}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := checked(t, contracts, importer(t, tc.version, tc.packages...))
			if tc.behind && (got.code != exitBehind || !strings.Contains(got.stdout, "requires v0.9.0, the latest is v0.10.0") || !strings.HasSuffix(got.stdout, ": gateway\n")) {
				t.Fatalf("got %+v, want the importer behind on gateway alone", got)
			}
			if !tc.behind && (got.code != exitCurrent || got.stdout != "") {
				t.Fatalf("got %+v, want no importer behind", got)
			}
		})
	}
}

func TestAChangedCatalogIsAChangeOfTheRoot(t *testing.T) {
	contracts := contractsCheckout(t)
	release(t, contracts, "v0.11.0", map[string]string{"locales/active.fr.toml": "a = \"b\"\n"})
	if got := checked(t, contracts, importer(t, "v0.10.0", "")); got.code != exitBehind {
		t.Fatalf("got %+v, want the importer of the root behind", got)
	}
}

func TestANestedModuleDoesNotCountForItsParent(t *testing.T) {
	contracts := contractsCheckout(t)
	dir := importer(t, "v0.9.0", "")
	write(t, dir, map[string]string{
		"api/go.mod": "module example.com/plugin/api\n",
		"api/api.go": "package api\n\nimport _ \"" + modulePath + "/gateway\"\n",
	})
	if got := checked(t, contracts, dir); got.code != exitCurrent {
		t.Fatalf("got %+v, want no importer behind", got)
	}
}

func TestAPseudoVersionIsComparedByItsCommit(t *testing.T) {
	if got := revision("v0.143.1-0.20261229195237-50a83923f868"); got != "50a83923f868" {
		t.Fatalf("revision %q, want the commit of the pseudo version", got)
	}
}

func TestTheRefusals(t *testing.T) {
	contracts := contractsCheckout(t)
	stranger := t.TempDir()
	write(t, stranger, map[string]string{"go.mod": "module example.com/stranger\n"})
	untagged := t.TempDir()
	git(t, untagged, "init", "-q")
	cases := map[string]struct {
		args []string
		code int
		text string
	}{
		"no importer":                    {[]string{contracts}, exitUsage, errUsage.Error()},
		"a module that does not require": {[]string{contracts, stranger}, exitIOError, errNotRequire.Error()},
		"contracts without a version":    {[]string{untagged, stranger}, exitIOError, errNoVersion.Error()},
		"an unknown required version":    {[]string{contracts, importer(t, "v0.8.0", "")}, exitIOError, "v0.8.0"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := checked(t, tc.args...); got.code != tc.code || !strings.Contains(got.stderr, tc.text) {
				t.Fatalf("got %+v, want exit %d with %q", got, tc.code, tc.text)
			}
		})
	}
}
