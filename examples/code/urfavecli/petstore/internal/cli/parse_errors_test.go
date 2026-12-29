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

// A mistyped subcommand names the bad token (not "subcommand is required") and prints the usage of the
// group it was typed under.
func TestUnknownSubcommandNamesTheToken(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		token string
		usage string
	}{
		{[]string{"pett"}, `unknown command "pett"`, "AVAILABLE COMMANDS"},
		{[]string{"pet", "nope"}, `unknown command "nope"`, "petstore pet {command}"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			code, out := runPetstore(t, tc.args...)
			if code != badUserInputExitCode {
				t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
			}
			if !strings.Contains(out, tc.token) || strings.Contains(out, "subcommand is required") {
				t.Fatalf("expected %q, got %q", tc.token, out)
			}
			if !strings.Contains(out, tc.usage) {
				t.Fatalf("expected the usage %q, got %q", tc.usage, out)
			}
		})
	}
}

// With no subcommand at all, the group says one is required.
func TestMissingSubcommandIsRequired(t *testing.T) {
	code, out := runPetstore(t, "pet")
	if code != badUserInputExitCode || !strings.Contains(out, "subcommand is required") {
		t.Fatalf("expected exit %d and %q, got %d: %q", badUserInputExitCode, "subcommand is required", code, out)
	}
}

// A value no positional argument can take is an unknown argument: it exits with BadUserInput and the
// action never runs. A command that does take positional arguments validates them as arguments.
func TestExtraPositionalValuesAreRejected(t *testing.T) {
	for _, args := range [][]string{
		{"list", "extra", "--", "--help"},                     // --help after -- is data, not a help request
		{"list", "foo"},                                       // values without -- are not passthrough
		{"store", "inventory", "extra"},                       // takes no arguments
		{"pet", "get", "--id", "7", "extra"},                  // takes no arguments
		{"pet", "upload-image", "f.png", "more", "--id", "7"}, // takes one argument
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out := runPetstore(t, args...)
			if code != badUserInputExitCode || !strings.Contains(out, "unknown argument") {
				t.Fatalf("expected exit %d and an unknown argument error, got %d: %q", badUserInputExitCode, code, out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run, got %q", out)
			}
		})
	}
}

// `--` only ends the options: for a command without a passthrough argument, the values after it are
// positional values, so a file name that looks like a flag can still be given.
func TestValuesAfterDashDashBindToPositionals(t *testing.T) {
	for _, args := range [][]string{
		{"pet", "add", "--", "-rex.json"},
		{"pet", "add", "-n", "Rex", "--", "-rex.json"},
		{"store", "order", "delete", "--", "7"}, // a required positional may follow `--`
	} {
		code, out := runPetstore(t, args...)
		if code != 0 || !strings.Contains(out, "invoked") {
			t.Fatalf("%v: expected the value to bind, got exit %d: %q", args, code, out)
		}
	}
	code, out := runPetstore(t, "pet", "add", "--", "a.json", "b.json")
	if code != badUserInputExitCode || !strings.Contains(out, `unknown argument "b.json"`) {
		t.Fatalf("expected the leftover to be rejected, got exit %d: %q", code, out)
	}
}

// urfave/cli stops parsing at a negative number such as `-1` and leaves the `--` terminator in the
// command's arguments; the terminator is not a value, so it is neither counted nor bound.
func TestTerminatorAfterNegativeValueIsNotAnArgument(t *testing.T) {
	for _, args := range [][]string{
		{"store", "order", "delete", "-1", "--"},
		{"store", "order", "delete", "--", "-1"},
	} {
		if code, out := runPetstore(t, args...); code != 0 || !strings.Contains(out, "invoked") {
			t.Fatalf("%v: expected the command to run, got exit %d: %q", args, code, out)
		}
	}
	// values after the terminator are still positional values, so a second one is rejected
	code, out := runPetstore(t, "store", "order", "delete", "-1", "--", "7")
	if code != badUserInputExitCode || !strings.Contains(out, `unknown argument "7"`) {
		t.Fatalf("expected unknown argument \"7\", got exit %d: %q", code, out)
	}
}
