package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

const goArgKindsSpec = `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test paint <colors>:
    args:
      - name: colors
        type: string
        required: true
        variadic: true
        choices:
          - value: red
          - value: blue
  test mix <base> <extras> -- <arguments>:
    args:
      - name: base
        type: string
        required: true
      - name: extras
        type: string
        variadic: true
        minItems: 2
        maxItems: 4
    passthrough:
      name: raw
  test only -- <arguments>:
    passthrough:
      name: raw
  test plain <id>:
    args:
      - name: id
        type: string
        required: true
`

func generateGoArgs(t *testing.T, fw gen.CLIFramework) map[string]string {
	t.Helper()
	files, err := gen.CLI(cobraAliasesDoc(t, goArgKindsSpec), gen.GenCLIWithFramework(fw))
	if err != nil {
		t.Fatalf("unexpected error generating %s CLI: %v", fw, err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

func TestCLI_CobraArgumentKinds(t *testing.T) {
	files := generateGoArgs(t, gen.CobraFramework)

	testutil.RequireContains(t, "params", files["gencli/params.gen.go"],
		"Colors []TestPaintColors",
		"Extras []string",
		"Raw []string",
		"Id string",
	)

	// variadic: every remaining positional value, validated against the choices
	testutil.RequireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
		"positional := args",
		"cmdArgs.Colors = append(cmdArgs.Colors, item)",
		"item := TestPaintColors(v)",
		"if !item.IsValid()",
	)

	// positional values come from before `--`, passthrough values from after it
	testutil.RequireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
		"c.ArgsLenAtDash()",
		"positional, passthrough = args[:dash], args[dash:]",
		"cmdArgs.Base = positional[0]",
		"cmdArgs.Extras = positional[1:]",
		"cmdArgs.Raw = passthrough",
	)

	// a command with only a passthrough argument must not leave `positional` unused
	testutil.RequireContains(t, "only", files["gencli/cmd_test_only.gen.go"], "_ = positional", "cmdArgs.Raw = passthrough")
	testutil.RequireNotContains(t, "only", files["gencli/cmd_test_only.gen.go"], "cmdArgs.Raw = positional")

	// commands without a passthrough argument do not look for `--`
	testutil.RequireNotContains(t, "plain", files["gencli/cmd_test_plain.gen.go"], "ArgsLenAtDash", "passthrough :=", "cmdArgs.Raw")
	testutil.RequireNotContains(t, "paint", files["gencli/cmd_test_paint.gen.go"], "ArgsLenAtDash")
}

func TestCLI_UrfaveArgumentKinds(t *testing.T) {
	files := generateGoArgs(t, gen.UrfaveCliFramework)

	testutil.RequireContains(t, "params", files["gencli/params.gen.go"],
		"Colors []TestPaintColors",
		"Extras []string",
		"Raw []string",
		"Id string",
	)
	testutil.RequireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
		"positional := positionalArgs(ctx, c)",
		"cmdArgs.Colors = append(cmdArgs.Colors, item)",
		"item := TestPaintColors(v)",
	)
	testutil.RequireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
		"positional, passthrough := splitAtDash(ctx, c)",
		"cmdArgs.Base = positional[0]",
		"cmdArgs.Extras = positional[1:]",
		"cmdArgs.Raw = passthrough",
	)
	testutil.RequireContains(t, "only", files["gencli/cmd_test_only.gen.go"], "_ = positional", "cmdArgs.Raw = passthrough")
	testutil.RequireNotContains(t, "plain", files["gencli/cmd_test_plain.gen.go"], "splitAtDash", "passthrough :=", "cmdArgs.Raw")

	// urfave/cli drops `--` from a command's arguments (but keeps it after a negative number), so where
	// it was is read from the root command's raw arguments, per command, with -1 meaning no terminator;
	// the split removes a retained one. No package state is involved.
	testutil.RequireContains(t, "run", string(files["gencli/run.gen.go"]),
		"func argsAfterDash(ctx context.Context, c *cli.Command) int",
		"func RunCommand(ctx context.Context, cmd *cli.Command, args []string) error",
		`positional[len(positional)-1] == "--"`,
		"func splitAtDash(ctx context.Context, c *cli.Command) (positional, passthrough []string)",
		"func RunArgs(ctx context.Context, actions ActionsInterface, args []string) int",
		"return RunArgs(ctx, actions, os.Args)",
	)
	testutil.RequireNotContains(t, "run", string(files["gencli/run.gen.go"]), "var argsAfterDash")
}

