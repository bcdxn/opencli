package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"petstorecli/internal/gencli"
)

// runPetstore runs the generated CLI end to end with the given arguments (as if typed after
// `petstore`) and returns its exit code and everything the actions wrote to their output stream.
func runPetstore(t *testing.T, args ...string) (int, string) {
	t.Helper()

	streams, _, out, _ := gencli.TestIOS()
	actions := NewActions("test")
	actions.IOS = streams

	original := os.Args
	os.Args = append([]string{"petstore"}, args...)
	t.Cleanup(func() { os.Args = original })

	code := gencli.Run(context.Background(), actions)
	return code, out.String()
}

// verbosityLine is what the example actions print when the global -v/--verbose count flag is set.
func verbosityLine(n int) string {
	return "verbosity: " + string(rune('0'+n))
}

// TestVerboseCountFlag covers the global, count-typed `--verbose` / `-v` flag: it counts every
// occurrence, in every spelling, anywhere on the command line, and starts from zero on each run.
func TestVerboseCountFlag(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		verbosity int
		invoked   string
	}{
		{"absent is zero", []string{"store", "inventory"}, 0, "petstore store inventory invoked"},
		{"short once", []string{"-v", "store", "inventory"}, 1, "petstore store inventory invoked"},
		{"short repeated as a cluster", []string{"-vvv", "store", "inventory"}, 3, "petstore store inventory invoked"},
		{"short repeated separately", []string{"-v", "-v", "store", "inventory"}, 2, "petstore store inventory invoked"},
		{"long once", []string{"--verbose", "store", "inventory"}, 1, "petstore store inventory invoked"},
		{"long repeated", []string{"--verbose", "--verbose", "--verbose", "store", "inventory"}, 3, "petstore store inventory invoked"},
		{"short and long mixed", []string{"-v", "--verbose", "-v", "store", "inventory"}, 3, "petstore store inventory invoked"},
		{"after the subcommand", []string{"store", "inventory", "-vv"}, 2, "petstore store inventory invoked"},
		{"split around the subcommand", []string{"-v", "store", "inventory", "--verbose"}, 2, "petstore store inventory invoked"},
		{"top level command", []string{"-vv", "list"}, 2, "petstore list invoked"},
		{"nested command with positional arg", []string{"pet", "add", "-vvv", "./rex.json"}, 3, "petstore pet add invoked"},
		{"alongside a short value flag", []string{"pet", "add", "-n", "Rex", "-vv"}, 2, "petstore pet add invoked"},
		{"alongside a long value flag", []string{"pet", "add", "--name", "Rex", "--verbose", "-v"}, 2, "petstore pet add invoked"},
		{"alongside a variadic flag", []string{"pet", "add", "-p", "a.png", "-p", "b.png", "-vv"}, 2, "petstore pet add invoked"},
	}

	// Run the cases in order inside one process: a count must never leak into the next run.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
			}
			if !strings.Contains(out, tt.invoked) {
				t.Fatalf("expected %q in output, got %q", tt.invoked, out)
			}

			if tt.verbosity == 0 {
				if strings.Contains(out, "verbosity:") {
					t.Fatalf("expected no verbosity output, got %q", out)
				}
				return
			}
			if !strings.Contains(out, verbosityLine(tt.verbosity)+"\n") {
				t.Fatalf("expected %q in output, got %q", verbosityLine(tt.verbosity), out)
			}
			// higher levels switch on additional detail
			if got := strings.Contains(out, "request details enabled"); got != (tt.verbosity >= 2) {
				t.Errorf("request details enabled = %v at verbosity %d, output %q", got, tt.verbosity, out)
			}
			if got := strings.Contains(out, "request and response bodies enabled"); got != (tt.verbosity >= 3) {
				t.Errorf("bodies enabled = %v at verbosity %d, output %q", got, tt.verbosity, out)
			}
		})
	}
}

// A count flag is rejected, like any flag, when it is given a value it cannot hold.
func TestVerboseCountFlagRejectsNonNumericValue(t *testing.T) {
	code, out := runPetstore(t, "--verbose=oops", "store", "inventory")
	if code == 0 {
		t.Fatalf("expected a non-zero exit code, got 0 (output: %q)", out)
	}
	if strings.Contains(out, "invoked") {
		t.Fatalf("the command must not run when its flags are invalid, got %q", out)
	}
}
