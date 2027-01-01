package cli

import (
	"strings"
	"testing"
)

// Help lists the global flags in their own section on every command, and says for each flag whether
// it is required and where else its value can come from.
func TestHelpListsGlobalFlagsAndFlagNotes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			"root help lists global flags",
			[]string{"--help"},
			[]string{"GLOBAL FLAGS:", "-v, --verbose count", "increase output verbosity"},
		},
		{
			"group help lists global flags",
			[]string{"pet", "--help"},
			[]string{"GLOBAL FLAGS:", "--verbose"},
		},
		{
			"a required flag is marked required",
			[]string{"pet", "get", "--help"},
			[]string{"FLAGS:", "--id integer", "(required)", "GLOBAL FLAGS:"},
		},
		{
			"alternative sources are listed",
			[]string{"user", "login", "--help"},
			[]string{"[env: PETSTORE_USER, file: $.auth.user]", "[env: PETSTORE_PASS, file: $.auth.pass]"},
		},
		{
			"usage after a bad invocation lists global flags too",
			[]string{"pet", "get"},
			[]string{"error: --id is required", "(required)", "GLOBAL FLAGS:", "--verbose"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, out := runPetstore(t, tt.args...)
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("expected %q in output:\n%s", want, out)
				}
			}
		})
	}
}

// A flag that is not required and has no alternative source gets no note, and the global flags
// section is not repeated for the flags of a command. (The global `--include` flag does declare an
// alternative source, so only the command's own section is checked for one.)
func TestHelpOmitsNotesThatDoNotApply(t *testing.T) {
	_, out := runPetstore(t, "pet", "delete", "--help")
	commandFlags, _, _ := strings.Cut(out, "GLOBAL FLAGS:")
	if strings.Contains(commandFlags, "[env:") {
		t.Errorf("expected no alternative sources in:\n%s", out)
	}
	if got := strings.Count(out, "GLOBAL FLAGS:"); got != 1 {
		t.Errorf("expected the global flags section once, got %d in:\n%s", got, out)
	}
}
