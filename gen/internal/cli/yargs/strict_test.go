package yargs_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"

	"github.com/bcdxn/opencli/spec"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// By default generated yargs CLIs reject what yargs would otherwise ignore: unknown flags, unknown
// subcommands and text that is not a number for number and integer flags. Leaf commands still
// accept extra positional values (left to the action, as in the other frameworks).
func TestCLI_YargsStrictByDefault(t *testing.T) {
	files, err := gen.CLI(yargsStrictDoc(), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	run, cmd, errorsTS := string(files["gencli/run.gen.ts"]), yargsCmdFile(t, files), string(files["gencli/errors.gen.ts"])

	testutil.RequireContains(t, "root", run,
		".strictOptions()",
		".strictCommands()",
		`coerce: numberCoerce("retries", true),`,
		`import { CliError, describeYargsFailure, ExitCode, helpRequested, setRunArgv, numberCoerce, resetInvalidNumbers } from "./errors.gen";`,
		"resetInvalidNumbers();",
	)
	testutil.RequireContains(t, "command", cmd,
		".strictCommands(false)", // extra positionals are left to the action
		`coerce: numberCoerce("port", true),`,
		`coerce: numberCoerce("ratio", false),`,
		`coerce: numberCoerce("ids", true),`,
		", numberCoerce, takeInvalidNumber }",
		// yargs wraps errors thrown while coercing, so the handler raises the recorded problem
		"const _numberErr = takeInvalidNumber();",
		"if (_numberErr) throw createBadUserInputError(_numberErr",
	)
	testutil.RequireNotContains(t, "command", cmd, `numberCoerce("name"`)
	testutil.RequireContains(t, "errors", errorsTS, "export function numberCoerce(flag: string, integer: boolean)")
}

// With strict=false the generated yargs code keeps yargs' lenient parsing and has no numeric checks.
func TestCLI_YargsNotStrict(t *testing.T) {
	files, err := gen.CLI(yargsStrictDoc(), gen.GenCLIWithFramework(gen.YargsFramework), gen.GenCLIWithStrict(false))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cmd := yargsCmdFile(t, files)
	for name, got := range map[string]string{"gencli/run.gen.ts": string(files["gencli/run.gen.ts"]), "command": cmd} {
		for _, unwanted := range []string{"strictOptions", "strictCommands", "numberCoerce("} {
			if strings.Contains(got, unwanted) {
				t.Errorf("%s: unexpected %q without strict mode", name, unwanted)
			}
		}
	}
	// variadic numbers are still converted from strings
	testutil.RequireContains(t, "command", cmd, "v.map(Number)")
}

// The other frameworks ignore the option: their parsers always reject these inputs.
func TestCLI_StrictOptionIgnoredByGoFrameworks(t *testing.T) {
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		strict, err := gen.CLI(yargsStrictDoc(), gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", fw, err)
		}
		lax, err := gen.CLI(yargsStrictDoc(), gen.GenCLIWithFramework(fw), gen.GenCLIWithStrict(false))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", fw, err)
		}
		for path, content := range strict {
			if string(lax[path]) != string(content) {
				t.Errorf("%s: %s differs with strict=false", fw, path)
			}
		}
	}
}

// yargsCmdFile returns the generated command file that registers the strict doc's flags.
func yargsCmdFile(t *testing.T, files map[string][]byte) string {
	t.Helper()
	for path, content := range files {
		if strings.HasPrefix(path, "gencli/cmd-") && strings.Contains(string(content), `"port"`) {
			return string(content)
		}
	}
	t.Fatalf("no generated command file declares the port flag: %v", testutil.FileNames(files))
	return ""
}

func yargsStrictDoc() *spec.Document {
	return &spec.Document{
		OpenCLIVersion: spec.SchemaVersion,
		Info:           spec.Info{Title: "Strict CLI", Binary: "strict"},
		Global: &spec.Global{
			Flags: []spec.FlagItem{{Name: "retries", Type: "integer"}},
		},
		Commands: &spec.CommandItem{
			Segment: "run",
			Flags: []spec.FlagItem{
				{Name: "port", Type: "integer"},
				{Name: "ratio", Type: "number"},
				{Name: "ids", Type: "integer", Variadic: true},
				{Name: "name", Type: "string"},
			},
		},
	}
}

func cobraAliasesDoc(t *testing.T, flags string) *spec.Document {
	t.Helper()
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
` + flags))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	return doc
}
