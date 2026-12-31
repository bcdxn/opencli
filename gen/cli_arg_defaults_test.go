package gen

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

const argDefaultsSpec = `
commands:
  test run [flags]:
    args:
      - name: path
        default: ./x.json
      - name: count
        type: integer
        default: 5
      - name: mode
        default: fast
        choices:
          - value: fast
          - value: slow
      - name: label
      - name: rest
        variadic: true
`

// An omitted optional argument takes its default in every framework: the Go CLIs hand it over as a
// string (like every positional argument), a choice-typed one through its enum type, and the yargs CLI
// as a value of the argument's own type. Arguments without a default, and variadic ones, are untouched.
func TestCLI_ArgumentDefaults(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)

	goWants := []string{
		`cmdArgs.Path = "./x.json"`,
		`cmdArgs.Count = "5"`,
		`cmdArgs.Mode = TestRunMode("fast")`,
	}
	cobra := generateCobra(t, doc)
	requireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], goWants...)
	requireNotContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `cmdArgs.Label = "`)

	urfave, err := CLI(doc, GenCLIWithFramework(UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireContains(t, "urfave command", string(urfave["gencli/cmd_test_run.gen.go"]), goWants...)
	requireNotContains(t, "urfave command", string(urfave["gencli/cmd_test_run.gen.go"]), `cmdArgs.Label = "`)

	yargs, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.ts"]),
		`: "./x.json";`,
		`_conv_count(_rest.shift() as string) : 5;`,
		`_conv_mode(_rest.shift() as string) : "fast";`,
		`_conv_label(_rest.shift() as string) : undefined;`,
	)
}

// Generated help lists an argument's default beside its summary.
func TestCLI_ArgumentDefaultsInHelp(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)

	cobra := generateCobra(t, doc)
	requireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `Default: "./x.json"`, `Default: 5`)
	requireContains(t, "cobra help", cobra["gencli/help.gen.go"], "func argDefaultText(arg spec.ArgumentItem) string")

	yargs, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.ts"]),
		`defaultText: "(default \"./x.json\")"`, `defaultText: "(default 5)"`)
}

// The yargs generator renders an argument's default as a TypeScript literal of the argument's type,
// and nothing for a default that does not apply (or a type the codec does not produce).
func TestYargsArgDefaultLit(t *testing.T) {
	for name, tt := range map[string]struct {
		arg  spec.ArgumentItem
		want string
	}{
		"string":                 {spec.ArgumentItem{Default: `say "hi"`}, `"say \"hi\""`},
		"integer":                {spec.ArgumentItem{Default: int64(5)}, "5"},
		"number":                 {spec.ArgumentItem{Default: 1.5}, "1.5"},
		"whole number":           {spec.ArgumentItem{Default: float64(2)}, "2"},
		"boolean":                {spec.ArgumentItem{Default: true}, "true"},
		"no default":             {spec.ArgumentItem{}, ""},
		"required ignores it":    {spec.ArgumentItem{Required: true, Default: "x"}, ""},
		"variadic ignores it":    {spec.ArgumentItem{Variadic: true, Default: "x"}, ""},
		"passthrough ignores it": {spec.ArgumentItem{Passthrough: true, Default: "x"}, ""},
		"an unexpected Go type":  {spec.ArgumentItem{Default: []string{"a"}}, ""},
	} {
		if got := yargsArgDefaultLit(tt.arg); got != tt.want {
			t.Errorf("%s: yargsArgDefaultLit() = %q, want %q", name, got, tt.want)
		}
	}
}
