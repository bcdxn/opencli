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

// A required flag that has no default must be provided, as it must in every generated CLI (yargs
// enforces it with demandOption). Every one that is missing is collected and reported in one error.
func TestCLI_CobraRequiredFlags(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, requiredFlagsSpec))
	cmd := files["gencli/cmd_test_run.gen.go"]

	requireContains(t, "command flag", cmd,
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
	requireNotContains(t, "command flag", cmd,
		`Changed("mode")`,
		`Changed("note")`,
	)
	requireContains(t, "errors", files["gencli/errors.gen.go"], "func missingFlagsError(missing []missingFlag, usageFn UsageFunc) error")
}

func TestCLI_UrfaveRequiredFlags(t *testing.T) {
	files, err := CLI(cobraAliasesDoc(t, requiredFlagsSpec), GenCLIWithFramework(UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cmd := string(files["gencli/cmd_test_run.gen.go"])

	requireContains(t, "command flag", cmd,
		"var missing []missingFlag",
		`if !c.IsSet("id") { missing = append(missing, missingFlag{Name: "id", Hint: ""}) }`,
		`if !c.IsSet("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TEST_TOKEN"}}) { missing = append(missing, missingFlag{Name: "token", Hint: "or set $TEST_TOKEN"}) }`,
		`if !c.IsSet("region") { missing = append(missing, missingFlag{Name: "region", Hint: ""}) }`,
		"if err := missingFlagsError(missing,",
	)
	requireNotContains(t, "command flag", cmd,
		`IsSet("mode")`,
		`IsSet("note")`,
	)
	requireContains(t, "errors", string(files["gencli/errors.gen.go"]), "func missingFlagsError(missing []missingFlag, usageFn UsageFunc) error")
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
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", fw, err)
		}
		requireContains(t, string(fw), string(files["gencli/cmd_test_migrate.gen.go"]),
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
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		requireNotContains(t, string(fw), string(files["gencli/cmd_test_run.gen.go"]), "missingFlag")
		requireNotContains(t, string(fw), string(files["gencli/errors.gen.go"]), "missingFlag")
	}
}

func TestRequiredFlagHint(t *testing.T) {
	for name, tt := range map[string]struct {
		sources []spec.AlternativeSource
		want    string
	}{
		"no sources":    {nil, ""},
		"env":           {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}}, "or set $APP_TOKEN"},
		"env then file": {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}}, "or set $APP_TOKEN or config property $.auth.token"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := requiredFlagHint(tt.sources); got != tt.want {
				t.Errorf("requiredFlagHint = %q, want %q", got, tt.want)
			}
		})
	}
}
