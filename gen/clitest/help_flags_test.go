package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

const helpFlagsDoc = `
global:
  flags:
    - name: help
      type: boolean
    - name: token
      type: string
      required: true
      summary: API token
      aliases: [t]
      alternativeSources:
        - "$REPRO_TOKEN"
        - "$.auth.token"
    - name: region
      type: string
      default: us
commands:
  test {command} [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: port
        type: integer
        default: 8080
        required: true
        alternativeSources:
          - "$REPRO_PORT"
`

// The generated Go help data carries required, alternative sources and the global flags.
func TestCLI_GoHelpDataCarriesFlagNotesAndGlobalFlags(t *testing.T) {
	doc := countDoc(t, helpFlagsDoc)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		testutil.RequireContains(t, string(fw)+" command", string(files["gencli/cmd_test_run.gen.go"]),
			`Required: true,`,
			`AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_PORT"}},`)
		help := string(files["gencli/help.gen.go"])
		testutil.RequireContains(t, string(fw)+" help", help,
			"func specGlobalFlags() []spec.FlagItem {",
			`Name: "token",`, `Summary: "API token",`, `Aliases: []string{"t"},`,
			`AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}},`,
			`Name: "region",`, `Default: "us",`)
		testutil.RequireNotContains(t, string(fw)+" help", help, `Name: "help",`)
	}
}

// Without global flags, the generated Go help data declares none.
func TestCLI_GoHelpDataWithoutGlobalFlags(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} [flags]:
    kind: group
  test run [flags]:
    summary: Run
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		testutil.RequireContains(t, string(fw), string(files["gencli/help.gen.go"]),
			"func specGlobalFlags() []spec.FlagItem {\n\treturn nil\n}")
	}
}

// The yargs help data carries the notes of command flags and the global flags.
func TestCLI_YargsHelpDataCarriesFlagNotesAndGlobalFlags(t *testing.T) {
	files, err := gen.CLI(countDoc(t, helpFlagsDoc), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	// a required flag with a default is not reported as required, only its source
	testutil.RequireContains(t, "yargs command", string(files["gencli/cmd-test-run.gen.ts"]),
		`defaultText: "(default 8080)", notesText: "[env: REPRO_PORT]"`)
	help := string(files["gencli/help.gen.ts"])
	testutil.RequireContains(t, "yargs help", help,
		`const globalFlags: CommandHelpDataFlag[] = [`,
		`{ name: "token", summary: "API token", aliases: ["t"], type: "string", notesText: "(required) [env: REPRO_TOKEN, file: $.auth.token]" },`,
		`{ name: "region", summary: "", aliases: [], type: "string", defaultText: "(default \"us\")" },`,
		"appendGlobalFlagSections(sections);", "f.notesText")
	testutil.RequireNotContains(t, "yargs help", help, `name: "help"`)
}
