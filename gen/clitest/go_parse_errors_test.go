package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// An error the framework returns while parsing the command line (an unknown command or flag, a value
// a flag cannot hold) is bad user input. A leaf command records that its action started, and the
// runner only falls back to the internal error code once it has: an error from the action stays
// an internal error.
func TestCLI_GoParseErrorsAreBadUserInput(t *testing.T) {
	doc := cobraAliasesDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: port
        type: integer
`)
	for _, tc := range []struct {
		fw      gen.CLIFramework
		leaf    string
		started string
	}{
		{gen.CobraFramework, "gencli/cmd_test_run.gen.go", "RunE: func(c *cobra.Command, args []string) error { actionStarted = true"},
		{gen.UrfaveCliFramework, "gencli/cmd_test_run.gen.go", "Action: func(ctx context.Context, c *cli.Command) error { actionStarted = true"},
	} {
		t.Run(string(tc.fw), func(t *testing.T) {
			files, err := gen.CLI(doc, gen.GenCLIWithFramework(tc.fw))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			testutil.RequireContains(t, "leaf command", string(files[tc.leaf]), tc.started)
			// the group's own "subcommand is required" action is not an action that ran
			testutil.RequireNotContains(t, "group command", string(files["gencli/cmd_test.gen.go"]), "actionStarted")

			run := string(files["gencli/run.gen.go"])
			testutil.RequireContains(t, "run", run,
				"var actionStarted bool",
				"actionStarted = false",
				"if !actionStarted { return ExitCodeBadUserInputErr }",
			)
			// the classification comes after a CLIError keeps its own code, and before the internal fallback
			cli := strings.Index(run, "return cliErr.Code")
			parse := strings.Index(run, "if !actionStarted")
			internal := strings.Index(run, "return ExitCodeInternalErr")
			if !(cli >= 0 && cli < parse && parse < internal) {
				t.Errorf("expected CLIError, then parse errors, then the internal fallback; got offsets %d, %d, %d", cli, parse, internal)
			}
		})
	}
}
