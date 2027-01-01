package testutil

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// recorder collects what a helper reports, so that its failures can be asserted on without failing
// the test that provokes them.
type recorder struct {
	testing.TB
	errors []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestSquash(t *testing.T) {
	for in, want := range map[string]string{
		"":                           "",
		" \t\n":                      "",
		"Name    string":             "Name string",
		"\tif ok {\n\t\treturn\n\t}": "if ok { return }",
	} {
		if got := Squash(in); got != want {
			t.Errorf("Squash(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRequireContains(t *testing.T) {
	const content = "type Args struct {\n\tName    string\n}"

	passing := &recorder{}
	// gofmt pads fields into columns, which must not matter on either side.
	RequireContains(passing, "args.go", content, "Name string", "struct  {")
	if len(passing.errors) != 0 {
		t.Errorf("unexpected failures: %q", passing.errors)
	}

	failing := &recorder{}
	RequireContains(failing, "args.go", content, "Age int", "Name string", "Tag string")
	// Each missing string is reported, not just the first.
	if len(failing.errors) != 2 {
		t.Fatalf("got %d failures, want 2: %q", len(failing.errors), failing.errors)
	}
	for i, want := range []string{`"Age int"`, `"Tag string"`} {
		if !strings.Contains(failing.errors[i], want) || !strings.Contains(failing.errors[i], "args.go") {
			t.Errorf("failure %q should name the file and %s", failing.errors[i], want)
		}
	}
}

func TestRequireNotContains(t *testing.T) {
	const content = "Name    string\nAge int"

	passing := &recorder{}
	RequireNotContains(passing, "args.go", content, "Tag string")
	if len(passing.errors) != 0 {
		t.Errorf("unexpected failures: %q", passing.errors)
	}

	failing := &recorder{}
	// Extra padding in the content must not let an unwanted string slip through.
	RequireNotContains(failing, "args.go", content, "Name string", "Tag string", "Age int")
	if len(failing.errors) != 2 {
		t.Fatalf("got %d failures, want 2: %q", len(failing.errors), failing.errors)
	}
	for i, want := range []string{`"Name string"`, `"Age int"`} {
		if !strings.Contains(failing.errors[i], want) || !strings.Contains(failing.errors[i], "args.go") {
			t.Errorf("failure %q should name the file and %s", failing.errors[i], want)
		}
	}
}

func TestFileNames(t *testing.T) {
	got := FileNames(map[string][]byte{"gencli/b.go": nil, "gencli/a.go": []byte("x")})
	slices.Sort(got)
	if want := []string{"gencli/a.go", "gencli/b.go"}; !slices.Equal(got, want) {
		t.Errorf("FileNames = %q, want %q", got, want)
	}
	if got := FileNames(nil); len(got) != 0 {
		t.Errorf("FileNames(nil) = %q, want none", got)
	}
}

func TestExampleYAML(t *testing.T) {
	RequireContains(t, "ExampleYAML", string(ExampleYAML), "opencliVersion:", "binary: petstore")
}

// A renamed or moved example must stop the tests loudly instead of running them on an empty document.
func TestReadExample_Missing(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a missing example")
		}
	}()
	readExample("does-not-exist.ocs.yaml")
}
