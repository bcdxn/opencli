package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

const countCLIFlags = `
global:
  flags:
    - name: verbose
      type: count
      summary: Increase verbosity
      aliases: [v]
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: excl
        type: count
        aliases: [e]
      - name: plain
        type: boolean
`

func countDoc(t *testing.T, body string) *spec.Document {
	t.Helper()
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
` + body))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	return doc
}

func generateFramework(t *testing.T, fw gen.CLIFramework) map[string]string {
	t.Helper()
	files, err := gen.CLI(countDoc(t, countCLIFlags), gen.GenCLIWithFramework(fw))
	if err != nil {
		t.Fatalf("unexpected error generating %s CLI: %v", fw, err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

func TestCLI_CobraCountFlags(t *testing.T) {
	files := generateFramework(t, gen.CobraFramework)
	cmd := files["gencli/cmd_test_run.gen.go"]
	run := files["gencli/run.gen.go"]

	// pflag counts are plain ints bound with CountVarP, which takes no default argument.
	testutil.RequireContains(t, "command", cmd,
		"var flagExcl int",
		`CountVarP(&flagExcl, "excl", "e", "")`,
	)
	testutil.RequireContains(t, "run", run,
		"var flagVerbose int",
		`CountVarP(&flagVerbose, "verbose", "v", "Increase verbosity")`,
	)
	testutil.RequireNotContains(t, "command", cmd, "Int64VarP(&flagExcl")
	testutil.RequireContains(t, "params", files["gencli/params.gen.go"], "Excl int", "Verbose int")
}

func TestCLI_UrfaveCountFlags(t *testing.T) {
	files := generateFramework(t, gen.UrfaveCliFramework)
	cmd := files["gencli/cmd_test_run.gen.go"]
	run := files["gencli/run.gen.go"]
	root := files["gencli/cmd_test.gen.go"]

	// urfave/cli counts through a BoolFlag whose Config.Count points at a variable.
	testutil.RequireContains(t, "command", cmd,
		"var flagExclCount int",
		"cli.BoolFlag",
		"Config: cli.BoolConfig{Count: &flagExclCount}",
		"Excl: flagExclCount",
	)
	testutil.RequireContains(t, "run", run,
		"var globalFlagVerboseCount int",
		"globalFlagVerboseCount = 0",
		"Config: cli.BoolConfig{Count: &globalFlagVerboseCount}",
	)
	testutil.RequireContains(t, "params", files["gencli/params.gen.go"], "Excl int", "Verbose int")
	// Clustered short flags (-vvv) are only split when the root command opts in.
	testutil.RequireContains(t, "root command", root, "UseShortOptionHandling: true")
	testutil.RequireNotContains(t, "run command", cmd, "UseShortOptionHandling")
}

// Specs without a count flag must not opt in to short option handling, which would change how
// clustered short flags such as `-ab` are parsed in existing CLIs.
func TestCLI_UrfaveNoCountFlagsNoShortOptionHandling(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: plain
        type: boolean
`)
	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for path, content := range files {
		if strings.Contains(string(content), "UseShortOptionHandling") {
			t.Errorf("%s must not set UseShortOptionHandling when no flag is a count flag", path)
		}
	}
}

func TestCLI_YargsCountFlags(t *testing.T) {
	files := generateFramework(t, gen.YargsFramework)
	cmd := files["gencli/cmd-test-run.gen.ts"]
	run := files["gencli/run.gen.ts"]

	testutil.RequireContains(t, "command", cmd, `.option("excl", {`, `type: "count",`, `alias: ["e"],`)
	testutil.RequireContains(t, "run", run, `.option("verbose", {`, `type: "count",`, `alias: ["v"],`)
	testutil.RequireNotContains(t, "run", run, `aliases: ["v"]`)
	testutil.RequireContains(t, "params", files["gencli/params.gen.ts"], "excl", "verbose")
}
