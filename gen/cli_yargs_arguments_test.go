package gen

import (
	"regexp"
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
		{"required", spec.CommandItem{Segment: "get", Args: []spec.ArgumentItem{{Name: "id", Required: true}}}, "get [id]"},
		{"optional", spec.CommandItem{Segment: "add", Args: []spec.ArgumentItem{{Name: "path"}}}, "add [path]"},
		{"required then optional", spec.CommandItem{Segment: "x", Args: []spec.ArgumentItem{{Name: "a", Required: true}, {Name: "b"}}}, "x [a] [b]"},
		{"required variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Required: true, Variadic: true}}}, "rm [files..]"},
		{"optional variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Variadic: true}}}, "rm [files..]"},
		{"required then variadic", spec.CommandItem{Segment: "cp", Args: []spec.ArgumentItem{{Name: "dest", Required: true}, {Name: "src", Variadic: true}}}, "cp [dest] [src..]"},
		{"passthrough is not positional", spec.CommandItem{Segment: "list", Args: []spec.ArgumentItem{{Name: "rest", Passthrough: true}}}, "list"},
		{"passthrough after positional", spec.CommandItem{Segment: "run", Args: []spec.ArgumentItem{{Name: "n"}, {Name: "rest", Passthrough: true, Required: true}}}, "run [n]"},
		{"command aliases", spec.CommandItem{Segment: "list", Aliases: []string{"ls"}, Args: []spec.ArgumentItem{{Name: "q"}}}, "list|ls [q]"},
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
      - name: extra
        type: string
        passthrough: true
        required: true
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
	sum := files["gencli/cmd-test-sum.ts"] // variadic number argument
	requireContains(t, "sum", sum,
		"const _conv_nums = (v: string): any =>",
		"Number.isNaN(n)",
		"_rest.splice(0).map(_conv_nums)",
	)
	requireNotContains(t, "sum", sum, "Number(v)))")
}

func TestCLI_YargsArgumentKinds(t *testing.T) {
	files := generateFramework2(t, yargsArgKindsSpec)

	rm := files["gencli/cmd-test-rm.ts"]
	sum := files["gencli/cmd-test-sum.ts"]
	run := files["gencli/cmd-test-run.ts"]
	plain := files["gencli/cmd-test-plain.ts"]
	params := files["gencli/params.ts"]

	// command strings use yargs' grammar
	requireContains(t, "rm", rm, `command: "rm [files..]"`, `array: true`, `"files": string[]`, `files: argv.files ?? []`)
	requireContains(t, "sum", sum, `command: "sum [nums..]"`, `type: "number"`, `array: true`, `nums: argv.nums ?? []`)
	requireContains(t, "plain", plain, `command: "plain [id]"`, `demandOption: true`)

	// passthrough: not a positional, read from argv["--"] with the parser told not to coerce it
	requireContains(t, "run", run,
		`command: "run [count]"`,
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

// Required-ness of variadic and passthrough arguments, minItems and maxItems are the action's to check
// (it may fire its own usage or error helpers): beyond what yargs itself enforces through the command
// string, the generated handler must not validate them.
// The checks for values no positional took, and for required positionals, are not list constraints.
var unknownArgumentCheck = regexp.MustCompile(`(?s)// argv\._ holds.*?\n      }\n`)
var requiredArgumentCheck = regexp.MustCompile(`\n?      if \([^\n]*\) \{\n        throw createBadUserInputError\("missing required argument[^\n]*\n      \}`)

func TestCLI_YargsDoesNotEnforceListConstraints(t *testing.T) {
	files := generateFramework2(t, yargsArgKindsSpec)
	for _, name := range []string{"gencli/cmd-test-rm.ts", "gencli/cmd-test-run.ts"} {
		// The unknown-argument check on values no positional took is not a list constraint.
		content := requiredArgumentCheck.ReplaceAllString(unknownArgumentCheck.ReplaceAllString(files[name], ""), "")
		for _, banned := range []string{".length <", ".length >", "createBadUserInputError(", "minItems", "maxItems"} {
			// the only createBadUserInputError use is the group command's "missing sub command"
			if strings.Contains(squash(content), squash(banned)) {
				t.Errorf("%s must not validate list arguments in the generated handler, found %q", name, banned)
			}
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
	cmd := files["gencli/cmd-test-paint.ts"]
	requireContains(t, "command", cmd,
		"TestPaintColor,", "TestPaintShades,", // the enum types are imported
		`color: argv.color as TestPaintColor,`,
		`shades: (argv.shades ?? []) as TestPaintShades[],`,
	)
	requireContains(t, "params", files["gencli/params.ts"], "color: TestPaintColor", "shades: TestPaintShades[]")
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
