package gen

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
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
		`if !c.Flags().Changed("id") { return BadUserInput("--id is required"`,
		// a flag with alternative sources is also satisfied when one of them provides a value, whatever
		// that value is (0 and false are real values)
		`if !c.Flags().Changed("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { return BadUserInput("--token is required (or set $TEST_TOKEN)"`,
		// global flags are checked in every command
		`if !c.Flags().Changed("region") { return BadUserInput("--region is required"`,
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
		`if !c.IsSet("id") { return BadUserInput("--id is required"`,
		`if !c.IsSet("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { return BadUserInput("--token is required (or set $TEST_TOKEN)"`,
		// the GlobalFlags literal is built as a local so the required global can be checked
		"globalFlags := GlobalFlags{",
		`if !c.IsSet("region") { return BadUserInput("--region is required"`,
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

func TestRequiredFlagMessage(t *testing.T) {
	for name, tt := range map[string]struct {
		sources []spec.AlternativeSource
		want    string
	}{
		"no sources":    {nil, "--token is required"},
		"env":           {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}}, "--token is required (or set $APP_TOKEN)"},
		"env then file": {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}}, "--token is required (or set $APP_TOKEN or config property $.auth.token)"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := requiredFlagMessage("token", tt.sources); got != tt.want {
				t.Errorf("requiredFlagMessage = %q, want %q", got, tt.want)
			}
		})
	}
}
