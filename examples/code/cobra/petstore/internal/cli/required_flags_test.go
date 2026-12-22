package cli

import (
	"strings"
	"testing"
)

// `petstore pet get` declares a required --id flag with no default. Like a required positional
// argument, it must be given before the action runs.
func TestRequiredFlagsAreEnforced(t *testing.T) {
	for _, args := range [][]string{
		{"pet", "get"},
		{"-vv", "pet", "get"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out := runPetstore(t, args...)
			if code == 0 {
				t.Fatalf("expected a non-zero exit code, got 0 (output: %q)", out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run when a required flag is missing, got %q", out)
			}
		})
	}

	// the message goes to the real stdout (the example's IOStreams() is not the injected one), so
	// only the exit code is asserted here
	t.Run("missing flag is reported as bad user input", func(t *testing.T) {
		code, out := runPetstore(t, "pet", "get")
		if code != badUserInputExitCode {
			t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
		}
	})

	t.Run("once given, the command runs", func(t *testing.T) {
		for _, args := range [][]string{{"pet", "get", "--id", "7"}, {"pet", "get", "--id=7"}, {"pet", "get", "-v", "--id", "7"}} {
			if code, out := runPetstore(t, args...); code != 0 || !strings.Contains(out, "invoked") {
				t.Fatalf("%v: expected exit code 0 and the action to run, got %d (output: %q)", args, code, out)
			}
		}
	})

	t.Run("help does not need required flags", func(t *testing.T) {
		if code, out := runPetstore(t, "pet", "get", "--help"); code != 0 {
			t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
		}
	})
}
