package gen

import "testing"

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
          - type: $ENV
            property: TEST_TOKEN
      - name: note
        type: string
`

// A required flag that has no default and no alternative source must be given on the command line,
// as it must in every generated CLI (yargs enforces it with demandOption).
func TestCLI_CobraRequiredFlags(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, requiredFlagsSpec))
	cmd := files["gencli/cmd_test_run.gen.go"]

	requireContains(t, "command flag", cmd,
		`if !c.Flags().Changed("id") { return BadUserInput("missing required flag: --id"`,
		// a flag with alternative sources is also satisfied when one of them provides a value, whatever
		// that value is (0 and false are real values)
		`if !c.Flags().Changed("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { return BadUserInput("missing required flag: --token"`,
		// global flags are checked in every command
		`if !c.Flags().Changed("region") { return BadUserInput("missing required flag: --region"`,
	)
	// a default satisfies a required flag, and optional flags are never checked
	requireNotContains(t, "command flag", cmd,
		`Changed("mode")`,
		`Changed("note")`,
	)
}

func TestCLI_UrfaveRequiredFlags(t *testing.T) {
	files, err := CLI(cobraAliasesDoc(t, requiredFlagsSpec), GenCLIWithFramework(UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cmd := string(files["gencli/cmd_test_run.gen.go"])

	requireContains(t, "command flag", cmd,
		`if !c.IsSet("id") { return BadUserInput("missing required flag: --id"`,
		`if !c.IsSet("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { return BadUserInput("missing required flag: --token"`,
		// the GlobalFlags literal is built as a local so the required global can be checked
		"globalFlags := GlobalFlags{",
		`if !c.IsSet("region") { return BadUserInput("missing required flag: --region"`,
	)
	requireNotContains(t, "command flag", cmd,
		`IsSet("mode")`,
		`IsSet("note")`,
	)
}

// Specs without required flags keep their generated code unchanged.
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
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		requireNotContains(t, string(fw), string(files["gencli/cmd_test_run.gen.go"]), "missing required flag")
	}
}
