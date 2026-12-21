package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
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

func generateFramework(t *testing.T, fw CLIFramework) map[string]string {
	t.Helper()
	files, err := CLI(countDoc(t, countCLIFlags), GenCLIWithFramework(fw))
	if err != nil {
		t.Fatalf("unexpected error generating %s CLI: %v", fw, err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

// squash collapses runs of whitespace so assertions don't depend on gofmt column alignment.
func squash(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func requireContains(t *testing.T, name, content string, wants ...string) {
	t.Helper()
	flat := squash(content)
	for _, want := range wants {
		if !strings.Contains(flat, squash(want)) {
			t.Errorf("%s: expected %q in:\n%s", name, want, content)
		}
	}
}

func requireNotContains(t *testing.T, name, content string, unwants ...string) {
	t.Helper()
	flat := squash(content)
	for _, unwant := range unwants {
		if strings.Contains(flat, squash(unwant)) {
			t.Errorf("%s: did not expect %q", name, unwant)
		}
	}
}

func TestCLI_CobraCountFlags(t *testing.T) {
	files := generateFramework(t, CobraFramework)
	cmd := files["gencli/cmd_test_run.gen.go"]
	run := files["gencli/run.gen.go"]

	// pflag counts are plain ints bound with CountVarP, which takes no default argument.
	requireContains(t, "command", cmd,
		"var flagExcl int",
		`CountVarP(&flagExcl, "excl", "e", "")`,
	)
	requireContains(t, "run", run,
		"var flagVerbose int",
		`CountVarP(&flagVerbose, "verbose", "v", "Increase verbosity")`,
	)
	requireNotContains(t, "command", cmd, "Int64VarP(&flagExcl")
	requireContains(t, "params", files["gencli/params.gen.go"], "Excl int", "Verbose int")
}

func TestCLI_UrfaveCountFlags(t *testing.T) {
	files := generateFramework(t, UrfaveCliFramework)
	cmd := files["gencli/cmd_test_run.gen.go"]
	run := files["gencli/run.gen.go"]
	root := files["gencli/cmd_test.gen.go"]

	// urfave/cli counts through a BoolFlag whose Config.Count points at a variable.
	requireContains(t, "command", cmd,
		"var flagExclCount int",
		"cli.BoolFlag",
		"Config: cli.BoolConfig{Count: &flagExclCount}",
		"Excl: flagExclCount",
	)
	requireContains(t, "run", run,
		"var globalFlagVerboseCount int",
		"globalFlagVerboseCount = 0",
		"Config: cli.BoolConfig{Count: &globalFlagVerboseCount}",
	)
	requireContains(t, "params", files["gencli/params.gen.go"], "Excl int", "Verbose int")
	// Clustered short flags (-vvv) are only split when the root command opts in.
	requireContains(t, "root command", root, "UseShortOptionHandling: true")
	requireNotContains(t, "run command", cmd, "UseShortOptionHandling")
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
	files, err := CLI(doc, GenCLIWithFramework(UrfaveCliFramework))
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
	files := generateFramework(t, YargsFramework)
	cmd := files["gencli/cmd-test-run.ts"]
	run := files["gencli/run.ts"]

	// yargs counts natively; the aliases key is `alias` (yargs ignores `aliases`).
	requireContains(t, "command", cmd, `.option("excl", {`, `type: "count",`, `alias: ["e"],`)
	requireContains(t, "run", run, `.option("verbose", {`, `type: "count",`, `alias: ["v"],`)
	requireNotContains(t, "command", cmd, `aliases: ["e"], type: "count"`)
	requireNotContains(t, "run", run, `aliases: ["v"]`)
	requireContains(t, "params", files["gencli/params.ts"], "excl", "verbose")
}
