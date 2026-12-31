package gen

import (
	"math"
	"testing"

	"github.com/bcdxn/opencli/codec"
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

// An omitted optional argument takes its default in every framework, as a value of the argument's own
// type (an int64 in Go and a number in yargs for an integer argument) or, for a string argument with
// choices, through its enum type. Arguments without a default, and variadic ones, are untouched.
func TestCLI_ArgumentDefaults(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)

	goWants := []string{
		`cmdArgs.Path = "./x.json"`,
		`cmdArgs.Count = 5`,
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
	requireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.gen.ts"]),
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
	requireContains(t, "yargs command", string(yargs["gencli/cmd-test-run.gen.ts"]),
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
		// A document passed straight to gen.CLI has not been through the codec, so its defaults may
		// have any Go numeric type.
		"int":                 {spec.ArgumentItem{Default: 5}, "5"},
		"negative int":        {spec.ArgumentItem{Default: -5}, "-5"},
		"int8":                {spec.ArgumentItem{Default: int8(5)}, "5"},
		"int16":               {spec.ArgumentItem{Default: int16(5)}, "5"},
		"int32":               {spec.ArgumentItem{Default: int32(5)}, "5"},
		"uint":                {spec.ArgumentItem{Default: uint(5)}, "5"},
		"uint8":               {spec.ArgumentItem{Default: uint8(5)}, "5"},
		"uint64 beyond int64": {spec.ArgumentItem{Default: uint64(18446744073709551615)}, "18446744073709551615"},
		"float32":             {spec.ArgumentItem{Default: float32(0.1)}, "0.1"},
		"a named string type": {spec.ArgumentItem{Default: namedString("fast")}, `"fast"`},
		"NaN":                 {spec.ArgumentItem{Default: math.NaN()}, "NaN"},
		"positive infinity":   {spec.ArgumentItem{Default: math.Inf(1)}, "Infinity"},
		"negative infinity":   {spec.ArgumentItem{Default: math.Inf(-1)}, "-Infinity"},
	} {
		if got := yargsArgDefaultLit(tt.arg); got != tt.want {
			t.Errorf("%s: yargsArgDefaultLit() = %q, want %q", name, got, tt.want)
		}
	}
}

type namedString string

// The default reaches the generated yargs handler whatever Go numeric type the document carries it in:
// before, an `int` default produced no literal and the action received `undefined`.
func TestCLI_YargsArgumentDefaultFromUnnormalizedDocument(t *testing.T) {
	doc := cobraAliasesDoc(t, argDefaultsSpec)
	// Replace the codec-normalized defaults with the types a hand-built document would carry.
	for i := range doc.Commands.Commands {
		cmd := doc.Commands.Commands[i]
		for j := range cmd.Args {
			if cmd.Args[j].Name == "count" {
				cmd.Args[j].Default = 5 // int, not the int64 the codec produces
			}
		}
	}
	files, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireContains(t, "yargs command", string(files["gencli/cmd-test-run.gen.ts"]), `_conv_count(_rest.shift() as string) : 5;`)
}

// A choice or default written as a large number reads the same in the generated code whichever
// decoder produced it: JSON gives a float64, which fmt would print as 1e+06.
func TestCLI_ChoicesAndDefaultsOfLargeNumbersAreCanonical(t *testing.T) {
	doc, err := codec.UnmarshalJSON([]byte(`{
  "opencliVersion": "` + spec.SchemaVersion + `",
  "info": {"title": "T", "version": "1.0.0", "binary": "test"},
  "commands": {
    "test run": {
      "args": [{"name": "limit", "type": "integer", "default": 1000000, "choices": [{"value": 1000000}, {"value": 2000000}]}]
    }
  }
}`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	cobra := generateCobra(t, doc)
	// An integer argument is an int64 whose choices are checked as numbers, in plain decimal notation.
	requireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `cmdArgs.Limit = 1000000`, `argIn(v, 1000000, 2000000)`)
	requireNotContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], "e+06")
	requireNotContains(t, "cobra params", cobra["gencli/params.gen.go"], "TestRunLimit", "e+06")

	yargs, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	requireNotContains(t, "yargs", string(yargs["gencli/cmd-test-run.gen.ts"]), "e+06")
}

func TestGoDefaultLiteral(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{"./pet.json", `"./pet.json"`},
		{`a"b`, `"a\"b"`},
		{int64(5), "5"},
		{2.5, "2.5"},
		{float64(1000000), "1000000"}, // never 1e+06
		{true, "true"},
		{false, "false"},
	}
	for _, tt := range tests {
		if got := goDefaultLiteral(tt.in); got != tt.want {
			t.Errorf("goDefaultLiteral(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSpecArgDefault(t *testing.T) {
	if specArgDefault(spec.ArgumentItem{Name: "a"}) != nil {
		t.Error("no default must be nil")
	}
	if specArgDefault(spec.ArgumentItem{Name: "a", Required: true, Default: "x"}) != nil {
		t.Error("a default that does not apply must be nil")
	}
	if got := specArgDefault(spec.ArgumentItem{Name: "a", Default: false}); got != false || !hasDefault(got) {
		t.Errorf("a default of false must be kept, got %#v", got)
	}
}
