// Package testutil holds the helpers shared by the tests of the gen packages.
package testutil

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Update rewrites the golden files with the current output instead of comparing against them.
var Update = flag.Bool("update", false, "update golden files")

// ExampleYAML is the petstore example document, examples/petstore-cli.ocs.yaml.
var ExampleYAML = readExample("petstore-cli.ocs.yaml")

// readExample reads a file of the repository's examples directory, located relative to this source
// file so that it resolves from the directory of any test package.
func readExample(name string) []byte {
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		panic("testutil: unable to locate the repository")
	}
	content, err := os.ReadFile(filepath.Join(filepath.Dir(self), "..", "..", "..", "examples", name))
	if err != nil {
		panic(err)
	}
	return content
}

// Squash collapses runs of whitespace so assertions don't depend on gofmt column alignment.
func Squash(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// RequireContains reports an error for each of wants that content lacks, ignoring whitespace runs.
func RequireContains(t *testing.T, name, content string, wants ...string) {
	t.Helper()
	flat := Squash(content)
	for _, want := range wants {
		if !strings.Contains(flat, Squash(want)) {
			t.Errorf("%s: expected %q in:\n%s", name, want, content)
		}
	}
}

// RequireNotContains reports an error for each of unwants that content has, ignoring whitespace runs.
func RequireNotContains(t *testing.T, name, content string, unwants ...string) {
	t.Helper()
	flat := Squash(content)
	for _, unwant := range unwants {
		if strings.Contains(flat, Squash(unwant)) {
			t.Errorf("%s: did not expect %q", name, unwant)
		}
	}
}

// FileNames returns the paths of generated files, in no particular order.
func FileNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	return names
}
