package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

// globalVariadicChoicesDoc declares repeatable global flags: `include` (string, choices, with an
// alternative source), `topic` (string, choices, no alternative source) and `level` (integer,
// choices, which stay a plain []int64 because only string choices generate an enum; each value is
// still checked against the choices).
func globalVariadicChoicesDoc() *spec.Document {
	return &spec.Document{
		OpenCLIVersion: spec.SchemaVersion,
		Info:           spec.Info{Title: "GVChoice CLI", Binary: "gvchoice"},
		Global: &spec.Global{
			Flags: []spec.FlagItem{
				{
					Name: "include", Type: "string", Variadic: true,
					Choices:    []spec.Choice{{Value: "tags"}, {Value: "category"}},
					AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}},
				},
				{
					Name: "topic", Type: "string", Variadic: true,
					Choices: []spec.Choice{{Value: "news"}, {Value: "sport"}},
				},
				{
					Name: "level", Type: "integer", Variadic: true,
					Choices: []spec.Choice{{Value: 1}, {Value: 2}},
				},
			},
		},
		Commands: &spec.CommandItem{Segment: "ping", Summary: "Report that the CLI is alive"},
	}
}

// TestCLI_GoGlobalVariadicChoices ensures a repeatable global flag with string choices gets the same
// type safety as a command flag in cobra and urfave/cli: a generated enum, a []Enum field in
// GlobalFlags, a parse<Type>Slice conversion (around the alternative-source resolver when there is
// one) and per-element validation before the action runs.
func TestCLI_GoGlobalVariadicChoices(t *testing.T) {
	tests := []struct {
		framework gen.CLIFramework
		include   string // how the handler reads the flag that has an alternative source
		topic     string // how the handler reads the flag that has none
		level     string // how the handler reads the integer flag
	}{
		{
			framework: gen.CobraFramework,
			include:   `Include:      parseGvchoiceIncludeSlice(resolveStringSliceFlag(c.Flags(), "include", []AltSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}})),`,
			topic:     `Topic:        parseGvchoiceTopicSlice(flagTopic),`,
			level:     `Level:        flagLevel,`,
		},
		{
			framework: gen.UrfaveCliFramework,
			include:   `Include: parseGvchoiceIncludeSlice(resolveStringSliceFlag(c.IsSet("include"), c.StringSlice("include"), []AltSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}})),`,
			topic:     `Topic:   parseGvchoiceTopicSlice(c.StringSlice("topic")),`,
			level:     `Level:   c.Int64Slice("level"),`,
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.framework), func(t *testing.T) {
			files, err := gen.CLI(globalVariadicChoicesDoc(), gen.GenCLIWithFramework(tt.framework))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			params := string(files["gencli/params.gen.go"])
			ping := string(files["gencli/cmd_ping.gen.go"])
			if params == "" || ping == "" {
				t.Fatalf("unexpected generated files: %v", testutil.FileNames(files))
			}

			for _, want := range []string{
				"type GvchoiceInclude string",
				`GvchoiceIncludeTags     GvchoiceInclude = "tags"`,
				"func parseGvchoiceIncludeSlice(in []string) []GvchoiceInclude {",
				"type GvchoiceTopic string",
				"func parseGvchoiceTopicSlice(in []string) []GvchoiceTopic {",
			} {
				if !strings.Contains(params, want) {
					t.Errorf("params.gen.go missing %q\n%s", want, params)
				}
			}
			for _, want := range []string{"Include []GvchoiceInclude", "Topic   []GvchoiceTopic", "Level   []int64"} {
				if !containsNormalized(params, want) {
					t.Errorf("GlobalFlags missing field %q\n%s", want, params)
				}
			}
			if strings.Contains(params, "GvchoiceLevel") {
				t.Errorf("an integer flag with choices must stay untyped\n%s", params)
			}

			for _, want := range []string{
				tt.include,
				tt.topic,
				tt.level,
				"for _, v := range globalFlags.Include {",
				"for _, v := range globalFlags.Topic {",
				`"invalid value for --include flag: "+string(v)`,
				`"invalid value for --topic flag: "+string(v)`,
			} {
				if !containsNormalized(ping, want) {
					t.Errorf("cmd_ping.gen.go missing %q\n%s", want, ping)
				}
			}
			// An integer flag's values are checked as numbers; no flag uses the scalar "!= empty" check.
			for _, want := range []string{
				"for _, v := range globalFlags.Level {",
				"!argIn(v, 1, 2)",
				`"invalid value for --level flag: "+valueText(v)`,
			} {
				if !containsNormalized(ping, want) {
					t.Errorf("cmd_ping.gen.go missing %q\n%s", want, ping)
				}
			}
			if strings.Contains(ping, `globalFlags.Include != ""`) || strings.Contains(ping, `globalFlags.Level != ""`) {
				t.Errorf("unexpected validation in cmd_ping.gen.go\n%s", ping)
			}
			if !strings.Contains(string(files["gencli/values.gen.go"]), "func argIn[T comparable](") {
				t.Errorf("the value helpers must be generated when a flag has numeric choices: %v", testutil.FileNames(files))
			}
		})
	}
}

// containsNormalized reports whether s contains want once runs of whitespace (gofmt alignment
// padding) are collapsed to single spaces in both.
func containsNormalized(s, want string) bool {
	return strings.Contains(strings.Join(strings.Fields(s), " "), strings.Join(strings.Fields(want), " "))
}

// yargs gives a repeatable global flag with string choices the same checks as the Go frameworks: the
// option registers its choices (yargs validates every command-line element), a generated enum exists,
// and a value resolved from an alternative source is checked per element with assertChoice before the
// action runs. An integer flag with choices gets no enum but its values are checked as numbers.
func TestCLI_YargsGlobalVariadicChoices(t *testing.T) {
	files, err := gen.CLI(globalVariadicChoicesDoc(), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params := string(files["gencli/params.gen.ts"])
	ping := string(files["gencli/cmd-ping.gen.ts"])
	run := string(files["gencli/run.gen.ts"])
	config := string(files["gencli/config.gen.ts"])
	if params == "" || ping == "" || run == "" || config == "" {
		t.Fatalf("unexpected generated files: %v", testutil.FileNames(files))
	}

	testutil.RequireContains(t, "params.ts", params,
		"export enum GvchoiceInclude {",
		"export enum GvchoiceTopic {",
	)
	testutil.RequireNotContains(t, "params.ts", params, "GvchoiceLevel")

	// Alt-sourced flag: resolved list is validated element by element; the CLI-only flag is cast.
	testutil.RequireContains(t, "cmd-ping.ts", ping,
		`assertChoice("include", (resolveStringSliceFlag(argv, ["include"], [{ type: "$ENV", property: "GVCHOICE_INCLUDE" }])) as GvchoiceInclude[] | undefined, [`,
		`argv["topic"] as GvchoiceTopic[]`,
	)
	testutil.RequireNotContains(t, "cmd-ping.ts", ping, "GvchoiceLevel")

	// Every choice-constrained option registers its choices with yargs, so command-line values are
	// validated; the integer one's are numbers, not strings.
	if got := strings.Count(run, "choices: ["); got != 3 {
		t.Errorf("expected 3 global options with choices in run.ts, got %d\n%s", got, run)
	}
	testutil.RequireContains(t, "run.ts", run, "choices: [1, 2]")

	// assertChoice checks every element of a list value.
	testutil.RequireContains(t, "config.ts", config, "Array.isArray(value)")
}
