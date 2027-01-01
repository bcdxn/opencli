package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// Generated help names flag types as the spec does (string, number, integer, boolean, count), in
// every framework, so that moving a CLI between frameworks does not change what its help says.
func TestCLI_HelpUsesSpecTypeNames(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: name
        type: string
      - name: retries
        type: integer
      - name: ratio
        type: number
      - name: plain
        type: boolean
      - name: excl
        type: count
      - name: ids
        type: boolean
        variadic: true
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		help := string(files["gencli/help.gen.go"])
		testutil.RequireContains(t, string(fw), help, "func flagValueType(flag spec.FlagItem) string {", "return flag.Type")
		testutil.RequireNotContains(t, string(fw), help, `return "int64"`, `return "float64"`, `return "bool"`)
	}

	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])
	for _, want := range []string{
		`name: "name", summary: "", aliases: [], type: "string"`,
		`name: "retries", summary: "", aliases: [], type: "integer"`,
		`name: "ratio", summary: "", aliases: [], type: "number"`,
		`name: "plain", summary: "", aliases: [], type: "boolean"`,
		`name: "excl", summary: "", aliases: [], type: "count"`,
		`name: "ids", summary: "", aliases: [], type: "boolean", isVariadic: true`,
	} {
		testutil.RequireContains(t, "yargs command", cmd, want)
	}
	// every flag gets an explicit label; command-line-usage would hide Boolean ones otherwise
	testutil.RequireContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "typeLabel: typeLabel", `f.type ?? "string"`)
	testutil.RequireNotContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "type: f.type")
}

// Defaults are shown in yargs help as in the Go CLIs: (default "x") for strings, (default 3) otherwise.
func TestCLI_YargsHelpShowsDefaults(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: name
        type: string
        default: rex
      - name: retries
        type: integer
        default: 3
      - name: loud
        type: boolean
        default: true
      - name: nodefault
        type: string
`)
	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])
	testutil.RequireContains(t, "yargs command", cmd,
		`name: "name", summary: "", aliases: [], type: "string", defaultText: "(default \"rex\")"`,
		`name: "retries", summary: "", aliases: [], type: "integer", defaultText: "(default 3)"`,
		`name: "loud", summary: "", aliases: [], type: "boolean", defaultText: "(default true)"`,
	)
	testutil.RequireNotContains(t, "yargs command", cmd, `name: "nodefault", summary: "", aliases: [], type: "string", defaultText`)
	testutil.RequireContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "f.defaultText", "{dim ${escapeChalk(f.defaultText)}}")
}
