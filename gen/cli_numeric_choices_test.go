package gen

import (
	"strings"
	"testing"
)

const numericChoicesSpec = `
global:
  flags:
    - name: depth
      type: integer
      choices:
        - value: 1
        - value: 2
commands:
  test run [flags]:
    flags:
      - name: size
        type: integer
        choices:
          - value: 10
          - value: 25
        alternativeSources:
          - "$TEST_SIZE"
      - name: ratio
        type: number
        variadic: true
        choices:
          - value: 0.5
          - value: 1.5
      - name: fast
        type: boolean
        choices:
          - value: true
`

// An integer, number or boolean flag with choices is checked against them in every framework, like a
// string flag: a value from the command line or an alternative source that is not a choice is bad user
// input. Such a flag keeps its plain type (no generated enum), so the value is checked as a number. The
// check runs only when the flag was given, so an unset flag is not rejected for being zero.
func TestCLI_NumericAndBooleanFlagChoices(t *testing.T) {
	doc := cobraAliasesDoc(t, numericChoicesSpec)

	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files, err := CLI(doc, GenCLIWithFramework(fw))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			cmd := string(files["gencli/cmd_test_run.gen.go"])
			params := string(files["gencli/params.gen.go"])
			set := "c.Flags().Changed"
			if fw == UrfaveCliFramework {
				set = "c.IsSet"
			}

			for _, want := range []string{
				// scalar integer, with an alternative source: given on the command line or by the source
				"if " + set + `("size") || altSourceGiven(`,
				"!argIn(cmdFlags.Size, 10, 25)",
				`"invalid value for --size flag: "+valueText(cmdFlags.Size)`,
				// variadic number: each element
				"for _, v := range cmdFlags.Ratio {",
				"!argIn(v, 0.5, 1.5)",
				// boolean
				"!argIn(cmdFlags.Fast, true)",
				// global flag
				"if " + set + `("depth")`,
				"!argIn(globalFlags.Depth, 1, 2)",
			} {
				if !containsNormalized(cmd, want) {
					t.Errorf("cmd_test_run.gen.go missing %q\n%s", want, cmd)
				}
			}
			// No enum types for them, and no check of a zero value.
			requireNotContains(t, "params.gen.go", params, "TestRunSize", "TestRunRatio", "TestRunFast")
			if strings.Contains(cmd, `cmdFlags.Size != ""`) {
				t.Errorf("a numeric flag must not use the string check\n%s", cmd)
			}
			requireContains(t, "values.gen.go", string(files["gencli/values.gen.go"]), "func argIn[T comparable](")
		})
	}

	t.Run("yargs", func(t *testing.T) {
		files, err := CLI(doc, GenCLIWithFramework(YargsFramework))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		cmd := string(files["gencli/cmd-test-run.gen.ts"])
		run := string(files["gencli/run.gen.ts"])
		params := string(files["gencli/params.gen.ts"])

		// The choices are registered as numbers and booleans, so yargs checks the command line...
		requireContains(t, "cmd-test-run.gen.ts", cmd, "choices: [10, 25]", "choices: [0.5, 1.5]", "choices: [true]")
		requireContains(t, "run.gen.ts", run, "choices: [1, 2]")
		// ...and a value from an alternative source is checked with assertChoice, keeping its type.
		requireContains(t, "cmd-test-run.gen.ts", cmd,
			`assertChoice("size", (resolveNumberFlag(argv, ["size"], [{ type: "$ENV", property: "TEST_SIZE" }])) as number | undefined, ["10", "25"])`,
			"assertChoice,",
		)
		requireNotContains(t, "params.gen.ts", params, "enum TestRunSize", "enum TestRunRatio")
	})
}
