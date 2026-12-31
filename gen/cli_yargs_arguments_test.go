package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestYargsCommandDSL(t *testing.T) {
	tests := []struct {
		name string
		cmd  spec.CommandItem
		want string
	}{
		{"no arguments", spec.CommandItem{Segment: "list"}, "list"},
		{"required", spec.CommandItem{Segment: "get", Args: []spec.ArgumentItem{{Name: "id", Required: true}}}, "get"},
		{"optional", spec.CommandItem{Segment: "add", Args: []spec.ArgumentItem{{Name: "path"}}}, "add"},
		{"required then optional", spec.CommandItem{Segment: "x", Args: []spec.ArgumentItem{{Name: "a", Required: true}, {Name: "b"}}}, "x"},
		{"required variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Required: true, Variadic: true}}}, "rm"},
		{"optional variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Variadic: true}}}, "rm"},
		{"required then variadic", spec.CommandItem{Segment: "cp", Args: []spec.ArgumentItem{{Name: "dest", Required: true}, {Name: "src", Variadic: true}}}, "cp"},
		{"passthrough is not positional", spec.CommandItem{Segment: "list", Args: []spec.ArgumentItem{{Name: "rest", Passthrough: true}}}, "list"},
		{"passthrough after positional", spec.CommandItem{Segment: "run", Args: []spec.ArgumentItem{{Name: "n"}, {Name: "rest", Passthrough: true, Required: true}}}, "run"},
		{"command aliases", spec.CommandItem{Segment: "list", Aliases: []string{"ls"}, Args: []spec.ArgumentItem{{Name: "q"}}}, "list|ls"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := yargsCommandDSL(&tt.cmd); got != tt.want {
				t.Errorf("yargsCommandDSL = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestYargsArgFieldType(t *testing.T) {
	tests := []struct {
		arg  spec.ArgumentItem
		want string
	}{
		{spec.ArgumentItem{Type: "string"}, "string"},
		{spec.ArgumentItem{Type: "integer"}, "number"},
		{spec.ArgumentItem{Type: "boolean"}, "boolean"},
		{spec.ArgumentItem{Type: "string", Variadic: true}, "string[]"},
		{spec.ArgumentItem{Type: "number", Variadic: true}, "number[]"},
		{spec.ArgumentItem{Type: "string", Passthrough: true}, "string[]"},
		// passthrough values are literal strings whatever type the spec declares
		{spec.ArgumentItem{Type: "integer", Passthrough: true}, "string[]"},
	}
	for _, tt := range tests {
		if got := yargsArgFieldType(tt.arg); got != tt.want {
			t.Errorf("yargsArgFieldType(%+v) = %q, want %q", tt.arg, got, tt.want)
		}
	}
}

const yargsArgKindsSpec = `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test rm <files> [flags]:
    args:
      - name: files
        type: string
        required: true
        variadic: true
        minItems: 2
        maxItems: 5
  test sum [nums]:
    args:
      - name: nums
        type: number
        variadic: true
  test run [count] -- <arguments>:
    args:
      - name: count
        type: integer
    passthrough:
      name: extra
  test plain <id>:
    args:
      - name: id
        type: string
        required: true
`

// Values bound after `--` go through one converter per argument, scalar or variadic, that checks the
// type (a number is not NaN, a boolean is `true` or `false`) and the choices.
func TestCLI_YargsRebindsValuesAfterDashWithOneConverter(t *testing.T) {
	files := generateFramework2(t, yargsArgKindsSpec)
	sum := files["gencli/cmd-test-sum.gen.ts"] // variadic number argument
	requireContains(t, "sum", sum,
		"const _conv_nums = (v: string): any =>",
		"Number.isNaN(n)",
		"_rest.splice(0).map(_conv_nums)",
	)
	requireNotContains(t, "sum", sum, "Number(v)))")
}

func TestCLI_YargsArgumentKinds(t *testing.T) {
	files := generateFramework2(t, yargsArgKindsSpec)

	rm := files["gencli/cmd-test-rm.gen.ts"]
	sum := files["gencli/cmd-test-sum.gen.ts"]
	run := files["gencli/cmd-test-run.gen.ts"]
	plain := files["gencli/cmd-test-plain.gen.ts"]
	params := files["gencli/params.gen.ts"]

	// positionals are not registered with yargs (it would register them as options too, so `--id=7`
	// would populate one): the command string has no placeholders and the handler binds the values
	requireContains(t, "rm", rm, `command: "rm"`, `"files": string[]`, `files: _args.files ?? []`, `_rest.splice(0).map(_conv_files)`)
	requireContains(t, "sum", sum, `command: "sum"`, `nums: _args.nums ?? []`, "Number.isNaN(n)")
	requireNotContains(t, "sum", sum, "Number.isInteger") // a number argument may be fractional
	// an integer argument rejects fractional values, as an integer flag does
	requireContains(t, "run", run, "Number.isInteger(n)", "(expected an integer)")
	requireContains(t, "plain", plain, `command: "plain"`, `as unknown as yargs.Argv<testPlainArgs>`)
	for name, content := range map[string]string{"rm": rm, "sum": sum, "plain": plain} {
		requireNotContains(t, name, content, ".positional(", "demandOption")
		// positional values are kept apart from argv, where a flag of the same name lives
		requireNotContains(t, name, content, "(argv as any)")
	}

	// passthrough: not a positional, read from argv["--"] with the parser told not to coerce it
	requireContains(t, "run", run,
		`command: "run"`,
		`"--"?: string[]`,
		`extra: argv["--"] ?? []`,
		`.parserConfiguration({ "populate--": true, "parse-positional-numbers": false })`,
	)
	requireNotContains(t, "run", run, `.positional("extra"`, `<extra>`, `[extra]`)

	// only commands with a passthrough argument change how the parser treats `--`
	for name, content := range map[string]string{"rm": rm, "sum": sum, "plain": plain} {
		requireNotContains(t, name, content, "populate--")
	}

	// list-valued arguments are always arrays, never `T | undefined`
	requireContains(t, "params", params,
		`files: string[];`,
		`nums: number[];`,
		`extra: string[];`,
		`count: number | undefined;`,
	)
}

// minItems and maxItems of a variadic argument are enforced in the generated handler, before the
// action runs, and reported as bad user input. No bounds means no check, and a variadic argument given
// no values is "not supplied" (only `required` demands one).
func TestCLI_YargsEnforcesVariadicBounds(t *testing.T) {
	files := generateFramework2(t, yargsArgKindsSpec)

	rm := squash(files["gencli/cmd-test-rm.gen.ts"])
	for _, want := range []string{
		"if (_rest.length > 0 && _rest.length < 2) {",
		"argument <files> needs at least 2 value(s), got ${_rest.length}",
		"if (_rest.length > 5) {",
		"argument <files> accepts at most 5 value(s), got ${_rest.length}",
	} {
		if !strings.Contains(rm, squash(want)) {
			t.Errorf("rm: expected %q", want)
		}
	}
	if strings.Index(rm, "accepts at most") > strings.Index(rm, squash("_args.files = _rest.splice(0)")) {
		t.Error("the bounds checks must run before the values are collected")
	}

	// unbounded variadic and scalar arguments get no bounds check
	for _, name := range []string{"gencli/cmd-test-sum.gen.ts", "gencli/cmd-test-run.gen.ts", "gencli/cmd-test-plain.gen.ts"} {
		if strings.Contains(files[name], "value(s)") {
			t.Errorf("%s must not check bounds it does not declare", name)
		}
	}
}

func generateFramework2(t *testing.T, commands string) map[string]string {
	t.Helper()
	files, err := CLI(cobraAliasesDoc(t, commands), GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error generating yargs CLI: %v", err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

// An argument with choices reaches the action as the generated enum type (an array of it when
// variadic). yargs types a positional as a plain string whatever its choices, but it rejects any
// value outside them at parse time, so the generated handler asserts the enum type. Without the
// assertion the generated TypeScript does not compile.
func TestCLI_YargsChoiceArgumentsAreAssertedToEnumTypes(t *testing.T) {
	files := generateFramework2(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test paint <color> <shades...> [flags]:
    args:
      - name: color
        type: string
        required: true
        choices:
          - value: red
          - value: blue
      - name: shades
        type: string
        variadic: true
        choices:
          - value: light
          - value: dark
`)
	cmd := files["gencli/cmd-test-paint.gen.ts"]
	requireContains(t, "command", cmd,
		"TestPaintColor,", "TestPaintShades,", // the enum types are imported
		`color: _args.color as TestPaintColor,`,
		`shades: (_args.shades ?? []) as TestPaintShades[],`,
	)
	requireContains(t, "params", files["gencli/params.gen.ts"], "color: TestPaintColor", "shades: TestPaintShades[]")
}

func TestYargsFlagDefault_ScalarOnVariadicIsWrapped(t *testing.T) {
	if got := yargsFlagDefault("english", true); got != `["english"]` {
		t.Errorf("variadic scalar default = %s", got)
	}
	if got := yargsFlagDefault([]string{"a", "b"}, true); got != `["a", "b"]` {
		t.Errorf("variadic list default = %s", got)
	}
	if got := yargsFlagDefault("english", false); got != `"english"` {
		t.Errorf("scalar default = %s", got)
	}
	if got := yargsFlagDefault(nil, true); got != "" {
		t.Errorf("nil default = %q", got)
	}
}

// Only a string argument with choices is typed as a generated string enum. A number or boolean argument
// keeps its primitive type, because that is what the handler hands the action; its choices are checked by
// the converter, for a single value and for every value of a list.
func TestCLI_YargsNonStringChoicesAreCheckedNotEnumTyped(t *testing.T) {
	files := generateFramework2(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test flagged <yes> <level> <flags...> [flags]:
    args:
      - name: yes
        type: boolean
        required: true
        choices:
          - value: true
      - name: level
        type: integer
        choices:
          - value: 1
          - value: 2
      - name: flags
        type: boolean
        variadic: true
        choices:
          - value: false
`)
	params := files["gencli/params.gen.ts"]
	requireContains(t, "params", params, "yes: boolean;", "level: number | undefined;", "flags: boolean[];")
	requireNotContains(t, "params", params, "enum TestFlagged", "enum TestFlaggedYes")
	cmd := files["gencli/cmd-test-flagged.gen.ts"]
	requireContains(t, "flagged", cmd,
		`["true"].includes(v)`,                    // a boolean choice is checked
		`["1", "2"].some((c) => Number(c) === n)`, // a number choice is compared as a number
		`["false"].includes(v)`,                   // and so are the values of a list
		"_rest.splice(0).map(_conv_flags)",
	)
	requireNotContains(t, "flagged", cmd, " as TestFlagged")
}
