package contracts

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

var readmeCodeRow = regexp.MustCompile("(?m)^\\| (\\d+) \\| `[^`]+` \\| `(Code\\w+)` \\|")

func TestReadmeTableListsEveryCodeWithItsValue(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	for _, file := range parsePackageFiles(t) {
		declared = append(declared, codeConstantNames(file)...)
	}
	listed := make(map[string][]string)
	for _, row := range readmeCodeRow.FindAllStringSubmatch(string(readme), -1) {
		listed[row[2]] = append(listed[row[2]], row[1])
	}
	for index, name := range declared {
		values := listed[name]
		want := strconv.Itoa(index + 1)
		switch {
		case len(values) == 0:
			t.Errorf("README table misses code %s", name)
		case len(values) > 1:
			t.Errorf("README table lists code %s %d times", name, len(values))
		case values[0] != want:
			t.Errorf("README table gives code %s the value %s, want %s", name, values[0], want)
		}
	}
	for name := range listed {
		if !slices.Contains(declared, name) {
			t.Errorf("README table lists code %s, which the package does not declare", name)
		}
	}
}
