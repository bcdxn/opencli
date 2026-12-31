package cli

import (
	"context"
	"slices"
	"strings"
	"testing"

	"petstorecli/internal/gencli"
)

// argumentLines returns the lines the actions printed, without the "<command> invoked" line and the
// verbosity details, so the argument assertions stay readable.
func argumentLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" || strings.HasSuffix(line, " invoked") || strings.HasPrefix(line, "verbosity:") || strings.HasPrefix(line, "request ") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// TestPositionalArgumentKinds covers `petstore pet tag <id> <tags...> -- <arguments>`, which declares a
// required positional argument, a variadic one that collects every remaining positional value, and a
// passthrough one that collects everything after the `--` terminator.
func TestPositionalArgumentKinds(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"required and one variadic value", []string{"pet", "tag", "7", "a"}, []string{"id: 7", `tags: ["a"]`}},
		{"variadic collects every remaining value", []string{"pet", "tag", "7", "a", "b", "c"}, []string{"id: 7", `tags: ["a","b","c"]`}},
		{"passthrough after --", []string{"pet", "tag", "7", "a", "b", "c", "--", "--timeout", "5s"}, []string{"id: 7", `tags: ["a","b","c"]`, `passthrough: ["--timeout","5s"]`}},
		{"passthrough values stay literal", []string{"pet", "tag", "7", "a", "--", "007", "1e3", "0x10", "-v", "true"}, []string{"id: 7", `tags: ["a"]`, `passthrough: ["007","1e3","0x10","-v","true"]`}},
		{"a second -- is a literal passthrough value", []string{"pet", "tag", "7", "a", "--", "--", "z"}, []string{"id: 7", `tags: ["a"]`, `passthrough: ["--","z"]`}},
		{"negative number keeps urfave from dropping the --", []string{"pet", "tag", "-1", "a", "--", "--timeout", "5s"}, []string{"id: -1", `tags: ["a"]`, `passthrough: ["--timeout","5s"]`}},
		{"negative number and nothing after --", []string{"pet", "tag", "-1", "a", "--"}, []string{"id: -1", `tags: ["a"]`}},
		{"nothing after --", []string{"pet", "tag", "7", "a", "--"}, []string{"id: 7", `tags: ["a"]`}},
		{"only passthrough, no positionals", []string{"list", "--", "--foo", "bar"}, []string{`passthrough: ["--foo","bar"]`}},
		{"no arguments at all", []string{"list"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
			}
			if got := argumentLines(out); !slices.Equal(got, tt.want) {
				t.Fatalf("arguments = %q, want %q (output: %q)", got, tt.want, out)
			}
		})
	}
}

// Flags are parsed up to the `--` terminator and left alone after it, while variadic values may sit
// anywhere among the flags before it.
func TestFlagsAndPositionalArguments(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		verbosity int
		want      []string
	}{
		{"flags before the command", []string{"-vv", "pet", "tag", "7", "a", "b"}, 2, []string{"id: 7", `tags: ["a","b"]`}},
		{"flags between positional values", []string{"pet", "tag", "7", "-v", "a", "b"}, 1, []string{"id: 7", `tags: ["a","b"]`}},
		{"flags after the positional values", []string{"pet", "tag", "7", "a", "b", "-vvv"}, 3, []string{"id: 7", `tags: ["a","b"]`}},
		{"flags after -- are passthrough values", []string{"-vv", "pet", "tag", "7", "a", "b", "--", "-v"}, 2, []string{"id: 7", `tags: ["a","b"]`, `passthrough: ["-v"]`}},
		{"--verbose after -- is not parsed either", []string{"pet", "tag", "7", "a", "--", "--verbose"}, 0, []string{"id: 7", `tags: ["a"]`, `passthrough: ["--verbose"]`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
			}
			if got := argumentLines(out); !slices.Equal(got, tt.want) {
				t.Fatalf("arguments = %q, want %q (output: %q)", got, tt.want, out)
			}
			if tt.verbosity == 0 {
				if strings.Contains(out, "verbosity:") {
					t.Fatalf("expected no verbosity, got %q", out)
				}
				return
			}
			if !strings.Contains(out, verbosityLine(tt.verbosity)+"\n") {
				t.Fatalf("expected %q in %q", verbosityLine(tt.verbosity), out)
			}
		})
	}
}

// badUserInputExitCode is the BAD_USER_INPUT_ERROR code declared in the spec's global exit codes.
const badUserInputExitCode = 2

