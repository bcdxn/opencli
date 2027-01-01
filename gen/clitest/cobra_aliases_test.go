package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/spec"
)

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

func generateCobra(t *testing.T, doc *spec.Document) map[string]string {
	t.Helper()
	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.CobraFramework))
	if err != nil {
		t.Fatalf("unexpected error generating cobra CLI: %v", err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

// pflag supports exactly one shorthand per flag, so the first single-char alias is the shorthand and
// every additional one is bound as a hidden flag sharing the original flag's value.
func TestCLI_CobraMultipleShortAliases(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, `
global:
  flags:
    - name: profile
      type: string
      aliases: [p, P, prof]
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: verbose
        type: boolean
        aliases: [v, V, q, loud]
      - name: mode
        type: string
        aliases: [m, mode-long]
`))

	cmd := files["gencli/cmd_test_run.gen.go"]
	run := files["gencli/run.gen.go"]
	if cmd == "" || run == "" {
		t.Fatalf("expected command and run files, got %v", keys(files))
	}

	// First short alias is the pflag shorthand.
	if !strings.Contains(cmd, `"verbose", "v", false`) {
		t.Errorf("expected verbose to use shorthand v:\n%s", cmd)
	}
	// Additional short aliases are bound through the helper, not the normalize func.
	for _, want := range []string{
		`bindShortAlias(command.Flags(), "verbose", "V")`,
		`bindShortAlias(command.Flags(), "verbose", "q")`,
	} {
		if !strings.Contains(cmd, want) {
			t.Errorf("expected %q in command file", want)
		}
	}
	if strings.Contains(cmd, `case "V"`) || strings.Contains(cmd, `case "q"`) {
		t.Error("extra short aliases must not be routed through the normalize func")
	}
	// Long aliases are still mapped through the normalize func.
	if !strings.Contains(cmd, `case "loud":`) || !strings.Contains(cmd, `case "mode-long":`) {
		t.Error("expected long aliases in the normalize func")
	}
	// A flag with a single short alias needs no helper call.
	if strings.Contains(cmd, `bindShortAlias(command.Flags(), "mode"`) {
		t.Error("mode has only one short alias and must not use bindShortAlias")
	}

	// Global (persistent) flags bind additional shorts on the root command's persistent flags.
	if !strings.Contains(run, `bindShortAlias(rootCmd.PersistentFlags(), "profile", "P")`) {
		t.Errorf("expected global extra short alias binding in run file:\n%s", run)
	}

	// The helper is emitted once, with the value-sharing type.
	if strings.Count(run, "func bindShortAlias(") != 1 || !strings.Contains(run, "type shortAliasValue struct") {
		t.Error("expected exactly one bindShortAlias helper and shortAliasValue type in run.gen.go")
	}
	if !strings.Contains(run, "v.target.Changed = true") {
		t.Error("alias value must mark the original flag as changed")
	}
	if !strings.Contains(run, "alias.NoOptDefVal = target.NoOptDefVal") || !strings.Contains(run, "alias.Hidden = true") {
		t.Error("alias flag must copy NoOptDefVal (boolean flags) and be hidden")
	}
}

// Specs that never use more than one short alias per flag must not change: no helper, no extra import.
func TestCLI_CobraSingleShortAliasEmitsNoHelper(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: verbose
        type: boolean
        aliases: [v, loud]
`))

	for path, content := range files {
		if strings.Contains(content, "bindShortAlias") || strings.Contains(content, "shortAliasValue") {
			t.Errorf("%s must not reference the short alias helper", path)
		}
	}
}

// Generated help keeps the flags table narrow: the left-hand column shows only the first short alias,
// and every other alias is listed on an "Also:" line under the flag's description. Short aliases are
// rendered as -x and long aliases as --name. The default value gets its own faint line too, so the
// description itself stays free of secondary information.
func TestCLI_HelpAdditionalAliases(t *testing.T) {
	doc := cobraAliasesDoc(t, `
commands:
  test run [flags]:
    flags:
      - name: verbose
        type: boolean
        aliases: [v, loud]
`)
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			help := string(files["gencli/help.gen.go"])
			for _, want := range []string{
				"func flagPrimaryAlias(",
				"func flagAdditionalAliases(",
				`return "-" + alias`,
				`return "--" + alias`,
				`faint.Render("Also: "+strings.Join(extra, ", "))`,
				"func flagDefaultText(",
				"func flagMetaLines(",
				`lines = append(lines, faint.Render(def))`,
				"aliases[i] = flagPrimaryAlias(flag)",
			} {
				if !strings.Contains(help, want) {
					t.Errorf("expected generated help to contain %q", want)
				}
			}
			if !strings.Contains(help, "func flagSummary(flag spec.FlagItem) string {\n\treturn flag.Summary\n}") {
				t.Error("the flag summary must not embed the default value; it is rendered separately in faint style")
			}
			if strings.Contains(help, "func flagAliases(") {
				t.Error("the all-aliases column helper must be gone; it widened the flags table")
			}
		})
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Every command parses with its own flag set, so a global flag's long aliases must be mapped in each
// command's normalize func; the root command's normalize func is not consulted by subcommands.
func TestCLI_CobraGlobalLongAliasesMappedInEveryCommand(t *testing.T) {
	files := generateCobra(t, cobraAliasesDoc(t, `
global:
  flags:
    - name: profile
      type: string
      aliases: [p, prof]
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: mode
        type: string
        aliases: [m, mode-long]
  test other [flags]:
    summary: no local aliases
`))

	for _, path := range []string{"gencli/cmd_test_run.gen.go", "gencli/cmd_test_other.gen.go"} {
		content := files[path]
		if content == "" {
			t.Fatalf("missing generated file %s", path)
		}
		if !strings.Contains(content, `case "prof":`) || !strings.Contains(content, `pflag.NormalizedName("profile")`) {
			t.Errorf("%s: expected global long alias mapped in normalize func", path)
		}
		if !strings.Contains(content, `"github.com/spf13/pflag"`) {
			t.Errorf("%s: expected pflag import when global aliases are mapped", path)
		}
	}
	// Local long aliases remain mapped alongside the global ones.
	if !strings.Contains(files["gencli/cmd_test_run.gen.go"], `case "mode-long":`) {
		t.Error("expected local long alias to remain mapped")
	}
}