// The dash-tracking helpers are emitted even when no command has a passthrough argument: urfave/cli
// can leave the `--` terminator in a command's arguments (after a negative number such as `-1`), and
// every command needs the recorded boundary to tell the terminator from a value.
func TestCLI_UrfaveAlwaysTracksDash(t *testing.T) {
	doc := cobraAliasesDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run <id>:
    args:
      - name: id
        type: string
        variadic: true
`)
	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "run", string(files["gencli/run.gen.go"]),
		"func splitAtDash(ctx context.Context, c *cli.Command)",
		"func positionalArgs(ctx context.Context, c *cli.Command) []string",
	)
	testutil.RequireContains(t, "run cmd", string(files["gencli/cmd_test_run.gen.go"]), "positional := positionalArgs(ctx, c)")
}

// Generated Go CLIs enforce the same thing yargs does: a required positional argument must be given (a
// required variadic one at least once), and a missing one is reported through BadUserInput, which runs
// the action's UsageFunc. A required passthrough argument is left to the action, which may fire its own
// usage or error helpers. minItems and maxItems are enforced in TestCLI_GoEnforcesVariadicBounds.
func TestCLI_GoEnforcesRequiredPositionalArguments(t *testing.T) {
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files := generateGoArgs(t, fw)

			// required: enforced, reported through BadUserInput and the action's UsageFunc
			testutil.RequireContains(t, "plain", files["gencli/cmd_test_plain.gen.go"],
				"if len(positional) <= 0 {",
				`BadUserInput("missing required argument: <id>"`,
				"a.UsageFunc(getSpecTestPlainCmd())",
			)
			testutil.RequireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
				"if len(positional) <= 0 {", `"missing required argument: <colors>"`)
			testutil.RequireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
				"if len(positional) <= 0 {", `"missing required argument: <base>"`)

			// the check runs before any value is read, so the action never sees a missing required argument
			plain := files["gencli/cmd_test_plain.gen.go"]
			if strings.Index(plain, "missing required argument") > strings.Index(plain, "cmdArgs := ") {
				t.Error("the required argument check must run before the arguments are collected")
			}

			// not enforced as required: the optional variadic and the passthrough
			mix := files["gencli/cmd_test_mix.gen.go"]
			testutil.RequireNotContains(t, "mix", mix, "missing required argument: <extras>", "missing required argument: <raw>", "len(positional) <= 1", "len(passthrough)")
			testutil.RequireNotContains(t, "only", files["gencli/cmd_test_only.gen.go"], "missing required argument")

			// no framework-level argument validators (they would bypass BadUserInput and UsageFunc)
			for _, name := range []string{"gencli/cmd_test_mix.gen.go", "gencli/cmd_test_paint.gen.go", "gencli/cmd_test_plain.gen.go", "gencli/cmd_test_only.gen.go"} {
				testutil.RequireNotContains(t, name, files[name], "MinimumNArgs", "ExactArgs", "RangeArgs", "cobra.NoArgs", "cobra.ArbitraryArgs")
			}
		})
	}
}

// A command without required arguments gets no check (and no explanatory comment).
func TestCLI_GoOptionalArgumentsGetNoCheck(t *testing.T) {
	doc := cobraAliasesDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [id]:
    args:
      - name: id
        type: string
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		testutil.RequireNotContains(t, string(fw), string(files["gencli/cmd_test_run.gen.go"]), "missing required argument", "A required positional argument must be given")
	}
}

// minItems and maxItems of a variadic argument are enforced before the action runs and reported through
// BadUserInput like a missing required argument. An argument given no values is "not supplied": only
// `required` demands a value then, as for flags.
func TestCLI_GoEnforcesVariadicBounds(t *testing.T) {
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files := generateGoArgs(t, fw)

			mix := files["gencli/cmd_test_mix.gen.go"]
			testutil.RequireContains(t, "mix", mix,
				"if n := len(positional) - 1; n > 0 && n < 2 {",
				`"argument <extras> needs at least 2 value(s), got "+strconv.Itoa(n)`,
				"if n := len(positional) - 1; n > 4 {",
				`"argument <extras> accepts at most 4 value(s), got "+strconv.Itoa(n)`,
				"a.UsageFunc(getSpecTestMixCmd())",
			)
			if strings.Index(mix, "accepts at most") > strings.Index(mix, "cmdArgs := ") {
				t.Error("the bounds checks must run before the arguments are collected")
			}

			// unbounded variadics and scalars get no bounds check
			for _, name := range []string{"gencli/cmd_test_paint.gen.go", "gencli/cmd_test_plain.gen.go"} {
				testutil.RequireNotContains(t, name, files[name], "value(s)")
			}
		})
	}
}