// A required positional argument must be given (a required variadic one at least once). A missing one is
// reported through BadUserInput and the action's UsageFunc with the BadUserInput exit code, and the
// action does not run. yargs enforces exactly the same set.
func TestRequiredArgumentsAreEnforced(t *testing.T) {
	for _, args := range [][]string{
		{"store", "order", "delete"}, // <id> is required
		{"pet", "upload-image"},      // <path-to-file> is required
		{"pet", "tag"},               // <id> and <tags...> are required
		{"pet", "tag", "7"},          // <tags...> needs at least one value
		{"user", "create-with-list"}, // <path-to-users-body> is required
		{"-vv", "store", "order", "delete"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out := runPetstore(t, args...)
			if code != badUserInputExitCode {
				t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
			}
			if strings.Contains(out, "invoked") {
				t.Fatalf("the action must not run when a required argument is missing, got %q", out)
			}
		})
	}

	// once given, the same commands run
	for _, args := range [][]string{{"store", "order", "delete", "7"}, {"pet", "tag", "7", "a"}} {
		if code, out := runPetstore(t, args...); code != 0 {
			t.Fatalf("%v: expected exit code 0, got %d (output: %q)", args, code, out)
		}
	}
}

// Optional positional arguments may be omitted.
func TestOptionalArgumentsMayBeOmitted(t *testing.T) {
	for _, args := range [][]string{{"list"}, {"pet", "add"}, {"pet", "update"}, {"user", "create"}, {"store", "order", "place"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out := runPetstore(t, args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
			}
			if !strings.Contains(out, "petstore "+strings.Join(args, " ")+" invoked") {
				t.Fatalf("expected the action to run, got %q", out)
			}
		})
	}
}

// Beyond the required arguments the generated code validates nothing: minItems/maxItems, a required
// passthrough argument and extra arguments are the action's to check, so it can fire its own usage or
// error helpers. Here `pet tag` declares `minItems: 1` and an extra value is simply collected.
func TestListConstraintsAreLeftToTheAction(t *testing.T) {
	code, out := runPetstore(t, "pet", "tag", "7", "a", "b", "c", "d", "e", "f")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
	}
	if want := `tags: ["a","b","c","d","e","f"]`; !strings.Contains(out, want) {
		t.Fatalf("expected %q in %q", want, out)
	}
}

// The `--` boundary is read from the command being run, not recorded in package state: RunArgs takes its
// arguments explicitly, and a command built with its constructor and run directly sees the same boundary.
func TestPassthroughBoundaryIsPerInvocation(t *testing.T) {
	run := func(args ...string) string {
		streams, _, out, _ := gencli.TestIOS()
		actions := NewActions("test")
		actions.IOS = streams
		if code := gencli.RunArgs(context.Background(), actions, append([]string{"petstore"}, args...)); code != 0 {
			t.Fatalf("exit code %d (output: %q)", code, out.String())
		}
		return out.String()
	}

	t.Run("explicit arguments, not os.Args", func(t *testing.T) {
		got := argumentLines(run("list", "--", "--foo", "bar"))
		if want := []string{`passthrough: ["--foo","bar"]`}; !slices.Equal(got, want) {
			t.Fatalf("arguments = %q, want %q", got, want)
		}
	})

	t.Run("a command run directly sees the boundary too", func(t *testing.T) {
		run("list", "--", "--foo", "bar") // an earlier run must not matter

		direct := func(args ...string) (string, error) {
			streams, _, out, _ := gencli.TestIOS()
			actions := NewActions("test")
			actions.IOS = streams
			err := gencli.NewCmdPetstore(actions).Run(context.Background(), append([]string{"petstore"}, args...))
			return out.String(), err
		}

		out, err := direct("list", "--", "--foo")
		if want := []string{`passthrough: ["--foo"]`}; err != nil || !slices.Equal(argumentLines(out), want) {
			t.Fatalf("arguments = %q (err %v), want %q", argumentLines(out), err, want)
		}
		// a leaf run on its own is its own root: RunCommand records the boundary before urfave/cli parses
		leaf := func(args ...string) (string, error) {
			streams, _, out, _ := gencli.TestIOS()
			actions := NewActions("test")
			actions.IOS = streams
			err := gencli.RunCommand(context.Background(), gencli.NewCmdPetstoreList(actions), append([]string{"list"}, args...))
			return out.String(), err
		}
		out, err = leaf("--", "--foo")
		if want := []string{`passthrough: ["--foo"]`}; err != nil || !slices.Equal(argumentLines(out), want) {
			t.Fatalf("leaf arguments = %q (err %v), want %q", argumentLines(out), err, want)
		}
		if _, err := leaf("extra"); err == nil || !strings.Contains(err.Error(), `unknown argument "extra"`) {
			t.Fatalf("leaf: error = %v, want an unknown argument error", err)
		}
		// urfave/cli keeps the terminator after a negative number; it is not an argument
		if _, err := direct("store", "order", "delete", "-1", "--"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// ...but a `--` given as data is (to a string argument: an integer one would reject it)
		if out, err := direct("user", "create-with-list", "--", "--"); err != nil || !strings.Contains(out, "invoked") {
			t.Fatalf("a literal -- value must bind, got %q (err %v)", out, err)
		}
	})
}
