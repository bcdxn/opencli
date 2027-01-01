package cli

import (
	"strings"
	"testing"
)

// `pet find-by-tags --page-size` is an integer flag whose choices are 10, 25 and 50, and it can also
// come from $PETSTORE_PAGE_SIZE. Like a flag with string choices, a value that is not one of them is
// bad user input, whether it is given on the command line or by the environment. A flag that is not
// given at all is not checked (its zero value is not rejected), and the command line wins over the
// environment.
func TestIntegerFlagChoices(t *testing.T) {
	ok := []struct {
		name string
		env  string
		args []string
		want string
	}{
		{"a choice", "", []string{"pet", "find-by-tags", "--page-size", "25"}, "page-size: 25\n"},
		{"another choice, equals syntax", "", []string{"pet", "find-by-tags", "--page-size=50"}, "page-size: 50\n"},
		{"from the environment", "10", []string{"pet", "find-by-tags"}, "page-size: 10\n"},
		{"the command line wins over a bad environment value", "7", []string{"pet", "find-by-tags", "--page-size", "25"}, "page-size: 25\n"},
	}
	for _, tt := range ok {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("PETSTORE_PAGE_SIZE", tt.env)
			}
			code, out := runPetstore(t, tt.args...)
			if code != 0 || !strings.Contains(out, tt.want) {
				t.Fatalf("expected exit code 0 and %q, got %d (output: %q)", tt.want, code, out)
			}
		})
	}

	t.Run("not given", func(t *testing.T) {
		code, out := runPetstore(t, "pet", "find-by-tags")
		if code != 0 || !strings.Contains(out, "invoked") || strings.Contains(out, "page-size:") {
			t.Fatalf("expected the command to run without a page size, got %d (output: %q)", code, out)
		}
	})

	bad := []struct {
		name string
		env  string
		args []string
	}{
		{"not a choice", "", []string{"pet", "find-by-tags", "--page-size", "7"}},
		{"zero is not a choice", "", []string{"pet", "find-by-tags", "--page-size", "0"}},
		{"not a choice, from the environment", "7", []string{"pet", "find-by-tags"}},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("PETSTORE_PAGE_SIZE", tt.env)
			}
			code, out := runPetstore(t, tt.args...)
			if code != badUserInputExitCode {
				t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
			}
			if !strings.Contains(out, "invalid value for --page-size flag: ") {
				t.Fatalf("expected the flag to be named, got %q", out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run, got %q", out)
			}
		})
	}
}
