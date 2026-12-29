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

func TestAnEmbeddedFileIsAChangeOfItsPackage(t *testing.T) {
	contracts := contractsCheckout(t)
	release(t, contracts, "v0.11.0", map[string]string{"schema/protocol.json": "{}\n", "go.sum": "\n", "README.md": "text\n"})
	if got := checked(t, contracts, importer(t, "v0.10.0", "schema")); got.code != exitBehind {
		t.Fatalf("got %+v, want the importer of the schema behind", got)
	}
	if got := checked(t, contracts, importer(t, "v0.10.0", "")); got.code != exitCurrent {
		t.Fatalf("got %+v, want the importer of the root current: go.sum and the README are in no package", got)
	}
}

func TestAnImporterAheadOfTheLatestVersionIsNotBehind(t *testing.T) {
	contracts := contractsCheckout(t)
	write(t, contracts, map[string]string{"gateway/gateway.go": "package gateway\n"})
	git(t, contracts, "commit", "-q", "-a", "-m", "next")
	head, err := output(t.Context(), contracts, "git", "rev-parse", "--short=12", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if got := checked(t, contracts, importer(t, "v0.10.1-0.20261229195237-"+head, "gateway")); got.code != exitCurrent {
		t.Fatalf("got %+v, want no importer behind", got)
	}
}

func TestAPreReleaseIsNeverTheLatestVersion(t *testing.T) {
	contracts := contractsCheckout(t)
	release(t, contracts, "v0.11.0-rc.1", map[string]string{"gateway/gateway.go": "package gateway\n"})
	for _, version := range []string{"v0.10.0", "v0.11.0-rc.1"} {
		if got := checked(t, contracts, importer(t, version, "gateway")); got.code != exitCurrent {
			t.Fatalf("importer on %s: got %+v, want no importer behind", version, got)
		}
	}
}

func TestAnImportUnderABuildTagCounts(t *testing.T) {
	contracts := contractsCheckout(t)
	dir := importer(t, "v0.9.0", "")
	write(t, dir, map[string]string{"windows.go": "//go:build windows\n\npackage plugin\n\nimport _ \"" + modulePath + "/gateway\"\n"})
	if got := checked(t, contracts, dir); got.code != exitBehind {
		t.Fatalf("got %+v, want the importer behind on gateway", got)
	}
}

func TestAPseudoVersionIsComparedByItsCommit(t *testing.T) {
	cases := map[string]string{
		"v0.143.1-0.20261229195237-50a83923f868":      "50a83923f868",
		"v0.0.0-20261229195237-50a83923f868":          "50a83923f868",
		"v0.144.0-rc.1.0.20261229195237-50a83923f868": "50a83923f868",
		"v0.144.0-rc.1": "v0.144.0-rc.1",
		"v0.144.0":      "v0.144.0",
	}
	for version, want := range cases {
		if got := revision(version); got != want {
			t.Errorf("revision of %s = %q, want %q", version, got, want)
		}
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
