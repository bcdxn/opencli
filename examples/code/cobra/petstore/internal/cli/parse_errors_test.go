package cli

import (
	"strings"
	"testing"
)

// Errors the framework reports while parsing the command line are user mistakes, so they exit with the
// BadUserInput code like the generated validation does, and the action never runs.
func TestParseErrorsAreBadUserInput(t *testing.T) {
	for _, args := range [][]string{
		{"pet", "get", "--id", "7", "--bogus"}, // unknown flag
		{"pet", "get", "--id", "7", "-x"},      // unknown shorthand
		{"pet", "get", "--id", "abc"},          // value the flag cannot hold
		{"pet", "get", "--id", "1.5"},
		{"nosuchcommand"}, // unknown command
		{"pet", "nosuch"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out := runPetstore(t, args...)
			if code != badUserInputExitCode {
				t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run when the command line cannot be parsed, got %q", out)
			}
		})
	}
}
