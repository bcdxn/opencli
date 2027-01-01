package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

const goTypedArgsSpec = `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test add <count> <ratio> <on> <levels> <modes>:
    args:
      - name: count
        type: integer
        required: true
      - name: ratio
        type: number
        required: true
      - name: on
        type: boolean
        required: true
      - name: levels
        type: integer
        variadic: true
        choices:
          - value: 1
          - value: 2
      - name: modes
        type: string
        variadic: true
  test opt [size] [on]:
    args:
      - name: size
        type: number
        default: 2.5
      - name: on
        type: boolean
        default: false
`

// Positional integer, number and boolean arguments reach a Go action as int64, float64 and bool (and
// slices of them), parsed by generated code that reports a bad value as bad user input before the
// action runs. Choices on such an argument are checked against the parsed value, and defaults have the
// argument's own type.
func TestCLI_GoTypedArguments(t *testing.T) {
	doc := cobraAliasesDoc(t, goTypedArgsSpec)

	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			params := string(files["gencli/params.gen.go"])
			add := string(files["gencli/cmd_test_add.gen.go"])
			opt := string(files["gencli/cmd_test_opt.gen.go"])
			args := string(files["gencli/values.gen.go"])

			for _, want := range []string{"Count  int64", "Ratio  float64", "On     bool", "Levels []int64", "Modes  []string", "Size float64"} {
				if !containsNormalized(params, want) {
					t.Errorf("params.gen.go missing field %q\n%s", want, params)
				}
			}
			// Only string arguments with choices become enums.
			if strings.Contains(params, "TestAddLevels") {
				t.Errorf("an integer argument with choices must stay a plain int64 slice\n%s", params)
			}

			testutil.RequireContains(t, "cmd_test_add", add,
				`parseIntegerArg(positional[0])`,
				`" (expected an integer)"`,
				`parseNumberArg(positional[1])`,
				`" (expected a number)"`,
				`parseBooleanArg(positional[2])`,
				`" (expected true or false)"`,
				"cmdArgs.Count = v",
				// a variadic integer argument is parsed per value, and checked against its choices
				"for _, text := range positional[3:] {",
				"argIn(v, 1, 2)",
				"cmdArgs.Levels = append(cmdArgs.Levels, v)",
				"cmdArgs.Modes = positional[4:]",
			)
			// Defaults have the argument's own type.
			testutil.RequireContains(t, "cmd_test_opt", opt, "cmdArgs.Size = 2.5", "cmdArgs.On = false")

			// The helpers exist because arguments are typed.
			testutil.RequireContains(t, "values.gen.go", args,
				"func parseIntegerArg(s string) (int64, bool)",
				"func parseNumberArg(s string) (float64, bool)",
				"func parseBooleanArg(s string) (bool, bool)",
				"func argIn[T comparable](",
			)
		})
	}
}

// The parse helpers are only emitted when a positional argument needs them.
func TestCLI_GoArgsHelperFileOnlyWithTypedArguments(t *testing.T) {
	doc := cobraAliasesDoc(t, goArgKindsSpec)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", fw, err)
		}
		if _, ok := files["gencli/values.gen.go"]; ok {
			t.Errorf("%s: values.gen.go must not be emitted when every argument is a string", fw)
		}
	}
}
