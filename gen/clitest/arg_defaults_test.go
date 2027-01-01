package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

const argDefaultsSpec = `
commands:
  test run [flags]:
    args:
      - name: path
        default: ./x.json
      - name: count
        type: integer
        default: 5
      - name: mode
        default: fast
        choices:
          - value: fast
          - value: slow
      - name: label
      - name: rest
        variadic: true
`

// An omitted optional argument takes its default in every framework, as a value of the argument's own
// type (an int64 in Go and a number in yargs for an integer argument) or, for a string argument with
// choices, through its enum type. Arguments without a default, and variadic ones, are untouched.
func TestCLI_ArgumentDefaults(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)

	goWants := []string{
		`cmdArgs.Path = "./x.json"`,
		`cmdArgs.Count = 5`,
		`cmdArgs.Mode = TestRunMode("fast")`,
	}
	cobra := generateCobra(t, doc)
	testutil.RequireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], goWants...)
	testutil.RequireNotContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `cmdArgs.Label = "`)

	urfave, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "urfave command", string(urfave["gencli/cmd_test_run.gen.go"]), goWants...)
	testutil.RequireNotContains(t, "urfave command", string(urfave["gencli/cmd_test_run.gen.go"]), `cmdArgs.Label = "`)

	yargs, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.gen.ts"]),
		`: "./x.json";`,
		`_conv_count(_rest.shift() as string) : 5;`,
		`_conv_mode(_rest.shift() as string) : "fast";`,
		`_conv_label(_rest.shift() as string) : undefined;`,
	)
}

// Generated help lists an argument's default beside its summary.
func TestCLI_ArgumentDefaultsInHelp(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)

	cobra := generateCobra(t, doc)
	testutil.RequireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `Default: "./x.json"`, `Default: 5`)
	testutil.RequireContains(t, "cobra help", cobra["gencli/help.gen.go"], "func argDefaultText(arg spec.ArgumentItem) string")

	yargs, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.gen.ts"]),
		`defaultText: "(default \"./x.json\")"`, `defaultText: "(default 5)"`)
}

// The default reaches the generated yargs handler whatever Go numeric type the document carries it in:
// before, an `int` default produced no literal and the action received `undefined`.
func TestCLI_YargsArgumentDefaultFromUnnormalizedDocument(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)
	// Replace the codec-normalized defaults with the types a hand-built document would carry.
	for i := range doc.Commands.Commands {
		cmd := doc.Commands.Commands[i]
		for j := range cmd.Args {
			if cmd.Args[j].Name == "count" {
				cmd.Args[j].Default = 5 // int, not the int64 the codec produces
			}
		}
	}
	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "yargs command", string(files["gencli/cmd-test-run.gen.ts"]), `_conv_count(_rest.shift() as string) : 5;`)
}

// A choice or default written as a large number reads the same in the generated code whichever
// decoder produced it: JSON gives a float64, which fmt would print as 1e+06.
func TestCLI_ChoicesAndDefaultsOfLargeNumbersAreCanonical(t *testing.T) {
	doc, err := codec.UnmarshalJSON([]byte(`{
  "opencliVersion": "` + spec.SchemaVersion + `",
  "info": {"title": "T", "version": "1.0.0", "binary": "test"},
  "commands": {
    "test run": {
      "args": [{"name": "limit", "type": "integer", "default": 1000000, "choices": [{"value": 1000000}, {"value": 2000000}]}]
    }
  }
}`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	cobra := generateCobra(t, doc)
	// An integer argument is an int64 whose choices are checked as numbers, in plain decimal notation.
	testutil.RequireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `cmdArgs.Limit = 1000000`, `argIn(v, 1000000, 2000000)`)
	testutil.RequireNotContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], "e+06")
	testutil.RequireNotContains(t, "cobra params", cobra["gencli/params.gen.go"], "TestRunLimit", "e+06")

	yargs, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireNotContains(t, "yargs", string(yargs["gencli/cmd-test-run.gen.ts"]), "e+06")
}
