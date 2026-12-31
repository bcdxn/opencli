package cli

import (
	"strings"
	"testing"
)

// `petstore pet get` declares a required --id flag that can also come from $PETSTORE_PET_ID. The
// environment variable satisfies the requirement, with these rules: a value of 0 is a value, an empty
// variable is the same as an unset one, a value that does not parse is an error, and the command line
// wins over the environment.
func TestRequiredFlagWithEnvironmentSource(t *testing.T) {
	t.Run("the environment variable alone satisfies the flag", func(t *testing.T) {
		t.Setenv("PETSTORE_PET_ID", "7")
		code, out := runPetstore(t, "pet", "get")
		if code != 0 || !strings.Contains(out, "petstore pet get invoked") {
			t.Fatalf("expected exit code 0 and the action to run, got %d (output: %q)", code, out)
		}
	})

	t.Run("a value of 0 counts as given", func(t *testing.T) {
		// The example action rejects ID 0 itself (exit code 65). Reaching it proves the requirement was
		// met by the environment value, not reported as missing (exit code 2).
		t.Setenv("PETSTORE_PET_ID", "0")
		code, out := runPetstore(t, "pet", "get")
		if code != 65 || !strings.Contains(out, "the pet ID must be a positive integer") {
			t.Fatalf("expected the action to run and exit 65, got %d (output: %q)", code, out)
		}
	})

	t.Run("an empty variable is not given", func(t *testing.T) {
		t.Setenv("PETSTORE_PET_ID", "")
		code, out := runPetstore(t, "pet", "get")
		if code != badUserInputExitCode || !strings.Contains(out, "--id is required (or set $PETSTORE_PET_ID)") {
			t.Fatalf("expected exit code %d and the missing flag to be named, got %d (output: %q)", badUserInputExitCode, code, out)
		}
		if strings.Contains(out, "invoked") {
			t.Fatalf("the action must not run, got %q", out)
		}
	})

	t.Run("an unset variable is not given", func(t *testing.T) {
		code, out := runPetstore(t, "pet", "get")
		if code != badUserInputExitCode || !strings.Contains(out, "--id is required (or set $PETSTORE_PET_ID)") {
			t.Fatalf("expected exit code %d and the missing flag to be named, got %d (output: %q)", badUserInputExitCode, code, out)
		}
	})

	for _, bad := range []string{"abc", "1.5"} {
		t.Run("a value that does not parse is an error: "+bad, func(t *testing.T) {
			t.Setenv("PETSTORE_PET_ID", bad)
			code, out := runPetstore(t, "pet", "get")
			if code != badUserInputExitCode || !strings.Contains(out, "invalid value for --id from $PETSTORE_PET_ID") {
				t.Fatalf("expected exit code %d and the source to be named, got %d (output: %q)", badUserInputExitCode, code, out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run, got %q", out)
			}
		})
	}

	t.Run("the command line wins over the environment", func(t *testing.T) {
		t.Setenv("PETSTORE_PET_ID", "abc")
		code, out := runPetstore(t, "pet", "get", "--id", "9")
		if code != 0 || !strings.Contains(out, "petstore pet get invoked") {
			t.Fatalf("expected exit code 0 and the action to run, got %d (output: %q)", code, out)
		}
	})
}
