package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

const requiredFlagsSpec = `
global:
  flags:
    - name: region
      type: string
      required: true
      summary: Region
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: id
        type: integer
        required: true
      - name: mode
        type: string
        required: true
        default: fast
      - name: token
        type: string
        required: true
        alternativeSources:
          - "$TEST_TOKEN"
      - name: note
        type: string
`

// A required flag that has no default must be provided, as it must in every generated CLI (yargs
// enforces it with demandOption). Every one that is missing is collected and reported in one error.
func TestCLI_CobraRequiredFlags(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, requiredFlagsSpec))
	cmd := files["gencli/cmd_test_run.gen.go"]

	testutil.RequireContains(t, "command flag", cmd,
		"var missing []missingFlag",
		`if !c.Flags().Changed("id") { missing = append(missing, missingFlag{Name: "id", Hint: ""}) }`,
		// a flag with alternative sources is also satisfied when one of them provides a value, whatever
		// that value is (0 and false are real values), and the error says how else to set it
		`if !c.Flags().Changed("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { missing = append(missing, missingFlag{Name: "token", Hint: "or set $TEST_TOKEN"}) }`,
		// global flags are checked in every command, in the same error
		`if !c.Flags().Changed("region") { missing = append(missing, missingFlag{Name: "region", Hint: ""}) }`,
		"if err := missingFlagsError(missing,",
	)
	// a default satisfies a required flag, and optional flags are never checked
	testutil.RequireNotContains(t, "command flag", cmd,
		`Changed("mode")`,
		`Changed("note")`,
	)
	testutil.RequireContains(t, "errors", files["gencli/errors.gen.go"], "func missingFlagsError(missing []missingFlag, usageFn UsageFunc) error")
}

func TestCLI_UrfaveRequiredFlags(t *testing.T) {
	files, err := gen.CLI(cobraAliasesDoc(t, requiredFlagsSpec), gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cmd := string(files["gencli/cmd_test_run.gen.go"])

	testutil.RequireContains(t, "command flag", cmd,
		"var missing []missingFlag",
		`if !c.IsSet("id") { missing = append(missing, missingFlag{Name: "id", Hint: ""}) }`,
		`if !c.IsSet("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { missing = append(missing, missingFlag{Name: "token", Hint: "or set $TEST_TOKEN"}) }`,
		`if !c.IsSet("region") { missing = append(missing, missingFlag{Name: "region", Hint: ""}) }`,
		"if err := missingFlagsError(missing,",
	)
	testutil.RequireNotContains(t, "command flag", cmd,
		`IsSet("mode")`,
		`IsSet("note")`,
	)
	testutil.RequireContains(t, "errors", string(files["gencli/errors.gen.go"]), "func missingFlagsError(missing []missingFlag, usageFn UsageFunc) error")
}

// A command with a required global flag but no flags of its own still checks it, once per command.
func TestCLI_RequiredGlobalFlagInCommandWithoutFlags(t *testing.T) {
	doc := cobraAliasesDoc(t, `
global:
  flags:
    - name: token
      type: string
      required: true
commands:
  test {command} <arguments> [flags]:
    kind: group
  test migrate [flags]:
    summary: takes no flags
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", fw, err)
		}
		testutil.RequireContains(t, string(fw), string(files["gencli/cmd_test_migrate.gen.go"]),
			`missing = append(missing, missingFlag{Name: "token", Hint: ""})`,
			"if err := missingFlagsError(missing,",
		)
	}
}

// The helper (and its error type) only exist in CLIs that have a required flag, so other specs keep
// their generated code unchanged.
func TestCLI_NoRequiredFlagsNoChecks(t *testing.T) {
	doc := cobraAliasesDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: note
        type: string
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		testutil.RequireNotContains(t, string(fw), string(files["gencli/cmd_test_run.gen.go"]), "missingFlag")
		testutil.RequireNotContains(t, string(fw), string(files["gencli/errors.gen.go"]), "missingFlag")
	}
}
