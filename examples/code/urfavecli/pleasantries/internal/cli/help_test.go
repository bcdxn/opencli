package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"pleasantriescli/internal/gencli"
)

// run executes the CLI with args and returns its exit code and what it printed to stdout.
func run(t *testing.T, args ...string) (int, string) {
	t.Helper()

	streams, _, out, _ := gencli.TestIOS()
	actions := NewActions("test")
	actions.IOS = streams

	original := os.Args
	os.Args = append([]string{"pleasantries"}, args...)
	t.Cleanup(func() { os.Args = original })

	return gencli.Run(context.Background(), actions), out.String()
}

// The pleasantries spec declares no global flags, so help has no global flags section.
func TestHelpWithoutGlobalFlagsHasNoGlobalSection(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"greet", "--help"}, {"greet"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, out := run(t, args...)
			if !strings.Contains(out, "USAGE:") {
				t.Fatalf("expected help or usage output, got:\n%s", out)
			}
			if strings.Contains(out, "GLOBAL FLAGS") {
				t.Errorf("expected no global flags section in:\n%s", out)
			}
		})
	}
}

// A flag's default and additional aliases are listed beneath its description.
func TestHelpShowsDefaultAndAdditionalAliases(t *testing.T) {
	_, out := run(t, "greet", "--help")
	for _, want := range []string{`(default "english")`, "Also: --locale"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
}
