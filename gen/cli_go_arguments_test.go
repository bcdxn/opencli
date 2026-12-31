package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestGoArgTypes(t *testing.T) {
	tests := []struct {
		name     string
		arg      spec.ArgumentItem
		typeName string
		want     string
	}{
		{"plain", spec.ArgumentItem{}, "", "string"},
		{"variadic", spec.ArgumentItem{Variadic: true}, "", "[]string"},
		{"passthrough", spec.ArgumentItem{Passthrough: true}, "", "[]string"},
		{"choices", spec.ArgumentItem{}, "Color", "Color"},
		{"variadic choices", spec.ArgumentItem{Variadic: true}, "Color", "[]Color"},
		{"passthrough ignores choices", spec.ArgumentItem{Passthrough: true}, "Color", "[]string"},
		{"integer", spec.ArgumentItem{Type: "integer"}, "", "int64"},
		{"number", spec.ArgumentItem{Type: "number"}, "", "float64"},
		{"boolean", spec.ArgumentItem{Type: "boolean"}, "", "bool"},
		{"variadic integer", spec.ArgumentItem{Type: "integer", Variadic: true}, "", "[]int64"},
		{"variadic boolean", spec.ArgumentItem{Type: "boolean", Variadic: true}, "", "[]bool"},
		{"passthrough is always strings", spec.ArgumentItem{Type: "integer", Passthrough: true}, "", "[]string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goArgFieldType(tt.arg, tt.typeName); got != tt.want {
				t.Errorf("goArgFieldType = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPositionalArgIndexes(t *testing.T) {
	// passthrough arguments are not positional, wherever they are declared
	args := []spec.ArgumentItem{{Name: "a"}, {Name: "rest", Passthrough: true}, {Name: "b"}, {Name: "c", Variadic: true}}
	got := positionalArgIndexes(args)
	want := []int{0, -1, 1, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("positionalArgIndexes = %v, want %v", got, want)
		}
	}
}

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

func generateGoArgs(t *testing.T, fw CLIFramework) map[string]string {
	t.Helper()
	files, err := CLI(cobraAliasesDoc(t, goArgKindsSpec), GenCLIWithFramework(fw))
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
	files := generateGoArgs(t, CobraFramework)

	requireContains(t, "params", files["gencli/params.gen.go"],
		"Colors []TestPaintColors",
		"Extras []string",
		"Raw []string",
		"Id string",
	)

	// variadic: every remaining positional value, validated against the choices
	requireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
		"positional := args",
		"cmdArgs.Colors = append(cmdArgs.Colors, item)",
		"item := TestPaintColors(v)",
		"if !item.IsValid()",
	)

	// positional values come from before `--`, passthrough values from after it
	requireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
		"c.ArgsLenAtDash()",
		"positional, passthrough = args[:dash], args[dash:]",
		"cmdArgs.Base = positional[0]",
		"cmdArgs.Extras = positional[1:]",
		"cmdArgs.Raw = passthrough",
	)

	// a command with only a passthrough argument must not leave `positional` unused
	requireContains(t, "only", files["gencli/cmd_test_only.gen.go"], "_ = positional", "cmdArgs.Raw = passthrough")
	requireNotContains(t, "only", files["gencli/cmd_test_only.gen.go"], "cmdArgs.Raw = positional")

	// commands without a passthrough argument do not look for `--`
	requireNotContains(t, "plain", files["gencli/cmd_test_plain.gen.go"], "ArgsLenAtDash", "passthrough :=", "cmdArgs.Raw")
	requireNotContains(t, "paint", files["gencli/cmd_test_paint.gen.go"], "ArgsLenAtDash")
}

func TestCLI_UrfaveArgumentKinds(t *testing.T) {
	files := generateGoArgs(t, UrfaveCliFramework)

	requireContains(t, "params", files["gencli/params.gen.go"],
		"Colors []TestPaintColors",
		"Extras []string",
		"Raw []string",
		"Id string",
	)
	requireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
		"positional := positionalArgs(ctx, c)",
		"cmdArgs.Colors = append(cmdArgs.Colors, item)",
		"item := TestPaintColors(v)",
	)
	requireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
		"positional, passthrough := splitAtDash(ctx, c)",
		"cmdArgs.Base = positional[0]",
		"cmdArgs.Extras = positional[1:]",
		"cmdArgs.Raw = passthrough",
	)
	requireContains(t, "only", files["gencli/cmd_test_only.gen.go"], "_ = positional", "cmdArgs.Raw = passthrough")
	requireNotContains(t, "plain", files["gencli/cmd_test_plain.gen.go"], "splitAtDash", "passthrough :=", "cmdArgs.Raw")

	// urfave/cli drops `--` from a command's arguments (but keeps it after a negative number), so where
	// it was is read from the root command's raw arguments, per command, with -1 meaning no terminator;
	// the split removes a retained one. No package state is involved.
	requireContains(t, "run", string(files["gencli/run.gen.go"]),
		"func argsAfterDash(ctx context.Context, c *cli.Command) int",
		"func RunCommand(ctx context.Context, cmd *cli.Command, args []string) error",
		`positional[len(positional)-1] == "--"`,
		"func splitAtDash(ctx context.Context, c *cli.Command) (positional, passthrough []string)",
		"func RunArgs(ctx context.Context, actions ActionsInterface, args []string) int",
		"return RunArgs(ctx, actions, os.Args)",
	)
	requireNotContains(t, "run", string(files["gencli/run.gen.go"]), "var argsAfterDash")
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
	files, err := CLI(doc, GenCLIWithFramework(UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireContains(t, "run", string(files["gencli/run.gen.go"]),
		"func splitAtDash(ctx context.Context, c *cli.Command)",
		"func positionalArgs(ctx context.Context, c *cli.Command) []string",
	)
	requireContains(t, "run cmd", string(files["gencli/cmd_test_run.gen.go"]), "positional := positionalArgs(ctx, c)")
}

// Generated Go CLIs enforce the same thing yargs does: a required positional argument must be given (a
// required variadic one at least once), and a missing one is reported through BadUserInput, which runs
// the action's UsageFunc. A required passthrough argument is left to the action, which may fire its own
// usage or error helpers. minItems and maxItems are enforced in TestCLI_GoEnforcesVariadicBounds.
func TestCLI_GoEnforcesRequiredPositionalArguments(t *testing.T) {
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files := generateGoArgs(t, fw)

			// required: enforced, reported through BadUserInput and the action's UsageFunc
			requireContains(t, "plain", files["gencli/cmd_test_plain.gen.go"],
				"if len(positional) <= 0 {",
				`BadUserInput("missing required argument: <id>"`,
				"a.UsageFunc(getSpecTestPlainCmd())",
			)
			requireContains(t, "paint", files["gencli/cmd_test_paint.gen.go"],
				"if len(positional) <= 0 {", `"missing required argument: <colors>"`)
			requireContains(t, "mix", files["gencli/cmd_test_mix.gen.go"],
				"if len(positional) <= 0 {", `"missing required argument: <base>"`)

			// the check runs before any value is read, so the action never sees a missing required argument
			plain := files["gencli/cmd_test_plain.gen.go"]
			if strings.Index(plain, "missing required argument") > strings.Index(plain, "cmdArgs := ") {
				t.Error("the required argument check must run before the arguments are collected")
			}

			// not enforced as required: the optional variadic and the passthrough
			mix := files["gencli/cmd_test_mix.gen.go"]
			requireNotContains(t, "mix", mix, "missing required argument: <extras>", "missing required argument: <raw>", "len(positional) <= 1", "len(passthrough)")
			requireNotContains(t, "only", files["gencli/cmd_test_only.gen.go"], "missing required argument")

			// no framework-level argument validators (they would bypass BadUserInput and UsageFunc)
			for _, name := range []string{"gencli/cmd_test_mix.gen.go", "gencli/cmd_test_paint.gen.go", "gencli/cmd_test_plain.gen.go", "gencli/cmd_test_only.gen.go"} {
				requireNotContains(t, name, files[name], "MinimumNArgs", "ExactArgs", "RangeArgs", "cobra.NoArgs", "cobra.ArbitraryArgs")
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
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		requireNotContains(t, string(fw), string(files["gencli/cmd_test_run.gen.go"]), "missing required argument", "A required positional argument must be given")
	}
}

// minItems and maxItems of a variadic argument are enforced before the action runs and reported through
// BadUserInput like a missing required argument. An argument given no values is "not supplied": only
// `required` demands a value then, as for flags.
func TestCLI_GoEnforcesVariadicBounds(t *testing.T) {
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files := generateGoArgs(t, fw)

			mix := files["gencli/cmd_test_mix.gen.go"]
			requireContains(t, "mix", mix,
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
				requireNotContains(t, name, files[name], "value(s)")
			}
		})
	}
}

func TestNewGoArgEntry_Bounds(t *testing.T) {
	got := newGoArgEntry(spec.ArgumentItem{Name: "f", Variadic: true, MinItems: 1, MaxItems: 3}, 0, "Cmd")
	if got.MinItems != 1 || got.MaxItems != 3 {
		t.Errorf("variadic bounds = %d, %d; want 1, 3", got.MinItems, got.MaxItems)
	}
	got = newGoArgEntry(spec.ArgumentItem{Name: "f", MinItems: 1, MaxItems: 3}, 0, "Cmd")
	if got.MinItems != 0 || got.MaxItems != 0 {
		t.Errorf("a non-variadic argument must not carry bounds, got %d, %d", got.MinItems, got.MaxItems)
	}
}
